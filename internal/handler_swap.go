// CryoUtilities
// Copyright (C) 2023 CryoByte33 and contributors to the CryoUtilities project

// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.

// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.

// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package internal

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// SwapEntry is one line of /proc/swaps.
type SwapEntry struct {
	Name     string
	Type     string
	SizeKB   int64
	UsedKB   int64
	Priority int
}

// IsZram reports whether the entry is a zram device (compressed swap in RAM).
func (s SwapEntry) IsZram() bool {
	return strings.HasPrefix(s.Name, "/dev/zram")
}

// parseSwaps parses the contents of /proc/swaps.
// Sample:
// Filename				Type		Size		Used		Priority
// /dev/zram0                              partition	6028284		0		100
// /home/swapfile                          file		16777212	0		-1
func parseSwaps(r io.Reader) []SwapEntry {
	var entries []SwapEntry
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 5 || fields[0] == "Filename" {
			continue
		}
		size, _ := strconv.ParseInt(fields[2], 10, 64)
		used, _ := strconv.ParseInt(fields[3], 10, 64)
		prio, _ := strconv.Atoi(fields[4])
		entries = append(entries, SwapEntry{
			Name:     fields[0],
			Type:     fields[1],
			SizeKB:   size,
			UsedKB:   used,
			Priority: prio,
		})
	}
	return entries
}

// readSwaps returns all active swap devices and files.
func readSwaps() ([]SwapEntry, error) {
	file, err := os.Open("/proc/swaps")
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return parseSwaps(file), nil
}

// getZramDevices returns all active zram swap devices.
func getZramDevices() []SwapEntry {
	entries, err := readSwaps()
	if err != nil {
		return nil
	}
	var zram []SwapEntry
	for _, e := range entries {
		if e.IsZram() {
			zram = append(zram, e)
		}
	}
	return zram
}

// isZramActive reports whether zram swap is in use (SteamOS 3.6+ default).
func isZramActive() bool {
	return len(getZramDevices()) > 0
}

// getRecommendedSwappiness returns the recommended swappiness for the current swap setup.
func getRecommendedSwappiness() string {
	return getRecommendedSwappinessFor(isZramActive())
}

// getRecommendedSwappinessFor returns the recommended swappiness with or without zram.
func getRecommendedSwappinessFor(zram bool) string {
	if zram {
		return RecommendedSwappinessZram
	}
	return RecommendedSwappiness
}

// findSwapFile returns the first swap *file* from a list of swap entries. Partitions and zram devices are skipped.
func findSwapFile(entries []SwapEntry) (string, bool) {
	for _, e := range entries {
		if e.Type == "file" && !strings.HasPrefix(e.Name, "/dev/") {
			return e.Name, true
		}
	}
	return "", false
}

// Get swap file location from the system (/proc/swaps), skipping zram and partitions.
func getSwapFileLocation() (string, error) {
	entries, err := readSwaps()
	if err == nil {
		if location, ok := findSwapFile(entries); ok {
			return location, nil
		}
	}

	if doesFileExist(DefaultSwapFileLocation) {
		return DefaultSwapFileLocation, nil
	}

	return "", fmt.Errorf("no swapfile found")
}

// isSwapFileActive reports whether the given swap file is currently enabled.
func isSwapFileActive(location string) bool {
	entries, err := readSwaps()
	if err != nil {
		return false
	}
	for _, e := range entries {
		if e.Name == location {
			return true
		}
	}
	return false
}

// Get the current swappiness value
func getSwappinessValue() (int, error) {
	content, err := os.ReadFile("/proc/sys/vm/swappiness")
	if err != nil {
		return 100, fmt.Errorf("error getting current swappiness")
	}
	swappiness, err := strconv.Atoi(strings.TrimSpace(string(content)))
	if err != nil {
		return 100, fmt.Errorf("error parsing current swappiness")
	}
	CryoUtils.InfoLog.Println("Found a swappiness of", swappiness)
	return swappiness, nil
}

// Get current swap file size, in bytes.
func getSwapFileSize() (int64, error) {
	location, err := getSwapFileLocation()
	if err != nil {
		return DefaultSwapSizeBytes, fmt.Errorf("error getting swapfile location: %v", err)
	}

	CryoUtils.SwapFileLocation = location

	info, err := os.Stat(CryoUtils.SwapFileLocation)
	if err != nil {
		// Don't crash the program, just report the default size
		return DefaultSwapSizeBytes, fmt.Errorf("error getting current swap file size")
	}
	CryoUtils.InfoLog.Println("Found a swap file with a size of", info.Size())
	return info.Size(), nil
}

// Get the available space for a swap file and return a slice of strings
func getAvailableSwapSizes() ([]string, error) {
	// Get the free space in /home
	currentSwapSize, _ := getSwapFileSize()
	availableSpace, err := getFreeSpace("/home")
	if err != nil {
		return nil, fmt.Errorf("error getting available space in /home")
	}

	// Loop through the range of available sizes and create a list of viable options for the current Deck.
	// This will always leave 1 as an available option, just in case.
	validSizes := []string{"1 - Default"}
	for _, size := range AvailableSwapSizes {
		intSize, _ := strconv.Atoi(size)
		byteSize := intSize * GigabyteMultiplier
		if int64(byteSize+SpaceOverhead) < (availableSpace + currentSwapSize) {
			if byteSize == int(currentSwapSize) {
				currentSizeString := fmt.Sprintf("%s - Current Size", size)
				validSizes = append(validSizes, currentSizeString)
			} else {
				validSizes = append(validSizes, size)
			}
		}
	}

	CryoUtils.InfoLog.Println("Available Swap Sizes:", validSizes)
	return validSizes, nil
}

// Disable only the swap file. zram must stay active: the previous implementation used "swapoff -a", which also
// disabled zram on SteamOS 3.6+ until the next reboot.
func disableSwap() error {
	location, err := getSwapFileLocation()
	if err != nil {
		// No swap file yet, nothing to disable.
		CryoUtils.SwapFileLocation = DefaultSwapFileLocation
		return nil
	}
	CryoUtils.SwapFileLocation = location
	if !isSwapFileActive(location) {
		CryoUtils.InfoLog.Println("Swap file", location, "is not active, nothing to disable.")
		return nil
	}
	CryoUtils.InfoLog.Println("Disabling swap file", location, "temporarily...")
	out, err := exec.Command("sudo", "swapoff", location).CombinedOutput()
	if err != nil {
		return fmt.Errorf("error disabling swap file %s: %s", location, strings.TrimSpace(string(out)))
	}
	return nil
}

// Resize the swap file to the provided size, in GB.
func resizeSwapFile(size int) error {
	if CryoUtils.SwapFileLocation == "" {
		CryoUtils.SwapFileLocation = DefaultSwapFileLocation
	}
	locationArg := fmt.Sprintf("of=%s", CryoUtils.SwapFileLocation)
	countArg := fmt.Sprintf("count=%d", size)

	CryoUtils.InfoLog.Println("Resizing swap to", size, "GB...")
	// Use dd to write zeroes, reevaluate using Go directly in the future
	_, err := exec.Command("sudo", "dd", "if=/dev/zero", locationArg, "bs=1G", countArg, "status=progress").Output()
	if err != nil {
		return fmt.Errorf("error resizing %s", CryoUtils.SwapFileLocation)
	}
	return nil
}

// Set swap permissions to a valid value.
func setSwapPermissions() error {
	CryoUtils.InfoLog.Println("Setting permissions on", CryoUtils.SwapFileLocation, "to 0600...")
	_, err := exec.Command("sudo", "chmod", "600", CryoUtils.SwapFileLocation).Output()
	if err != nil {
		return fmt.Errorf("error setting permissions on %s", CryoUtils.SwapFileLocation)
	}
	return nil
}

// Enable swapping on the newly resized file.
func initNewSwapFile() error {
	CryoUtils.InfoLog.Println("Enabling swap on", CryoUtils.SwapFileLocation, "...")
	_, err := exec.Command("sudo", "mkswap", CryoUtils.SwapFileLocation).Output()
	if err != nil {
		return fmt.Errorf("error creating swap on %s", CryoUtils.SwapFileLocation)
	}
	_, err = exec.Command("sudo", "swapon", CryoUtils.SwapFileLocation).Output()
	if err != nil {
		return fmt.Errorf("error enabling swap on %s", CryoUtils.SwapFileLocation)
	}
	return nil
}

// ChangeSwappiness Set swappiness to the provided integer.
func ChangeSwappiness(value string) error {
	CryoUtils.InfoLog.Println("Setting swappiness...")
	// Remove old swappiness file while we're at it
	_ = removeFile(OldSwappinessUnitFile)
	err := setUnitValue("swappiness", value)
	if err != nil {
		return err
	}

	if value == DefaultSwappiness {
		CryoUtils.InfoLog.Println("Removing swappiness unit to revert to default behavior...")
		return removeUnitFile("swappiness")
	}
	return writeUnitFile("swappiness", value)
}
