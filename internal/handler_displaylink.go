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
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// EXPERIMENTAL: DisplayLink support (USB docks and adapters with a DisplayLink chip).
//
// The driver is not part of SteamOS. The bundled scripts disable the SteamOS read-only mode, install build tools and
// kernel headers with pacman, and build evdi + DisplayLink from the AUR. A SteamOS update replaces the system
// partition and removes all of it, so it has to be repaired after every update.

//go:embed scripts/displaylink/*.sh
var displayLinkScripts embed.FS

// DisplayLinkDir Where the bundled scripts are extracted to. Build files, log and marker also live here.
var DisplayLinkDir = filepath.Join(InstallDirectory, "displaylink")

// DisplayLinkManagerScript The graphical manager (kdialog/konsole) that installs, repairs and removes the driver.
var DisplayLinkManagerScript = filepath.Join(DisplayLinkDir, "displaylink-manager.sh")

// DisplayLinkAutostart Login check created by the manager to detect a driver removed by a SteamOS update.
var DisplayLinkAutostart = filepath.Join(HomeDirectory, ".config/autostart/displaylink-check.desktop")

// DisplayLinkUSBVendor USB vendor ID of DisplayLink devices.
var DisplayLinkUSBVendor = "17e9"

// DisplayLinkStatus The state of the DisplayLink driver on this system.
type DisplayLinkStatus struct {
	PackagesInstalled bool // evdi-dkms and displaylink pacman packages present
	ModuleBuilt       bool // evdi built by DKMS for the running kernel
	ModuleLoaded      bool
	ServiceActive     bool
	DockConnected     bool
	WasInstalled      bool // a previous installation was detected (marker or login check)
}

// Installed reports whether the driver is fully installed for the running kernel.
func (d DisplayLinkStatus) Installed() bool {
	return d.PackagesInstalled && d.ModuleBuilt
}

// NeedsRepair reports whether the driver was installed but is broken now, typically after a SteamOS update.
func (d DisplayLinkStatus) NeedsRepair() bool {
	return !d.Installed() && (d.WasInstalled || d.PackagesInstalled)
}

// Summary returns a short human-readable status and its level.
func (d DisplayLinkStatus) Summary() (string, StatusLevel) {
	switch {
	case d.NeedsRepair():
		return "Removed by a SteamOS update? Repair needed", LevelBad
	case !d.Installed():
		return "Not installed", LevelNormal
	}
	parts := []string{"Installed"}
	if d.ServiceActive {
		parts = append(parts, "service running")
	} else {
		parts = append(parts, "service stopped")
	}
	if d.DockConnected {
		parts = append(parts, "dock connected")
	}
	level := LevelGood
	if !d.ServiceActive {
		level = LevelWarn
	}
	return strings.Join(parts, ", "), level
}

// dkmsBuiltForKernel reports whether "dkms status" output lists evdi as installed for the given kernel.
func dkmsBuiltForKernel(dkmsStatus string, kernel string) bool {
	for _, line := range strings.Split(dkmsStatus, "\n") {
		if strings.HasPrefix(line, "evdi") && strings.Contains(line, kernel) && strings.HasSuffix(strings.TrimSpace(line), "installed") {
			return true
		}
	}
	return false
}

// isUSBVendorConnected reports whether a USB device with the given vendor ID is connected.
func isUSBVendorConnected(vendor string) bool {
	files, _ := filepath.Glob("/sys/bus/usb/devices/*/idVendor")
	for _, f := range files {
		if readFirstLine(f) == vendor {
			return true
		}
	}
	return false
}

// isKernelModuleLoaded reports whether a kernel module is loaded.
func isKernelModuleLoaded(name string) bool {
	return doesFileExist(filepath.Join("/sys/module", name))
}

// GetDisplayLinkStatus detects the DisplayLink driver state. It never changes anything.
func GetDisplayLinkStatus() DisplayLinkStatus {
	var d DisplayLinkStatus
	d.PackagesInstalled = exec.Command("pacman", "-Q", "evdi-dkms", "displaylink").Run() == nil
	if out, err := exec.Command("dkms", "status").Output(); err == nil {
		d.ModuleBuilt = dkmsBuiltForKernel(string(out), readFirstLine("/proc/sys/kernel/osrelease"))
	}
	d.ModuleLoaded = isKernelModuleLoaded("evdi")
	d.ServiceActive = exec.Command("systemctl", "is-active", "--quiet", "displaylink.service").Run() == nil
	d.DockConnected = isUSBVendorConnected(DisplayLinkUSBVendor)
	d.WasInstalled = doesFileExist(filepath.Join(DisplayLinkDir, ".installed")) || doesFileExist(DisplayLinkAutostart)
	return d
}

// extractDisplayLinkScripts writes the bundled scripts to DisplayLinkDir. Existing build files, log and marker are
// kept; scripts are only rewritten when their content changed.
func extractDisplayLinkScripts() error {
	if err := os.MkdirAll(DisplayLinkDir, 0755); err != nil {
		return err
	}
	entries, err := fs.ReadDir(displayLinkScripts, "scripts/displaylink")
	if err != nil {
		return err
	}
	for _, e := range entries {
		content, err := displayLinkScripts.ReadFile("scripts/displaylink/" + e.Name())
		if err != nil {
			return err
		}
		target := filepath.Join(DisplayLinkDir, e.Name())
		if existing, err := os.ReadFile(target); err == nil && bytes.Equal(existing, content) {
			continue
		}
		if err := os.WriteFile(target, content, 0755); err != nil {
			return fmt.Errorf("error writing %s: %v", target, err)
		}
	}
	return nil
}

// LaunchDisplayLinkManager EXPERIMENTAL: opens the DisplayLink manager. With install=true it starts the
// installation/repair directly. The manager runs in its own windows (Desktop Mode only).
func LaunchDisplayLinkManager(install bool) error {
	if err := extractDisplayLinkScripts(); err != nil {
		return err
	}
	args := []string{DisplayLinkManagerScript}
	if install {
		args = append(args, "--install")
	}
	CryoUtils.InfoLog.Println("Launching DisplayLink manager", args)
	cmd := exec.Command("bash", args...)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("error starting DisplayLink manager: %v", err)
	}
	// Don't wait: the manager has its own UI. Reap the process in the background.
	go func() { _ = cmd.Wait() }()
	return nil
}
