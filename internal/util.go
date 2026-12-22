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
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
	"github.com/moby/sys/mountinfo"
	"golang.org/x/sys/unix"
)

// TweakWidgets The UI elements belonging to a single kernel tweak.
type TweakWidgets struct {
	Status *canvas.Text
	Button *widget.Button
}

type Config struct {
	App                   fyne.App
	InfoLog               *log.Logger
	ErrorLog              *log.Logger
	SwapText              *canvas.Text
	SwappinessText        *canvas.Text
	ZramText              *canvas.Text
	VRAMText              *canvas.Text
	SchedulerText         *canvas.Text
	SchedulerButton       *widget.Button
	TweakUI               map[string]*TweakWidgets
	GameNames             map[int]string
	MainWindow            fyne.Window
	SwapResizeProgressBar *widget.ProgressBar
	MoveDataProgressBar   *widget.ProgressBar
	HomeContainer         *fyne.Container
	GameDataContainer     *fyne.Container
	StatusContainer       *fyne.Container
	StatusValues          map[string]*canvas.Text
	StatusLayoutKey       string
	StatusVisible         bool
	StatusMutex           sync.Mutex
	SteamDataSizes        *SteamDataSizes
	BetaBanner            *fyne.Container
	SwapBar               *fyne.Container
	UserPassword          string
	SwapFileLocation      string
}

var CryoUtils Config

// getFreeSpace returns the space available to unprivileged users, in bytes.
func getFreeSpace(path string) (int64, error) {
	var stat unix.Statfs_t
	err := unix.Statfs(path, &stat)
	if err != nil {
		CryoUtils.ErrorLog.Println(err)
		return 0, fmt.Errorf("error getting free space")
	}
	return int64(stat.Bavail * uint64(stat.Bsize)), nil
}

func getDirectorySize(path string) int64 {
	var size int64
	_ = filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err != nil || info == nil {
			// Skip unreadable entries instead of crashing.
			return nil
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})
	return size
}

func isSymbolicLink(path string) bool {
	fi, err := os.Lstat(path)
	if err != nil {
		CryoUtils.ErrorLog.Println("Unable to determine if file was symlink:", path)
		panic(err)
	}

	if fi.Mode()&os.ModeSymlink != 0 {
		return true
	}
	return false
}

func contains(s []string, str string) bool {
	for _, v := range s {
		if v == str {
			return true
		}
	}

	return false
}

func waitForDeletion(path string, directory string) {
	for {
		if !doesDirectoryExist(path, directory) {
			break
		}
		time.Sleep(time.Second)
	}
}

// Checks the path variable until directory is no longer found, then exits.
func doesDirectoryExist(path string, directory string) bool {
	directories, _ := os.ReadDir(path)
	for _, dir := range directories {
		if dir.Name() == directory {
			return true
		}
	}
	return false
}

func doesFileExist(path string) bool {
	_, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false
	} else {
		return true
	}
}

// isSubPath reports whether sub is the same as, or located inside, parent.
func isSubPath(parent string, sub string) bool {
	rel, err := filepath.Rel(filepath.Clean(parent), filepath.Clean(sub))
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, "../"))
}

// Write a file with a given string
func writeFile(path string, contents string) error {
	CryoUtils.InfoLog.Println("Writing", path)

	tempPath := filepath.Join(InstallDirectory, "temp.txt")
	// Try to remove tempfile just in case it exists for some reason
	_ = removeFile(tempPath)
	// Write to the CU install directory to avoid permissions issues
	f, err := os.Create(tempPath)
	if err != nil {
		CryoUtils.ErrorLog.Println(err)
		return err
	}

	defer f.Close()

	_, err = f.WriteString(contents)
	if err != nil {
		CryoUtils.ErrorLog.Println(err)
		return err
	}

	// Move the completed file to final location.
	_, err = exec.Command("sudo", "mv", tempPath, path).Output()
	if err != nil {
		return fmt.Errorf("error moving temp file to final location")
	}

	return nil
}

func removeFile(path string) error {
	CryoUtils.InfoLog.Println("Removing", path)
	_, err := exec.Command("sudo", "rm", path).Output()
	if err != nil {
		CryoUtils.ErrorLog.Println("Couldn't delete", path, ", likely missing.")
	}
	return nil
}

// getListOfDataAllDataLocations Get a list off all data locations (compat and shader data).
func getListOfDataAllDataLocations() ([]string, error) {
	drives, err := getListOfAttachedDrives()
	if err != nil {
		CryoUtils.ErrorLog.Println(err)
		return nil, err
	}

	var possibleLocations []string
	for x := range drives {
		if drives[x] == SteamDataRoot {
			possibleLocations = append(possibleLocations, SteamCompatRoot)
			possibleLocations = append(possibleLocations, SteamShaderRoot)
		} else {
			compat := filepath.Join(drives[x], ExternalCompatRoot)
			shader := filepath.Join(drives[x], ExternalShaderRoot)
			possibleLocations = append(possibleLocations, compat)
			possibleLocations = append(possibleLocations, shader)
		}
	}

	return possibleLocations, nil
}

func getListOfAttachedDrives() ([]string, error) {
	drives := []string{SteamDataRoot}
	filter := mountinfo.PrefixFilter(MountDirectory)
	info, err := mountinfo.GetMounts(filter)
	if err != nil {
		CryoUtils.ErrorLog.Println(err)
		return nil, err
	}
	for x := range info {
		drives = append(drives, info[x].Mountpoint)
	}
	CryoUtils.InfoLog.Printf("Attached drives: %s", drives)
	return drives, nil
}

func removeElementFromStringSlice(str string, slice []string) []string {
	var newSlice []string
	for x := range slice {
		if str != slice[x] {
			newSlice = append(newSlice, slice[x])
		}
	}
	return newSlice
}

// parseUnitValue extracts the active value from a sysfs/procfs file. Files such as
// "always [madvise] never" mark the active value with brackets.
func parseUnitValue(content string) string {
	if strings.Contains(content, "[") {
		for _, field := range strings.Fields(content) {
			if strings.HasPrefix(field, "[") {
				return strings.Trim(field, "[]")
			}
		}
	}
	return strings.TrimSpace(content)
}

func getUnitStatus(param string) (string, error) {
	path, ok := UnitMatrix[param]
	if !ok {
		return "", fmt.Errorf("unknown parameter %q", param)
	}
	// All of these files are world-readable, no sudo needed.
	content, err := os.ReadFile(path)
	if err != nil {
		CryoUtils.ErrorLog.Println(err)
		return "", err
	}
	return parseUnitValue(string(content)), nil
}

func writeUnitFile(param string, value string) error {
	path := filepath.Join(TmpFilesRoot, param+".conf")
	CryoUtils.InfoLog.Println("Writing", value, "to", path, "to preserve", param, "setting...")
	contents := strings.ReplaceAll(TemplateUnitFile, "PARAM", UnitMatrix[param])
	contents = strings.ReplaceAll(contents, "VALUE", value)
	err := writeFile(path, contents)
	if err != nil {
		CryoUtils.ErrorLog.Println(err)
		return err
	}
	return nil
}

func removeUnitFile(param string) error {
	path := filepath.Join(TmpFilesRoot, param+".conf")
	CryoUtils.InfoLog.Println("Removing", path, "to revert", param, "setting...")
	err := removeFile(path)
	if err != nil {
		CryoUtils.ErrorLog.Println(err)
		return err
	}
	return nil
}

func setUnitValue(param string, value string) error {
	path, ok := UnitMatrix[param]
	if !ok {
		return fmt.Errorf("unknown parameter %q", param)
	}
	CryoUtils.InfoLog.Println("Writing", value, "for param", param, "to memory.")
	// Pipe the value into "sudo tee" so no capabilities are needed on the binary.
	cmd := exec.Command("sudo", "tee", path)
	cmd.Stdin = strings.NewReader(value + "\n")
	out, err := cmd.CombinedOutput()
	if err != nil {
		CryoUtils.ErrorLog.Println("Writing", param, "failed:", strings.TrimSpace(string(out)))
		return fmt.Errorf("error writing %s to %s", value, path)
	}
	return nil
}

func getHumanVRAMSize(size int) string {
	// Converts the VRAM size to human-readable format.
	// The size argument is in MB.
	text := fmt.Sprintf("%dMB", size)
	if size >= 1024 {
		text = fmt.Sprintf("%dGB", size/1024)
	}

	return text
}

func removeGameData(removeList []string, locations []string) {

	CryoUtils.InfoLog.Println("Removing the following content:")
	for i := range removeList {
		for j := range locations {
			path := filepath.Join(locations[j], removeList[i])
			CryoUtils.InfoLog.Println(path)
			err := os.RemoveAll(path)
			if err != nil {
				CryoUtils.ErrorLog.Println(err)
				presentErrorInUI(err, CryoUtils.MainWindow)
			}
		}
	}
}
