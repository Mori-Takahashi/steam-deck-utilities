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
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// LocalBuildMarker is written by install-local.sh when a self-built binary is installed.
var LocalBuildMarker = filepath.Join(InstallDirectory, "local-build")

// InstalledBinaryPath Location of the installed binary (install.sh / install-local.sh).
var InstalledBinaryPath = filepath.Join(InstallDirectory, "cryo_utilities")

// UpdateDesktopEntries are the "Update CryoUtilities" shortcuts created by the installers.
var UpdateDesktopEntries = []string{
	filepath.Join(HomeDirectory, "Desktop", "UpdateCryoUtilities.desktop"),
	filepath.Join(HomeDirectory, ".local", "share", "applications", "UpdateCryoUtilities.desktop"),
}

// BuildInfo describes which CryoUtilities build is installed.
type BuildInfo struct {
	Version string
	// Local: install-local.sh installed the current binary.
	Local bool
	// Stale: a local-build marker exists, but the installed binary was replaced since.
	Stale  bool
	Commit string
	Date   string
	Dirty  bool
	// UpdateProtected: no "Update" shortcut would silently download the published release.
	UpdateProtected bool
}

// hashCache avoids hashing the binary on every status auto-refresh.
var hashCache struct {
	sync.Mutex
	path    string
	size    int64
	modTime time.Time
	sum     string
}

// fileSHA256 returns the hex SHA-256 of a file, cached by path, size and modification time.
func fileSHA256(path string) (string, error) {
	stat, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	hashCache.Lock()
	defer hashCache.Unlock()
	if hashCache.path == path && hashCache.size == stat.Size() && hashCache.modTime.Equal(stat.ModTime()) {
		return hashCache.sum, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	hashCache.path, hashCache.size, hashCache.modTime = path, stat.Size(), stat.ModTime()
	hashCache.sum = hex.EncodeToString(h.Sum(nil))
	return hashCache.sum, nil
}

// updateEntryDownloadsRelease reports whether a desktop entry runs the published install.sh directly.
func updateEntryDownloadsRelease(content string) bool {
	for _, line := range strings.Split(content, "\n") {
		if strings.HasPrefix(line, "Exec=") && strings.Contains(line, "install.sh") &&
			strings.Contains(line, "raw.githubusercontent.com") {
			return true
		}
	}
	return false
}

// buildInfoFrom evaluates a parsed marker against the installed binary hash and the update shortcuts.
func buildInfoFrom(marker map[string]string, binarySum string, updateEntries []string) BuildInfo {
	info := BuildInfo{Version: CurrentVersionNumber, UpdateProtected: true}
	if marker == nil {
		return info
	}
	if sum := marker["sha256"]; sum != "" && sum == binarySum {
		info.Local = true
	} else {
		info.Stale = true
	}
	info.Commit = marker["commit"]
	info.Date = marker["date"]
	info.Dirty = marker["dirty"] == "true"
	if v := marker["version"]; v != "" {
		info.Version = v
	}
	for _, content := range updateEntries {
		if updateEntryDownloadsRelease(content) {
			info.UpdateProtected = false
		}
	}
	return info
}

// GetBuildInfo returns information about the installed CryoUtilities build.
func GetBuildInfo() BuildInfo {
	f, err := os.Open(LocalBuildMarker)
	if err != nil {
		return BuildInfo{Version: CurrentVersionNumber, UpdateProtected: true}
	}
	marker := parseOSRelease(f)
	f.Close()

	sum, _ := fileSHA256(InstalledBinaryPath)
	var entries []string
	for _, path := range UpdateDesktopEntries {
		if content, err := os.ReadFile(path); err == nil {
			entries = append(entries, string(content))
		}
	}
	return buildInfoFrom(marker, sum, entries)
}

// statusRow returns the "CryoUtilities" row of the status overview.
func (b BuildInfo) statusRow() StatusRow {
	if !b.Local && !b.Stale {
		return StatusRow{"CryoUtilities", b.Version, LevelNormal}
	}
	build := "local build"
	if b.Commit != "" {
		build += " " + b.Commit
		if b.Dirty {
			build += " (uncommitted changes)"
		}
	}
	if b.Date != "" {
		build += ", " + b.Date
	}
	switch {
	case b.Stale:
		return StatusRow{"CryoUtilities", b.Version + ", " + build +
			", but the installed binary was replaced since. Run install-local.sh again", LevelWarn}
	case !b.UpdateProtected:
		return StatusRow{"CryoUtilities", b.Version + ", " + build +
			", the Update icon would replace it with the published release. Run install-local.sh again", LevelWarn}
	}
	return StatusRow{"CryoUtilities", b.Version + ", " + build, LevelGood}
}

// tweakSection lists the current value of every kernel tweak.
func tweakSection() StatusSection {
	section := StatusSection{Title: "Kernel tweaks"}
	for _, t := range KernelTweaks {
		label := t.Name
		if t.Experimental {
			label += " (EXPERIMENTAL)"
		}
		current, err := t.CurrentValue()
		if err != nil {
			section.Rows = append(section.Rows, StatusRow{label, "unknown", LevelWarn})
			continue
		}
		state := "custom"
		switch current {
		case t.Default:
			state = "stock"
		case t.Recommended:
			state = "tweak applied"
		}
		level := LevelNormal
		if state == "custom" {
			level = LevelWarn
		}
		section.Rows = append(section.Rows, StatusRow{label,
			fmt.Sprintf("%s (%s; stock: %s, tweak: %s)", current, state, t.Default, t.Recommended), level})
	}
	return section
}

// DiagnosticReport returns a plain-text report for bug reports. It contains no serial numbers or account data.
// sizes may be nil while they are still being calculated.
func DiagnosticReport(sizes *SteamDataSizes) string {
	info := GetSystemInfo()
	var b strings.Builder
	b.WriteString("CryoUtilities diagnostic report\n")
	fmt.Fprintf(&b, "Generated: %s\n\n", time.Now().Format("2006-01-02 15:04:05 MST"))
	for _, w := range getBetaWarnings(info.ClientChannel, info.OSChannel, info.Decky) {
		fmt.Fprintf(&b, "! %s\n", w)
	}
	sections := append(BuildStatusSections(info, sizes), tweakSection())
	b.WriteString(formatSections(sections))
	b.WriteString("\nLegend: ! = warning, X = problem\n")
	return b.String()
}

// SaveDiagnosticReport writes the report to the desktop (or home) and returns the file path.
func SaveDiagnosticReport(report string) (string, error) {
	dir := filepath.Join(HomeDirectory, "Desktop")
	if stat, err := os.Stat(dir); err != nil || !stat.IsDir() {
		dir = HomeDirectory
	}
	path := filepath.Join(dir, "cryoutilities-report-"+time.Now().Format("20060102-150405")+".txt")
	return path, os.WriteFile(path, []byte(report), 0644)
}
