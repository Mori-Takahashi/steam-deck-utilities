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
	"os"
	"reflect"
	"strings"
	"testing"
)

const steamOS39Swaps = `Filename				Type		Size		Used		Priority
/dev/zram0                              partition	6028284		0		100
/home/swapfile                          file		16777212	0		-1
`

func TestParseSwapsWithZram(t *testing.T) {
	entries := parseSwaps(strings.NewReader(steamOS39Swaps))
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	if !entries[0].IsZram() || entries[0].Priority != 100 || entries[0].SizeKB != 6028284 {
		t.Errorf("unexpected zram entry: %+v", entries[0])
	}
	if entries[1].IsZram() || entries[1].Type != "file" || entries[1].Priority != -1 {
		t.Errorf("unexpected swap file entry: %+v", entries[1])
	}
}

func TestFindSwapFileSkipsZramAndPartitions(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		want   string
		wantOK bool
	}{
		{"zram first (SteamOS 3.6+)", steamOS39Swaps, "/home/swapfile", true},
		{"only swap file (SteamOS 3.4/3.5)", "Filename Type Size Used Priority\n/home/swapfile file 1048572 0 -2\n", "/home/swapfile", true},
		{"only zram", "Filename Type Size Used Priority\n/dev/zram0 partition 6028284 0 100\n", "", false},
		{"partition only", "Filename Type Size Used Priority\n/dev/nvme0n1p9 partition 8388604 0 -2\n", "", false},
		{"empty", "Filename Type Size Used Priority\n", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := findSwapFile(parseSwaps(strings.NewReader(tt.input)))
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("findSwapFile() = %q, %v; want %q, %v", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestParseUnitValue(t *testing.T) {
	tests := map[string]string{
		"[always] madvise never\n":                       "always",
		"always [madvise] never\n":                       "madvise",
		"always within_size [advise] never deny force\n": "advise",
		"60\n":   "60",
		"  1 \n": "1",
		"always defer defer+madvise [madvise] never\n":   "madvise",
		"always within_size advise [never] deny force\n": "never",
	}
	for input, want := range tests {
		if got := parseUnitValue(input); got != want {
			t.Errorf("parseUnitValue(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestIsSubPath(t *testing.T) {
	tests := []struct {
		parent, sub string
		want        bool
	}{
		{"/run/media/deck/SD", "/run/media/deck/SD", true},
		{"/run/media/deck/SD", "/run/media/deck/SD/", true},
		{"/run/media/deck/SD", "/run/media/deck/SD/SteamLibrary", true},
		{"/run/media/deck/SD", "/run/media/deck/SD2", false},
		{"/run/media/deck/SD", "/run/media/deck", false},
		{"/home/deck/.local/share/Steam", "/run/media/deck/SD", false},
		{"/a/b", "/a/b/../c", false},
	}
	for _, tt := range tests {
		if got := isSubPath(tt.parent, tt.sub); got != tt.want {
			t.Errorf("isSubPath(%q, %q) = %v, want %v", tt.parent, tt.sub, got, tt.want)
		}
	}
}

func TestGEProtonNtsync(t *testing.T) {
	tests := map[string]bool{
		"GE-Proton8-25":  false,
		"GE-Proton9-27":  false,
		"GE-Proton10-9":  false,
		"GE-Proton10-10": true,
		"GE-Proton10-25": true,
		"GE-Proton11-6":  true,
		"Proton-tkg":     false,
	}
	for name, want := range tests {
		if got := geProtonSupportsNtsync(name); got != want {
			t.Errorf("geProtonSupportsNtsync(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestSortGEProton(t *testing.T) {
	versions := []string{"GE-Proton8-25", "GE-Proton10-9", "GE-Proton10-10", "GE-Proton9-27", "GE-Proton11-6"}
	sortGEProton(versions)
	want := []string{"GE-Proton11-6", "GE-Proton10-10", "GE-Proton10-9", "GE-Proton9-27", "GE-Proton8-25"}
	if !reflect.DeepEqual(versions, want) {
		t.Errorf("sortGEProton() = %v, want %v", versions, want)
	}
}

func TestParseValveProtonMajor(t *testing.T) {
	tests := []struct {
		name   string
		major  int
		wantOK bool
	}{
		{"Proton 11.0", 11, true},
		{"Proton 9.0 (Beta)", 9, true},
		{"Proton - Experimental", 0, false},
		{"Proton Hotfix", 0, false},
	}
	for _, tt := range tests {
		major, ok := parseValveProtonMajor(tt.name)
		if major != tt.major || ok != tt.wantOK {
			t.Errorf("parseValveProtonMajor(%q) = %d, %v; want %d, %v", tt.name, major, ok, tt.major, tt.wantOK)
		}
	}
}

func TestGetProtonAdvice(t *testing.T) {
	tests := []struct {
		name   string
		info   SystemInfo
		wantOK bool
		substr string
	}{
		{"no ntsync", SystemInfo{NtsyncPresent: false}, false, "Update SteamOS"},
		{"new GE-Proton", SystemInfo{NtsyncPresent: true, GEProton: []string{"GE-Proton10-10"}}, true, "GE-Proton10-10"},
		{"old GE-Proton, Proton 11", SystemInfo{NtsyncPresent: true, GEProton: []string{"GE-Proton8-25"}, ValveProton: []string{"Proton 11.0"}}, false, "ProtonUp-Qt"},
		{"only Proton 11", SystemInfo{NtsyncPresent: true, ValveProton: []string{"Proton 11.0"}}, true, "Proton 11.0"},
		{"only old GE", SystemInfo{NtsyncPresent: true, GEProton: []string{"GE-Proton8-25"}}, false, "GE-Proton10-10"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			advice, ok := getProtonAdvice(tt.info)
			if ok != tt.wantOK || !strings.Contains(advice, tt.substr) {
				t.Errorf("getProtonAdvice() = %q, %v; want ok=%v containing %q", advice, ok, tt.wantOK, tt.substr)
			}
		})
	}
}

func TestParseOSRelease(t *testing.T) {
	input := "NAME=\"SteamOS\"\n# comment\nVERSION_ID=3.9.9\nBUILD_ID=20261214.1\n\nBROKEN\n"
	got := parseOSRelease(strings.NewReader(input))
	if got["NAME"] != "SteamOS" || got["VERSION_ID"] != "3.9.9" || got["BUILD_ID"] != "20261214.1" {
		t.Errorf("parseOSRelease() = %v", got)
	}
}

func TestParseAppManifest(t *testing.T) {
	content := "\"AppState\"\n{\n\t\"appid\"\t\t\"1966720\"\n\t\"universe\"\t\t\"1\"\n\t\"name\"\t\t\"Lethal Company\"\n}\n"
	id, name, ok := parseAppManifest(content)
	if !ok || id != 1966720 || name != "Lethal Company" {
		t.Errorf("parseAppManifest() = %d, %q, %v", id, name, ok)
	}
	if _, _, ok := parseAppManifest("garbage"); ok {
		t.Error("parseAppManifest() accepted garbage")
	}
}

func TestKernelTweaksConsistency(t *testing.T) {
	seen := map[string]bool{}
	for _, tw := range KernelTweaks {
		if seen[tw.Key] {
			t.Errorf("duplicate tweak %q", tw.Key)
		}
		seen[tw.Key] = true
		if _, ok := UnitMatrix[tw.Key]; !ok {
			t.Errorf("tweak %q has no UnitMatrix entry", tw.Key)
		}
		// "Recommended" must never apply something that isn't either proven or a SteamOS default.
		if !tw.Experimental && !tw.IsStock() {
			t.Errorf("non-experimental tweak %q changes a SteamOS default (%s -> %s); mark it experimental",
				tw.Key, tw.Default, tw.Recommended)
		}
	}
}

func TestSoftwareListIsValid(t *testing.T) {
	for _, s := range RecommendedSoftware {
		if s.FlatpakID == "" && s.URL == "" && s.Category != CategoryExperimental && len(s.DetectGlobs) == 0 {
			t.Errorf("%s has no way to be installed or detected", s.Name)
		}
		if s.Category == "" {
			t.Errorf("%s has no category", s.Name)
		}
	}
}

func TestSteamClientChannel(t *testing.T) {
	tests := []struct {
		raw    string
		name   string
		isBeta bool
	}{
		{"", "Stable", false},
		{"steamdeck_stable\n", "Stable", false},
		{"steamdeck_publicbeta\n", "Beta", true},
		{"steamdeck_beta", "Preview", true},
	}
	for _, tt := range tests {
		c := steamClientChannelFromRaw(tt.raw)
		if c.Name != tt.name || c.IsBeta != tt.isBeta {
			t.Errorf("steamClientChannelFromRaw(%q) = %+v", tt.raw, c)
		}
	}
}

func TestSteamOSChannel(t *testing.T) {
	conf := "[Choices]\nVariant=steamdeck\nBranch=beta\n"
	raw := parseIniValue(strings.NewReader(conf), "Branch")
	if raw != "beta" {
		t.Fatalf("parseIniValue() = %q", raw)
	}
	tests := map[string]bool{"stable": false, "rel": false, "": false, "beta": true, "rc": true, "bc": true, "main": true}
	for raw, isBeta := range tests {
		if c := steamOSChannelFromRaw(raw); c.IsBeta != isBeta {
			t.Errorf("steamOSChannelFromRaw(%q).IsBeta = %v, want %v", raw, c.IsBeta, isBeta)
		}
	}
}

func TestBetaWarnings(t *testing.T) {
	stable := UpdateChannel{Name: "Stable"}
	beta := UpdateChannel{Name: "Beta", IsBeta: true}
	if w := getBetaWarnings(stable, stable, true); len(w) != 0 {
		t.Errorf("expected no warnings on stable, got %v", w)
	}
	w := getBetaWarnings(beta, beta, false)
	if len(w) != 1 || !strings.Contains(w[0], "Steam client: Beta") || !strings.Contains(w[0], "SteamOS: Beta") {
		t.Errorf("unexpected warnings %v", w)
	}
	if w := getBetaWarnings(beta, stable, true); len(w) != 2 || !strings.Contains(w[1], "Prerelease") {
		t.Errorf("expected Decky hint, got %v", w)
	}
	if w := getBetaWarnings(stable, beta, true); len(w) != 1 {
		t.Errorf("Decky hint should only appear with Steam client beta, got %v", w)
	}
}

func TestParseMeminfo(t *testing.T) {
	values := parseMeminfo(strings.NewReader("MemTotal:       12056780 kB\nMemAvailable:    7794812 kB\nHugePages_Total:       0\n"))
	if values["MemTotal"] != 12056780*1024 || values["MemAvailable"] != 7794812*1024 || values["HugePages_Total"] != 0 {
		t.Errorf("parseMeminfo() = %v", values)
	}
}

func TestUsageHelpers(t *testing.T) {
	gb := int64(GigabyteMultiplier)
	if got := formatUsage(3*gb, 12*gb); got != "3.0 GB / 12.0 GB (25%)" {
		t.Errorf("formatUsage() = %q", got)
	}
	if got := formatUsage(1, 0); got != "unknown" {
		t.Errorf("formatUsage() with zero total = %q", got)
	}
	if usageLevel(50, 100, 85, 95) != LevelNormal || usageLevel(90, 100, 85, 95) != LevelWarn || usageLevel(96, 100, 85, 95) != LevelBad {
		t.Error("usageLevel() thresholds wrong")
	}
	if _, ok := tempRow("x", -1, 80, 90); ok {
		t.Error("tempRow() should skip unknown sensors")
	}
	if r, _ := tempRow("x", 91, 80, 90); r.Level != LevelBad || r.Value != "91 °C" {
		t.Errorf("tempRow() = %+v", r)
	}
}

func TestBuildStatusSections(t *testing.T) {
	info := SystemInfo{
		OSName: "SteamOS", OSVersion: "3.9.9",
		ClientChannel: UpdateChannel{Name: "Beta", IsBeta: true},
		OSChannel:     UpdateChannel{Name: "Stable"},
		Decky:         true,
		NtsyncPresent: true,
		Swappiness:    60,
		Zram:          []SwapEntry{{Name: "/dev/zram0", SizeKB: 1024, Priority: 100}},
		Memory:        MemoryInfo{RAMTotal: 100, RAMAvailable: 3},
		Battery:       BatteryInfo{Present: true, Capacity: 50, Status: "Discharging", Health: 70, PowerW: -1},
		Sensors:       SensorInfo{CPUTemp: -1, GPUTemp: 50, SSDTemp: -1, BatteryTemp: -1, FanRPM: -1, APUPowerW: -1, GPUClockMHz: -1, GPUBusy: -1},
	}
	sections := BuildStatusSections(info, nil)
	find := func(section, label string) StatusRow {
		for _, s := range sections {
			if s.Title != section {
				continue
			}
			for _, r := range s.Rows {
				if r.Label == label {
					return r
				}
			}
		}
		t.Fatalf("row %s/%s not found", section, label)
		return StatusRow{}
	}
	if r := find("Updates", "Steam client"); r.Level != LevelWarn {
		t.Errorf("beta client should be a warning, got %+v", r)
	}
	if r := find("Updates", "SteamOS channel"); r.Level != LevelGood {
		t.Errorf("stable SteamOS should be good, got %+v", r)
	}
	if r := find("Updates", "Decky Loader"); !strings.Contains(r.Value, "Prerelease") {
		t.Errorf("Decky row should mention Prerelease, got %+v", r)
	}
	if r := find("Memory", "RAM (usable)"); r.Level != LevelBad {
		t.Errorf("97%% RAM usage should be bad, got %+v", r)
	}
	if r := find("Memory", "Swappiness"); r.Level != LevelGood {
		t.Errorf("60 with zram should be recommended, got %+v", r)
	}
	if r := find("Storage", "Shader cache (SSD)"); r.Value != "calculating..." {
		t.Errorf("sizes should be pending, got %+v", r)
	}
	if r := find("Hardware", "Battery health"); r.Level != LevelWarn {
		t.Errorf("70%% health should warn, got %+v", r)
	}
	find("Hardware", "GPU temperature")
	if strings.Contains(statusLayoutKey(sections), "CPU temperature") {
		t.Error("unknown CPU temperature should be skipped")
	}
	if !strings.Contains(formatSections(sections), "! Steam client:") {
		t.Error("formatSections() should mark warnings with '!'")
	}
}

func TestDisplayLinkStatus(t *testing.T) {
	kernel := "7.2.15-valve1-nofrl2-1-neptune-72-g6733856ed39d"
	dkms := "evdi/1.15.1, " + kernel + ", x86_64: installed\n"
	if !dkmsBuiltForKernel(dkms, kernel) {
		t.Error("evdi should be detected as built for the running kernel")
	}
	if dkmsBuiltForKernel(dkms, "7.3.0-valve1") {
		t.Error("evdi built for another kernel must not count")
	}
	if dkmsBuiltForKernel("evdi/1.15.1: added\n", kernel) {
		t.Error("evdi only added (not built) must not count")
	}

	ok := DisplayLinkStatus{PackagesInstalled: true, ModuleBuilt: true, ServiceActive: true, DockConnected: true, WasInstalled: true}
	if !ok.Installed() || ok.NeedsRepair() {
		t.Errorf("fully installed driver: %+v", ok)
	}
	if text, level := ok.Summary(); level != LevelGood || !strings.Contains(text, "dock connected") {
		t.Errorf("Summary() = %q, %v", text, level)
	}
	afterUpdate := DisplayLinkStatus{WasInstalled: true}
	if afterUpdate.Installed() || !afterUpdate.NeedsRepair() {
		t.Errorf("after SteamOS update the driver should need repair: %+v", afterUpdate)
	}
	if _, level := afterUpdate.Summary(); level != LevelBad {
		t.Error("repair state should be shown as bad")
	}
	newKernel := DisplayLinkStatus{PackagesInstalled: true}
	if !newKernel.NeedsRepair() {
		t.Error("packages present but module not built for this kernel should need repair")
	}
	if (DisplayLinkStatus{}).NeedsRepair() {
		t.Error("never installed should not need repair")
	}
}

func TestDisplayLinkScriptsEmbedded(t *testing.T) {
	for _, name := range []string{"displaylink-manager.sh", "displaylink-setup.sh", "askpass.sh"} {
		content, err := displayLinkScripts.ReadFile("scripts/displaylink/" + name)
		if err != nil || len(content) == 0 {
			t.Errorf("%s is not embedded: %v", name, err)
		}
	}
	manager, _ := displayLinkScripts.ReadFile("scripts/displaylink/displaylink-manager.sh")
	if !strings.Contains(string(manager), `"--install"`) {
		t.Error("manager script must support --install")
	}
}

func TestExtractDisplayLinkScripts(t *testing.T) {
	old := DisplayLinkDir
	DisplayLinkDir = t.TempDir()
	defer func() { DisplayLinkDir = old }()

	// Files created by the manager must survive an extraction.
	marker := DisplayLinkDir + "/.installed"
	if err := os.WriteFile(marker, nil, 0644); err != nil {
		t.Fatal(err)
	}
	if err := extractDisplayLinkScripts(); err != nil {
		t.Fatal(err)
	}
	if err := extractDisplayLinkScripts(); err != nil {
		t.Fatalf("second extraction failed: %v", err)
	}
	info, err := os.Stat(DisplayLinkDir + "/displaylink-manager.sh")
	if err != nil || info.Mode().Perm()&0100 == 0 {
		t.Errorf("manager script missing or not executable: %v", err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Error("extraction removed the .installed marker")
	}
}

const upstreamUpdateEntry = `#!/usr/bin/env xdg-open
[Desktop Entry]
Name=Update CryoUtilities
Exec=curl https://raw.githubusercontent.com/Mori-Takahashi/steam-deck-utilities/main/install.sh | bash -s --
Icon=bittorrent-sync
`

const localUpdateEntry = `#!/usr/bin/env xdg-open
[Desktop Entry]
Name=Update CryoUtilities
Exec=bash /home/deck/.cryo_utilities/update.sh
Icon=bittorrent-sync
`

func TestUpdateEntryDownloadsRelease(t *testing.T) {
	if !updateEntryDownloadsRelease(upstreamUpdateEntry) {
		t.Error("upstream entry not detected")
	}
	if updateEntryDownloadsRelease(localUpdateEntry) {
		t.Error("local update.sh entry flagged as upstream")
	}
}

func TestBuildInfo(t *testing.T) {
	marker := parseOSRelease(strings.NewReader(
		"# comment\nversion=2.3.0\ncommit=abc1234\ndirty=true\ndate=2026-12-16\nsha256=deadbeef\n"))

	official := buildInfoFrom(nil, "deadbeef", []string{upstreamUpdateEntry})
	if official.Local || official.Stale || official.statusRow().Level != LevelNormal {
		t.Errorf("official build misdetected: %+v", official)
	}

	protected := buildInfoFrom(marker, "deadbeef", []string{localUpdateEntry, localUpdateEntry})
	if !protected.Local || !protected.UpdateProtected || !protected.Dirty || protected.Commit != "abc1234" {
		t.Errorf("protected local build misdetected: %+v", protected)
	}
	if row := protected.statusRow(); row.Level != LevelGood || !strings.Contains(row.Value, "abc1234") {
		t.Errorf("unexpected row: %+v", row)
	}

	unprotected := buildInfoFrom(marker, "deadbeef", []string{localUpdateEntry, upstreamUpdateEntry})
	if unprotected.UpdateProtected || unprotected.statusRow().Level != LevelWarn {
		t.Errorf("unprotected local build misdetected: %+v", unprotected)
	}

	stale := buildInfoFrom(marker, "0123", []string{localUpdateEntry})
	if stale.Local || !stale.Stale || stale.statusRow().Level != LevelWarn {
		t.Errorf("stale marker misdetected: %+v", stale)
	}
}

func TestFormatSectionsMarkers(t *testing.T) {
	out := formatSections([]StatusSection{{Title: "Kernel tweaks", Rows: []StatusRow{
		{"A", "1", LevelNormal}, {"Long label", "2", LevelWarn}, {"C", "3", LevelBad}}}})
	for _, want := range []string{"== Kernel tweaks ==", "  A:          1", "! Long label: 2", "X C:          3"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}
