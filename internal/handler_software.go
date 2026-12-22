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
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// SoftwareCategory How strongly a piece of software is recommended.
type SoftwareCategory string

const (
	CategoryRecommended  SoftwareCategory = "Recommended"
	CategoryOptional     SoftwareCategory = "Optional"
	CategoryExperimental SoftwareCategory = "EXPERIMENTAL"
)

// FlathubRepoURL Used to add the user-level Flathub remote if it is missing.
var FlathubRepoURL = "https://dl.flathub.org/repo/flathub.flatpakrepo"

// Software An application or plugin that is commonly recommended for the Steam Deck.
type Software struct {
	Name        string
	Description string
	Category    SoftwareCategory
	// FlatpakID If set, the software can be installed from Flathub directly.
	FlatpakID string
	// URL Website with install instructions, for software that isn't a Flatpak.
	URL string
	// DetectGlobs Paths (relative to $HOME unless absolute) whose existence means the software is installed.
	DetectGlobs []string

	// Custom integrations (e.g. DisplayLink) set the following instead of FlatpakID/URL.

	// StatusFunc Overrides the default detection and returns the status text shown in the UI.
	StatusFunc func() (installed bool, text string, level StatusLevel)
	// InstallFunc Installs or repairs the software.
	InstallFunc func() error
	// ManageFunc Opens a management UI once installed.
	ManageFunc func() error
	// Warning Shown in a confirmation dialog before InstallFunc runs.
	Warning string
}

// RecommendedSoftware The list shown in the "Software" tab.
var RecommendedSoftware = []Software{
	{
		Name: "Decky Loader",
		Description: "Plugin loader for Game Mode. Install from the website in Desktop Mode.\n" +
			"Useful plugins: Storage Cleaner, ProtonDB Badges, SteamGridDB, CSS Loader.",
		Category:    CategoryRecommended,
		URL:         "https://decky.xyz",
		DetectGlobs: []string{"homebrew/services/PluginLoader", "/etc/systemd/system/plugin_loader.service"},
	},
	{
		Name:        "ProtonUp-Qt",
		Description: "Installs and updates GE-Proton (ntsync since GE-Proton10-10, extra game fixes).",
		Category:    CategoryRecommended,
		FlatpakID:   "net.davidotek.pupgui2",
	},
	{
		Name:        "Flatseal",
		Description: "Manage Flatpak permissions, e.g. give apps access to the microSD card.",
		Category:    CategoryRecommended,
		FlatpakID:   "com.github.tchx84.Flatseal",
	},
	{
		Name:        "Heroic Games Launcher",
		Description: "Epic Games, GOG and Amazon games on the Deck. Only needed if you own games there.",
		Category:    CategoryOptional,
		FlatpakID:   "com.heroicgameslauncher.hgl",
	},
	{
		Name:        "Warehouse",
		Description: "Manage Flatpaks and remove leftover data of uninstalled apps.",
		Category:    CategoryOptional,
		FlatpakID:   "io.github.flattool.Warehouse",
	},
	{
		Name:        "EmuDeck",
		Description: "Sets up emulators and Steam ROM Manager. Only needed for emulation.",
		Category:    CategoryOptional,
		URL:         "https://www.emudeck.com",
		DetectGlobs: []string{".config/EmuDeck", "Applications/EmuDeck.AppImage"},
	},
	{
		Name: "DisplayLink (USB docks)",
		Description: "Driver for docks/adapters with a DisplayLink chip. Desktop Mode only. Builds a kernel\n" +
			"module and changes the read-only system; must be repaired after every SteamOS update.",
		Category: CategoryExperimental,
		StatusFunc: func() (bool, string, StatusLevel) {
			d := GetDisplayLinkStatus()
			text, level := d.Summary()
			return d.Installed(), text, level
		},
		InstallFunc: func() error { return LaunchDisplayLinkManager(true) },
		ManageFunc:  func() error { return LaunchDisplayLinkManager(false) },
		Warning: "EXPERIMENTAL: DisplayLink is not supported by Valve.\n\n" +
			"The installer will:\n" +
			"- turn off the SteamOS read-only mode (it is turned back on afterwards)\n" +
			"- install build tools and kernel headers with pacman and reinstall a few system packages\n" +
			"- build the evdi kernel module and the DisplayLink driver from the AUR\n\n" +
			"Takes 5-15 minutes and needs internet. Works in Desktop Mode only.\n" +
			"Every SteamOS update removes it again; you will be reminded at login to repair it.\n\n" +
			"Continue?",
	},
	{
		Name: "PowerTools (Decky plugin)",
		Description: "CPU/GPU clocks and SMT control. Mostly saves battery, wrong values can cause\n" +
			"instability. Install it from the Decky store.",
		Category:    CategoryExperimental,
		DetectGlobs: []string{"homebrew/plugins/PowerTools"},
	},
	{
		Name: "Frame generation (lsfg-vk / Decky plugin)",
		Description: "Needs the paid Windows app 'Lossless Scaling'. Higher FPS counter, but more input\n" +
			"latency and visual artifacts. Install it from the Decky store.",
		Category:    CategoryExperimental,
		DetectGlobs: []string{"homebrew/plugins/*lsfg*", "homebrew/plugins/*Lossless*"},
	},
}

// isFlatpakInstalled reports whether a Flatpak app is installed (user or system).
func isFlatpakInstalled(id string) bool {
	return exec.Command("flatpak", "info", id).Run() == nil
}

// matchesAnyGlob reports whether one of the glob patterns matches an existing path.
func matchesAnyGlob(globs []string) bool {
	for _, g := range globs {
		if !filepath.IsAbs(g) {
			g = filepath.Join(HomeDirectory, g)
		}
		matches, err := filepath.Glob(g)
		if err == nil && len(matches) > 0 {
			return true
		}
	}
	return false
}

// IsInstalled reports whether the software is present on this system.
func (s Software) IsInstalled() bool {
	if s.StatusFunc != nil {
		installed, _, _ := s.StatusFunc()
		return installed
	}
	if s.FlatpakID != "" && isFlatpakInstalled(s.FlatpakID) {
		return true
	}
	return matchesAnyGlob(s.DetectGlobs)
}

// CanInstall reports whether CryoUtilities can install the software itself.
func (s Software) CanInstall() bool {
	return s.FlatpakID != "" || s.InstallFunc != nil
}

// Install installs a Flatpak for the current user from Flathub. No root access is needed.
func (s Software) Install() error {
	if s.InstallFunc != nil {
		return s.InstallFunc()
	}
	if !s.CanInstall() {
		return fmt.Errorf("%s can't be installed automatically", s.Name)
	}
	CryoUtils.InfoLog.Println("Installing Flatpak", s.FlatpakID, "...")
	out, err := exec.Command("flatpak", "remote-add", "--user", "--if-not-exists", "flathub", FlathubRepoURL).CombinedOutput()
	if err != nil {
		return fmt.Errorf("error adding Flathub remote: %s", strings.TrimSpace(string(out)))
	}
	out, err = exec.Command("flatpak", "install", "--user", "--noninteractive", "-y", "flathub", s.FlatpakID).CombinedOutput()
	if err != nil {
		return fmt.Errorf("error installing %s: %s", s.Name, strings.TrimSpace(string(out)))
	}
	CryoUtils.InfoLog.Println("Installed", s.FlatpakID)
	return nil
}
