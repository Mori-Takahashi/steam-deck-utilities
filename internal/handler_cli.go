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
	"strconv"
	"strings"
)

// ChangeSwapSizeCLI Change the swap file size to the specified size in GB
func ChangeSwapSizeCLI(size int, isUI bool) error {
	// Skip the expensive rewrite if the swap file already has the requested size and is active.
	if location, err := getSwapFileLocation(); err == nil && isSwapFileActive(location) {
		if current, err := getSwapFileSize(); err == nil && current == int64(size)*int64(GigabyteMultiplier) {
			CryoUtils.InfoLog.Println("Swap file already has a size of", size, "GB, skipping resize.")
			return nil
		}
	}

	// Refresh creds if running with UI
	if isUI {
		renewSudoAuth()
	}
	// Disable the swap file temporarily (zram stays active)
	err := disableSwap()
	if err != nil {
		return err
	}

	// Resize the file
	err = resizeSwapFile(size)
	if err != nil {
		return err
	}

	// Refresh creds if running with UI
	// Prevents long-running swap resized from causing issues
	if isUI {
		renewSudoAuth()
	}
	// Set permissions on file
	err = setSwapPermissions()
	if err != nil {
		return err
	}

	// Initialize new swap file
	return initNewSwapFile()
}

// getRecommendedSwapSizeForDevice returns the recommended swap size in GB that fits on this device.
func getRecommendedSwapSizeForDevice() (int, error) {
	availableSpace, err := getFreeSpace("/home")
	if err != nil {
		return 0, err
	}
	currentSwapSize, _ := getSwapFileSize()
	if availableSpace+currentSwapSize >= RecommendedSwapSizeBytes+int64(SpaceOverhead) {
		return RecommendedSwapSize, nil
	}

	availableSizes, err := getAvailableSwapSizes()
	if err != nil {
		return 0, err
	}
	// Get the last (largest) entry in the availableSizes list
	size, err := strconv.Atoi(strings.Fields(availableSizes[len(availableSizes)-1])[0])
	if err != nil {
		return 0, err
	}
	// Never create a swap file larger than the recommendation automatically.
	if size > RecommendedSwapSize {
		size = RecommendedSwapSize
	}
	return size, nil
}

// UseRecommendedSettings applies all non-experimental recommendations.
func UseRecommendedSettings() error {
	CryoUtils.InfoLog.Println("Starting swap file resize...")
	size, err := getRecommendedSwapSizeForDevice()
	if err != nil {
		return err
	}
	err = ChangeSwapSizeCLI(size, true)
	if err != nil {
		return err
	}

	swappiness := getRecommendedSwappiness()
	CryoUtils.InfoLog.Println("Swap file done, setting swappiness to", swappiness, "(zram active:", isZramActive(), ")")
	err = ChangeSwappiness(swappiness)
	if err != nil {
		return err
	}

	for _, t := range KernelTweaks {
		if t.Experimental {
			continue
		}
		if err = t.Apply(); err != nil {
			return err
		}
	}

	CryoUtils.InfoLog.Println("All recommended settings configured! Experimental tweaks were left untouched.")
	return nil
}

// UseStockSettings reverts everything to a stock SteamOS install. It keeps going if one step fails and
// returns all errors at the end.
func UseStockSettings() error {
	var errs []error

	CryoUtils.InfoLog.Println("Resizing swap file to", DefaultSwapSize, "GB...")
	if err := ChangeSwapSizeCLI(DefaultSwapSize, true); err != nil {
		errs = append(errs, err)
	}

	CryoUtils.InfoLog.Println("Setting swappiness to", DefaultSwappiness, "...")
	if err := ChangeSwappiness(DefaultSwappiness); err != nil {
		errs = append(errs, err)
	}

	for _, t := range KernelTweaks {
		if err := t.Revert(); err != nil {
			errs = append(errs, err)
		}
	}

	if isScxEnabled() || isScxActive() {
		CryoUtils.InfoLog.Println("Disabling experimental CPU scheduler...")
		if err := DisableScxScheduler(); err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	CryoUtils.InfoLog.Println("All settings reverted to default!")
	return nil
}
