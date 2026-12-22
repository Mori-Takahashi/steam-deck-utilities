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
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// SystemInfo A read-only snapshot of everything relevant for performance on the Deck.
type SystemInfo struct {
	OSName        string
	OSVersion     string
	OSBuild       string
	Kernel        string
	Model         string
	MemTotalKB    int64
	Zram          []SwapEntry
	ZramAlgorithm string
	SwapFile      string
	SwapFileSize  int64
	Swappiness    int
	NtsyncPresent bool
	SchedExtState string
	SchedExtOps   string
	ScxEnabled    bool
	GEProton      []string
	ValveProton   []string
	FreeHomeBytes int64
	ClientChannel UpdateChannel
	OSChannel     UpdateChannel
	Decky         bool
	Memory        MemoryInfo
	Drives        []DriveInfo
	Battery       BatteryInfo
	Sensors       SensorInfo
	Uptime        time.Duration
	DisplayLink   DisplayLinkStatus
	Build         BuildInfo
}

// parseOSRelease parses /etc/os-release style content into a map.
func parseOSRelease(r io.Reader) map[string]string {
	values := map[string]string{}
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		values[key] = strings.Trim(value, `"'`)
	}
	return values
}

// readFirstLine returns the trimmed content of a small sysfs/procfs file.
func readFirstLine(path string) string {
	content, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(strings.SplitN(string(content), "\n", 2)[0])
}

// getDeviceModel translates the DMI board name to a human-readable model.
func getDeviceModel() string {
	board := readFirstLine("/sys/devices/virtual/dmi/id/board_name")
	switch board {
	case "Jupiter":
		return "Steam Deck LCD (Jupiter)"
	case "Galileo":
		return "Steam Deck OLED (Galileo)"
	case "":
		return "Unknown"
	default:
		return board
	}
}

// getMemTotalKB returns MemTotal from /proc/meminfo.
func getMemTotalKB() int64 {
	file, err := os.Open("/proc/meminfo")
	if err != nil {
		return 0
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) >= 2 && fields[0] == "MemTotal:" {
			v, _ := strconv.ParseInt(fields[1], 10, 64)
			return v
		}
	}
	return 0
}

// getZramAlgorithm returns the active compression algorithm of zram0, e.g. "zstd".
func getZramAlgorithm() string {
	line := readFirstLine("/sys/block/zram0/comp_algorithm")
	for _, field := range strings.Fields(line) {
		if strings.HasPrefix(field, "[") {
			return strings.Trim(field, "[]")
		}
	}
	return line
}

////////////////////////
// sched_ext / LAVD   //
////////////////////////

// getSchedExtState returns the sched_ext state ("enabled"/"disabled") and the name of the running scheduler.
func getSchedExtState() (string, string) {
	state := readFirstLine(filepath.Join(SchedExtRoot, "state"))
	ops := readFirstLine(filepath.Join(SchedExtRoot, "root", "ops"))
	return state, ops
}

// isSchedExtSupported reports whether the kernel supports sched_ext and SteamOS ships the scx service.
func isSchedExtSupported() bool {
	if !doesFileExist(SchedExtRoot) {
		return false
	}
	return exec.Command("systemctl", "cat", ScxServiceName).Run() == nil
}

// isScxEnabled reports whether the scx service is enabled to start at boot.
func isScxEnabled() bool {
	out, _ := exec.Command("systemctl", "is-enabled", ScxServiceName).Output()
	return strings.TrimSpace(string(out)) == "enabled"
}

// isScxActive reports whether the scx service is running right now.
func isScxActive() bool {
	out, _ := exec.Command("systemctl", "is-active", ScxServiceName).Output()
	return strings.TrimSpace(string(out)) == "active"
}

// EnableScxScheduler EXPERIMENTAL: enables and starts the sched_ext scheduler configured by SteamOS
// (/etc/default/scx, scx_lavd by default).
func EnableScxScheduler() error {
	if !isSchedExtSupported() {
		return fmt.Errorf("sched_ext or %s is not available on this system", ScxServiceName)
	}
	CryoUtils.InfoLog.Println("Enabling", ScxServiceName, "...")
	out, err := exec.Command("sudo", "systemctl", "enable", "--now", ScxServiceName).CombinedOutput()
	if err != nil {
		return fmt.Errorf("error enabling %s: %s", ScxServiceName, strings.TrimSpace(string(out)))
	}
	return nil
}

// DisableScxScheduler Stops the sched_ext scheduler and returns to the kernel default scheduler.
func DisableScxScheduler() error {
	CryoUtils.InfoLog.Println("Disabling", ScxServiceName, "...")
	out, err := exec.Command("sudo", "systemctl", "disable", "--now", ScxServiceName).CombinedOutput()
	if err != nil {
		return fmt.Errorf("error disabling %s: %s", ScxServiceName, strings.TrimSpace(string(out)))
	}
	return nil
}

// ToggleScxScheduler Simple one-function toggle for the button to use
func ToggleScxScheduler() error {
	if isScxEnabled() || isScxActive() {
		return DisableScxScheduler()
	}
	return EnableScxScheduler()
}

////////////////////////
// Proton / ntsync    //
////////////////////////

var geProtonRegex = regexp.MustCompile(`^GE-Proton(\d+)-(\d+)`)
var valveProtonRegex = regexp.MustCompile(`^Proton (\d+)\.\d+`)

// parseGEProtonVersion returns major and minor of a GE-Proton folder name such as "GE-Proton10-10".
func parseGEProtonVersion(name string) (int, int, bool) {
	m := geProtonRegex.FindStringSubmatch(name)
	if m == nil {
		return 0, 0, false
	}
	major, _ := strconv.Atoi(m[1])
	minor, _ := strconv.Atoi(m[2])
	return major, minor, true
}

// parseValveProtonMajor returns the major version of a Valve Proton folder name such as "Proton 11.0".
func parseValveProtonMajor(name string) (int, bool) {
	m := valveProtonRegex.FindStringSubmatch(name)
	if m == nil {
		return 0, false
	}
	major, _ := strconv.Atoi(m[1])
	return major, true
}

// geProtonSupportsNtsync reports whether a GE-Proton version enables ntsync by default.
func geProtonSupportsNtsync(name string) bool {
	major, minor, ok := parseGEProtonVersion(name)
	if !ok {
		return false
	}
	if major != GEProtonNtsyncMajor {
		return major > GEProtonNtsyncMajor
	}
	return minor >= GEProtonNtsyncMinor
}

// sortGEProton sorts GE-Proton versions from newest to oldest.
func sortGEProton(versions []string) {
	sort.SliceStable(versions, func(i, j int) bool {
		ai, bi, _ := parseGEProtonVersion(versions[i])
		aj, bj, _ := parseGEProtonVersion(versions[j])
		if ai != aj {
			return ai > aj
		}
		return bi > bj
	})
}

// getInstalledGEProton lists custom compatibility tools (GE-Proton etc.).
func getInstalledGEProton() []string {
	var versions []string
	seen := map[string]bool{}
	for _, dir := range []string{
		filepath.Join(SteamDataRoot, "compatibilitytools.d"),
		filepath.Join(HomeDirectory, ".steam/root/compatibilitytools.d"),
	} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if _, _, ok := parseGEProtonVersion(e.Name()); ok && !seen[e.Name()] {
				seen[e.Name()] = true
				versions = append(versions, e.Name())
			}
		}
	}
	sortGEProton(versions)
	return versions
}

// getInstalledValveProton lists Valve Proton versions in the internal Steam library.
func getInstalledValveProton() []string {
	var versions []string
	entries, err := os.ReadDir(filepath.Join(SteamDataRoot, "steamapps/common"))
	if err != nil {
		return nil
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "Proton") {
			versions = append(versions, e.Name())
		}
	}
	// Newest numbered version first; "Proton - Experimental", "Proton Hotfix" etc. go last.
	sort.SliceStable(versions, func(i, j int) bool {
		mi, oki := parseValveProtonMajor(versions[i])
		mj, okj := parseValveProtonMajor(versions[j])
		if oki != okj {
			return oki
		}
		return mi > mj
	})
	return versions
}

// getProtonAdvice returns a short recommendation about Proton and ntsync, and whether everything is fine.
func getProtonAdvice(info SystemInfo) (string, bool) {
	if !info.NtsyncPresent {
		return "ntsync is not available on this SteamOS version. Update SteamOS (3.7.20+).", false
	}
	for _, v := range info.GEProton {
		if geProtonSupportsNtsync(v) {
			return fmt.Sprintf("%s uses ntsync automatically.", v), true
		}
	}
	for _, v := range info.ValveProton {
		if major, ok := parseValveProtonMajor(v); ok && major >= ValveProtonNtsyncMajor {
			if len(info.GEProton) > 0 {
				return fmt.Sprintf("%s supports ntsync. Your GE-Proton (%s) is older than GE-Proton%d-%d: "+
					"update it with ProtonUp-Qt.", v, info.GEProton[0], GEProtonNtsyncMajor, GEProtonNtsyncMinor), false
			}
			return fmt.Sprintf("%s supports ntsync.", v), true
		}
	}
	if len(info.GEProton) > 0 {
		return fmt.Sprintf("Newest GE-Proton is %s (no ntsync). Install GE-Proton%d-%d or newer via ProtonUp-Qt.",
			info.GEProton[0], GEProtonNtsyncMajor, GEProtonNtsyncMinor), false
	}
	return "Install a current GE-Proton via ProtonUp-Qt or use Proton 11+ to benefit from ntsync.", false
}

// GetSystemInfo collects the current system state. It never changes anything.
func GetSystemInfo() SystemInfo {
	var info SystemInfo

	if f, err := os.Open("/etc/os-release"); err == nil {
		values := parseOSRelease(f)
		f.Close()
		info.OSName = values["NAME"]
		info.OSVersion = values["VERSION_ID"]
		info.OSBuild = values["BUILD_ID"]
	}
	info.Kernel = readFirstLine("/proc/sys/kernel/osrelease")
	info.Model = getDeviceModel()
	info.MemTotalKB = getMemTotalKB()
	info.Zram = getZramDevices()
	if len(info.Zram) > 0 {
		info.ZramAlgorithm = getZramAlgorithm()
	}
	if location, err := getSwapFileLocation(); err == nil {
		info.SwapFile = location
		if st, err := os.Stat(location); err == nil {
			info.SwapFileSize = st.Size()
		}
	}
	info.Swappiness, _ = getSwappinessValue()
	info.NtsyncPresent = doesFileExist(NtsyncDevice)
	info.SchedExtState, info.SchedExtOps = getSchedExtState()
	info.ScxEnabled = isScxEnabled()
	info.GEProton = getInstalledGEProton()
	info.ValveProton = getInstalledValveProton()
	info.FreeHomeBytes, _ = getFreeSpace("/home")
	info.ClientChannel = getSteamClientChannel()
	info.OSChannel = getSteamOSChannel()
	info.Decky = isDeckyInstalled()
	info.Memory = GetMemoryInfo()
	info.Drives = GetDrives()
	info.Battery = GetBatteryInfo()
	info.Sensors = GetSensorInfo()
	info.Uptime = getUptime()
	info.DisplayLink = GetDisplayLinkStatus()
	info.Build = GetBuildInfo()
	return info
}

// StatusLevel How a status value should be highlighted.
type StatusLevel int

const (
	LevelNormal StatusLevel = iota
	LevelGood
	LevelWarn
	LevelBad
)

// StatusRow One "label: value" line of the status overview.
type StatusRow struct {
	Label string
	Value string
	Level StatusLevel
}

// StatusSection A titled group of status rows.
type StatusSection struct {
	Title string
	Rows  []StatusRow
}

// formatBytes formats a byte count as GB with one decimal.
func formatBytes(bytes int64) string {
	return fmt.Sprintf("%.1f GB", float64(bytes)/float64(GigabyteMultiplier))
}

// formatUsage formats "used / total (percent)".
func formatUsage(used, total int64) string {
	if total <= 0 {
		return "unknown"
	}
	return fmt.Sprintf("%s / %s (%d%%)", formatBytes(used), formatBytes(total), used*100/total)
}

// usageLevel highlights high usage: warn from warnPct, bad from badPct.
func usageLevel(used, total int64, warnPct, badPct int64) StatusLevel {
	if total <= 0 {
		return LevelNormal
	}
	pct := used * 100 / total
	switch {
	case pct >= badPct:
		return LevelBad
	case pct >= warnPct:
		return LevelWarn
	}
	return LevelNormal
}

// tempRow returns a temperature row, highlighted from warn/bad °C. Unknown sensors are skipped.
func tempRow(label string, celsius, warn, bad float64) (StatusRow, bool) {
	if celsius < 0 {
		return StatusRow{}, false
	}
	level := LevelNormal
	switch {
	case celsius >= bad:
		level = LevelBad
	case celsius >= warn:
		level = LevelWarn
	}
	return StatusRow{label, fmt.Sprintf("%.0f °C", celsius), level}, true
}

// formatDuration formats an uptime like "2d 3h 4m".
func formatDuration(d time.Duration) string {
	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60
	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
	}
	return fmt.Sprintf("%dh %dm", hours, minutes)
}

// BuildStatusSections turns a SystemInfo into display sections. dataSizes may be nil while still being calculated.
func BuildStatusSections(info SystemInfo, dataSizes *SteamDataSizes) []StatusSection {
	var sections []StatusSection

	// Updates
	updates := StatusSection{Title: "Updates"}
	channelRow := func(label string, c UpdateChannel) StatusRow {
		if c.IsBeta {
			return StatusRow{label, c.Name + " (beta channel active)", LevelWarn}
		}
		return StatusRow{label, c.Name, LevelGood}
	}
	updates.Rows = append(updates.Rows,
		info.Build.statusRow(),
		channelRow("Steam client", info.ClientChannel),
		channelRow("SteamOS channel", info.OSChannel),
		StatusRow{"SteamOS", fmt.Sprintf("%s %s (build %s)", info.OSName, info.OSVersion, info.OSBuild), LevelNormal},
	)
	switch {
	case info.Decky && info.ClientChannel.IsBeta:
		updates.Rows = append(updates.Rows, StatusRow{"Decky Loader", "installed, use the 'Prerelease' update channel with Steam beta", LevelWarn})
	case info.Decky:
		updates.Rows = append(updates.Rows, StatusRow{"Decky Loader", "installed", LevelGood})
	default:
		updates.Rows = append(updates.Rows, StatusRow{"Decky Loader", "not installed", LevelNormal})
	}
	sections = append(sections, updates)

	// System
	sections = append(sections, StatusSection{Title: "System", Rows: []StatusRow{
		{"Device", info.Model, LevelNormal},
		{"Kernel", info.Kernel, LevelNormal},
		{"Uptime", formatDuration(info.Uptime), LevelNormal},
	}})

	// Memory
	mem := StatusSection{Title: "Memory"}
	m := info.Memory
	ramUsed := m.RAMTotal - m.RAMAvailable
	mem.Rows = append(mem.Rows, StatusRow{"RAM (usable)", formatUsage(ramUsed, m.RAMTotal), usageLevel(ramUsed, m.RAMTotal, 85, 95)})
	if m.VRAMTotal > 0 {
		mem.Rows = append(mem.Rows, StatusRow{"VRAM (dedicated)", formatUsage(m.VRAMUsed, m.VRAMTotal), LevelNormal})
	}
	if m.GTTTotal > 0 {
		mem.Rows = append(mem.Rows, StatusRow{"GPU shared memory", formatUsage(m.GTTUsed, m.GTTTotal), LevelNormal})
	}
	if len(info.Zram) > 0 {
		var size, used int64
		for _, z := range info.Zram {
			size += z.SizeKB * 1024
			used += z.UsedKB * 1024
		}
		mem.Rows = append(mem.Rows, StatusRow{"zram", fmt.Sprintf("%s used of %s, %s", formatBytes(used), formatBytes(size), info.ZramAlgorithm), LevelGood})
	} else {
		mem.Rows = append(mem.Rows, StatusRow{"zram", "not active", LevelNormal})
	}
	if info.SwapFile != "" {
		mem.Rows = append(mem.Rows, StatusRow{"Swap file", fmt.Sprintf("%s, %s", info.SwapFile, formatBytes(info.SwapFileSize)), LevelNormal})
	} else {
		mem.Rows = append(mem.Rows, StatusRow{"Swap file", "none", LevelNormal})
	}
	swapUsed := m.SwapTotal - m.SwapFree
	mem.Rows = append(mem.Rows, StatusRow{"Swap used (total)", formatUsage(swapUsed, m.SwapTotal), LevelNormal})
	recommended := getRecommendedSwappinessFor(len(info.Zram) > 0)
	if strconv.Itoa(info.Swappiness) == recommended {
		mem.Rows = append(mem.Rows, StatusRow{"Swappiness", fmt.Sprintf("%d (recommended)", info.Swappiness), LevelGood})
	} else {
		mem.Rows = append(mem.Rows, StatusRow{"Swappiness", fmt.Sprintf("%d (recommended: %s)", info.Swappiness, recommended), LevelWarn})
	}
	sections = append(sections, mem)

	// Storage
	storage := StatusSection{Title: "Storage"}
	for _, d := range info.Drives {
		used := d.Total - d.Free
		storage.Rows = append(storage.Rows, StatusRow{d.Name, fmt.Sprintf("%s free, %s", formatBytes(d.Free), formatUsage(used, d.Total)), usageLevel(used, d.Total, 90, 97)})
	}
	if dataSizes != nil {
		storage.Rows = append(storage.Rows,
			StatusRow{"Shader cache (SSD)", formatBytes(dataSizes.ShaderCache), LevelNormal},
			StatusRow{"Proton prefixes (SSD)", formatBytes(dataSizes.CompatData), LevelNormal})
	} else {
		storage.Rows = append(storage.Rows,
			StatusRow{"Shader cache (SSD)", "calculating...", LevelNormal},
			StatusRow{"Proton prefixes (SSD)", "calculating...", LevelNormal})
	}
	sections = append(sections, storage)

	// Hardware
	hw := StatusSection{Title: "Hardware"}
	if b := info.Battery; b.Present {
		value := fmt.Sprintf("%d%% (%s)", b.Capacity, b.Status)
		if b.PowerW >= 0 {
			value += fmt.Sprintf(", %.1f W", b.PowerW)
		}
		level := LevelNormal
		if b.Capacity >= 0 && b.Capacity <= 15 && b.Status != "Charging" {
			level = LevelWarn
		}
		hw.Rows = append(hw.Rows, StatusRow{"Battery", value, level})
		if b.Health >= 0 {
			level := LevelGood
			if b.Health < 80 {
				level = LevelWarn
			}
			hw.Rows = append(hw.Rows, StatusRow{"Battery health", fmt.Sprintf("%.0f%% of design capacity", b.Health), level})
		}
	}
	s := info.Sensors
	for _, r := range []struct {
		label            string
		value, warn, bad float64
	}{
		{"CPU temperature", s.CPUTemp, 85, 95},
		{"GPU temperature", s.GPUTemp, 85, 95},
		{"SSD temperature", s.SSDTemp, 70, 80},
		{"Battery temperature", s.BatteryTemp, 45, 55},
	} {
		if row, ok := tempRow(r.label, r.value, r.warn, r.bad); ok {
			hw.Rows = append(hw.Rows, row)
		}
	}
	if s.FanRPM >= 0 {
		hw.Rows = append(hw.Rows, StatusRow{"Fan", fmt.Sprintf("%d RPM", s.FanRPM), LevelNormal})
	}
	if s.APUPowerW >= 0 {
		hw.Rows = append(hw.Rows, StatusRow{"APU power", fmt.Sprintf("%.1f W", s.APUPowerW), LevelNormal})
	}
	if s.GPUClockMHz >= 0 {
		value := fmt.Sprintf("%d MHz", s.GPUClockMHz)
		if s.GPUBusy >= 0 {
			value += fmt.Sprintf(", %d%% load", s.GPUBusy)
		}
		hw.Rows = append(hw.Rows, StatusRow{"GPU", value, LevelNormal})
	}
	if dl := info.DisplayLink; dl.Installed() || dl.NeedsRepair() || dl.DockConnected {
		text, level := dl.Summary()
		if !dl.Installed() && !dl.NeedsRepair() && dl.DockConnected {
			text, level = "Dock connected, driver not installed (see Software tab)", LevelWarn
		}
		hw.Rows = append(hw.Rows, StatusRow{"DisplayLink (EXPERIMENTAL)", text, level})
	}
	sections = append(sections, hw)

	// Gaming
	gaming := StatusSection{Title: "Gaming"}
	if info.NtsyncPresent {
		gaming.Rows = append(gaming.Rows, StatusRow{"ntsync", "available", LevelGood})
	} else {
		gaming.Rows = append(gaming.Rows, StatusRow{"ntsync", "not available (update SteamOS)", LevelBad})
	}
	geProton := "none"
	if len(info.GEProton) > 0 {
		geProton = strings.Join(info.GEProton, ", ")
	}
	valveProton := "none found"
	if len(info.ValveProton) > 0 {
		valveProton = strings.Join(info.ValveProton, ", ")
	}
	advice, ok := getProtonAdvice(info)
	adviceLevel := LevelGood
	if !ok {
		adviceLevel = LevelWarn
	}
	gaming.Rows = append(gaming.Rows,
		StatusRow{"GE-Proton", geProton, LevelNormal},
		StatusRow{"Valve Proton", valveProton, LevelNormal},
		StatusRow{"Proton advice", advice, adviceLevel})
	if info.SchedExtState == "enabled" && info.SchedExtOps != "" {
		gaming.Rows = append(gaming.Rows, StatusRow{"CPU scheduler", info.SchedExtOps + " (EXPERIMENTAL)", LevelWarn})
	} else {
		gaming.Rows = append(gaming.Rows, StatusRow{"CPU scheduler", "SteamOS default", LevelNormal})
	}
	sections = append(sections, gaming)

	return sections
}

// formatSections renders status sections as plain text for the CLI.
func formatSections(sections []StatusSection) string {
	var b strings.Builder
	for i, section := range sections {
		if i > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "== %s ==\n", section.Title)
		width := 0
		for _, row := range section.Rows {
			if len(row.Label) > width {
				width = len(row.Label)
			}
		}
		for _, row := range section.Rows {
			marker := " "
			switch row.Level {
			case LevelWarn:
				marker = "!"
			case LevelBad:
				marker = "X"
			}
			fmt.Fprintf(&b, "%s %-*s %s\n", marker, width+1, row.Label+":", row.Value)
		}
	}
	return b.String()
}

// StatusReport returns the current system status as text (CLI "status" command).
func StatusReport() string {
	info := GetSystemInfo()
	var b strings.Builder
	for _, w := range getBetaWarnings(info.ClientChannel, info.OSChannel, info.Decky) {
		fmt.Fprintf(&b, "! %s\n", w)
	}
	if b.Len() > 0 {
		b.WriteString("\n")
	}
	sizes := GetSteamDataSizes()
	b.WriteString(formatSections(BuildStatusSections(info, &sizes)))
	return b.String()
}
