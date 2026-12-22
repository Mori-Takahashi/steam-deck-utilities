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
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/moby/sys/mountinfo"
	"golang.org/x/sys/unix"
)

////////////////////////
// Update channels    //
////////////////////////

// SteamClientBetaFile Steam writes the selected client beta here; the file is missing on the stable channel.
var SteamClientBetaFile = filepath.Join(SteamDataRoot, "package", "beta")

// SteamOSPreferencesFile SteamOS stores the selected OS update branch here.
var SteamOSPreferencesFile = "/etc/steamos-atomupd/preferences.conf"

// UpdateChannel describes the selected update channel of the Steam client or SteamOS.
type UpdateChannel struct {
	Name   string // human-readable, e.g. "Beta"
	Raw    string // raw value, e.g. "steamdeck_publicbeta"
	IsBeta bool   // anything other than stable
}

// steamClientChannelFromRaw maps the content of Steam's package/beta file to a channel.
func steamClientChannelFromRaw(raw string) UpdateChannel {
	raw = strings.TrimSpace(raw)
	switch {
	case raw == "" || raw == "steamdeck_stable":
		return UpdateChannel{Name: "Stable", Raw: raw}
	case strings.Contains(raw, "publicbeta"):
		return UpdateChannel{Name: "Beta", Raw: raw, IsBeta: true}
	default:
		// steamdeck_beta and others are Valve's preview channels.
		return UpdateChannel{Name: "Preview", Raw: raw, IsBeta: true}
	}
}

// steamOSChannelFromRaw maps a SteamOS branch name to a channel.
func steamOSChannelFromRaw(raw string) UpdateChannel {
	raw = strings.TrimSpace(raw)
	switch strings.ToLower(raw) {
	case "", "rel", "stable":
		return UpdateChannel{Name: "Stable", Raw: raw}
	case "beta", "rc":
		return UpdateChannel{Name: "Beta", Raw: raw, IsBeta: true}
	default:
		// "bc"/"preview", "main" and other internal branches.
		return UpdateChannel{Name: "Preview (" + raw + ")", Raw: raw, IsBeta: true}
	}
}

// parseIniValue returns the value of key from a simple ini/conf file (first match, any section).
func parseIniValue(r io.Reader, key string) string {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		k, v, found := strings.Cut(strings.TrimSpace(scanner.Text()), "=")
		if found && strings.TrimSpace(k) == key {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// getSteamClientChannel returns the selected Steam client update channel.
func getSteamClientChannel() UpdateChannel {
	content, err := os.ReadFile(SteamClientBetaFile)
	if err != nil {
		return steamClientChannelFromRaw("")
	}
	return steamClientChannelFromRaw(string(content))
}

// getSteamOSChannel returns the selected SteamOS update branch.
func getSteamOSChannel() UpdateChannel {
	f, err := os.Open(SteamOSPreferencesFile)
	if err != nil {
		return UpdateChannel{Name: "Unknown"}
	}
	defer f.Close()
	return steamOSChannelFromRaw(parseIniValue(f, "Branch"))
}

// isDeckyInstalled reports whether Decky Loader is installed.
func isDeckyInstalled() bool {
	for _, s := range RecommendedSoftware {
		if s.Name == "Decky Loader" {
			return s.IsInstalled()
		}
	}
	return false
}

// getBetaWarnings returns short notices about active beta channels, empty if everything is stable.
func getBetaWarnings(client UpdateChannel, os UpdateChannel, decky bool) []string {
	var active []string
	if client.IsBeta {
		active = append(active, "Steam client: "+client.Name)
	}
	if os.IsBeta {
		active = append(active, "SteamOS: "+os.Name)
	}
	if len(active) == 0 {
		return nil
	}
	warnings := []string{
		"BETA active (" + strings.Join(active, ", ") + "). Issues may come from the beta, not from a tweak.",
	}
	if decky && client.IsBeta {
		warnings = append(warnings, "Decky Loader + Steam beta: set Decky's update channel to 'Prerelease'.")
	}
	return warnings
}

////////////////////////
// Memory             //
////////////////////////

// MemoryInfo RAM, swap and GPU memory usage in bytes.
type MemoryInfo struct {
	RAMTotal, RAMAvailable int64
	SwapTotal, SwapFree    int64
	VRAMTotal, VRAMUsed    int64
	GTTTotal, GTTUsed      int64
}

// parseMeminfo reads selected /proc/meminfo values (in bytes).
func parseMeminfo(r io.Reader) map[string]int64 {
	values := map[string]int64{}
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 {
			continue
		}
		v, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil {
			continue
		}
		if len(fields) >= 3 && fields[2] == "kB" {
			v *= 1024
		}
		values[strings.TrimSuffix(fields[0], ":")] = v
	}
	return values
}

// readInt64 reads an integer from a sysfs file.
func readInt64(path string) (int64, bool) {
	v, err := strconv.ParseInt(readFirstLine(path), 10, 64)
	return v, err == nil
}

// findGPUDevice returns the sysfs device directory of the amdgpu card.
func findGPUDevice() string {
	matches, _ := filepath.Glob("/sys/class/drm/card*/device/mem_info_vram_total")
	if len(matches) == 0 {
		return ""
	}
	return filepath.Dir(matches[0])
}

// GetMemoryInfo collects RAM, swap and GPU memory usage.
func GetMemoryInfo() MemoryInfo {
	var m MemoryInfo
	if f, err := os.Open("/proc/meminfo"); err == nil {
		values := parseMeminfo(f)
		f.Close()
		m.RAMTotal = values["MemTotal"]
		m.RAMAvailable = values["MemAvailable"]
		m.SwapTotal = values["SwapTotal"]
		m.SwapFree = values["SwapFree"]
	}
	if gpu := findGPUDevice(); gpu != "" {
		m.VRAMTotal, _ = readInt64(filepath.Join(gpu, "mem_info_vram_total"))
		m.VRAMUsed, _ = readInt64(filepath.Join(gpu, "mem_info_vram_used"))
		m.GTTTotal, _ = readInt64(filepath.Join(gpu, "mem_info_gtt_total"))
		m.GTTUsed, _ = readInt64(filepath.Join(gpu, "mem_info_gtt_used"))
	}
	return m
}

////////////////////////
// Storage            //
////////////////////////

// DriveInfo Size and free space of a mounted drive.
type DriveInfo struct {
	Name       string
	Mountpoint string
	Total      int64
	Free       int64
}

// GetDrives returns the internal SSD (/home) and all mounted external drives (microSD, USB).
func GetDrives() []DriveInfo {
	var drives []DriveInfo
	add := func(name, mountpoint string) {
		var stat unix.Statfs_t
		if err := unix.Statfs(mountpoint, &stat); err != nil {
			return
		}
		drives = append(drives, DriveInfo{
			Name:       name,
			Mountpoint: mountpoint,
			Total:      int64(stat.Blocks * uint64(stat.Bsize)),
			Free:       int64(stat.Bavail * uint64(stat.Bsize)),
		})
	}
	add("Internal SSD", "/home")
	if mounts, err := mountinfo.GetMounts(mountinfo.PrefixFilter(MountDirectory)); err == nil {
		for _, m := range mounts {
			name := "External drive"
			if strings.HasPrefix(m.Source, "/dev/mmcblk") {
				name = "microSD card"
			}
			add(name, m.Mountpoint)
		}
	}
	return drives
}

// SteamDataSizes Disk usage of Steam's shader cache and Proton prefixes on the internal SSD.
type SteamDataSizes struct {
	ShaderCache int64
	CompatData  int64
}

// GetSteamDataSizes walks the shader cache and compatdata folders. This can take a few seconds.
func GetSteamDataSizes() SteamDataSizes {
	return SteamDataSizes{
		ShaderCache: getDirectorySize(SteamShaderRoot),
		CompatData:  getDirectorySize(SteamCompatRoot),
	}
}

////////////////////////
// Hardware sensors   //
////////////////////////

// BatteryInfo Battery state. Values are -1 when unknown.
type BatteryInfo struct {
	Present  bool
	Capacity int     // percent
	Status   string  // Charging, Discharging, Full, ...
	Health   float64 // percent of design capacity
	PowerW   float64 // current charge/discharge power in watts
}

// SensorInfo Temperatures (°C), fan speed and APU power.
type SensorInfo struct {
	CPUTemp     float64
	GPUTemp     float64
	SSDTemp     float64
	BatteryTemp float64
	FanRPM      int64
	APUPowerW   float64
	GPUClockMHz int64
	GPUBusy     int64
}

// findHwmon returns the hwmon directory with the given name, e.g. "k10temp".
func findHwmon(name string) string {
	dirs, _ := filepath.Glob("/sys/class/hwmon/hwmon*")
	for _, d := range dirs {
		if readFirstLine(filepath.Join(d, "name")) == name {
			return d
		}
	}
	return ""
}

// readTemp reads a millidegree hwmon temperature and returns °C, or -1.
func readTemp(hwmon, file string) float64 {
	if hwmon == "" {
		return -1
	}
	v, ok := readInt64(filepath.Join(hwmon, file))
	if !ok {
		return -1
	}
	return float64(v) / 1000
}

// GetBatteryInfo reads the battery state from sysfs.
func GetBatteryInfo() BatteryInfo {
	b := BatteryInfo{Capacity: -1, Health: -1, PowerW: -1}
	dirs, _ := filepath.Glob("/sys/class/power_supply/BAT*")
	if len(dirs) == 0 {
		return b
	}
	dir := dirs[0]
	b.Present = true
	if v, ok := readInt64(filepath.Join(dir, "capacity")); ok {
		b.Capacity = int(v)
	}
	b.Status = readFirstLine(filepath.Join(dir, "status"))

	full, okFull := readInt64(filepath.Join(dir, "charge_full"))
	design, okDesign := readInt64(filepath.Join(dir, "charge_full_design"))
	if !okFull || !okDesign {
		full, okFull = readInt64(filepath.Join(dir, "energy_full"))
		design, okDesign = readInt64(filepath.Join(dir, "energy_full_design"))
	}
	if okFull && okDesign && design > 0 {
		b.Health = float64(full) / float64(design) * 100
	}

	if p, ok := readInt64(filepath.Join(dir, "power_now")); ok {
		b.PowerW = float64(p) / 1e6
	} else {
		current, okC := readInt64(filepath.Join(dir, "current_now"))
		voltage, okV := readInt64(filepath.Join(dir, "voltage_now"))
		if okC && okV {
			b.PowerW = float64(current) * float64(voltage) / 1e12
		}
	}
	return b
}

// GetSensorInfo reads temperatures, fan speed and APU power.
func GetSensorInfo() SensorInfo {
	s := SensorInfo{FanRPM: -1, APUPowerW: -1, GPUClockMHz: -1, GPUBusy: -1}
	s.CPUTemp = readTemp(findHwmon("k10temp"), "temp1_input")
	amdgpu := findHwmon("amdgpu")
	s.GPUTemp = readTemp(amdgpu, "temp1_input")
	s.SSDTemp = readTemp(findHwmon("nvme"), "temp1_input")
	deck := findHwmon("steamdeck_hwmon")
	s.BatteryTemp = readTemp(deck, "temp1_input")
	if deck != "" {
		if v, ok := readInt64(filepath.Join(deck, "fan1_input")); ok {
			s.FanRPM = v
		}
	}
	if amdgpu != "" {
		if v, ok := readInt64(filepath.Join(amdgpu, "power1_average")); ok {
			s.APUPowerW = float64(v) / 1e6
		}
		if v, ok := readInt64(filepath.Join(amdgpu, "freq1_input")); ok {
			s.GPUClockMHz = v / 1e6
		}
	}
	if gpu := findGPUDevice(); gpu != "" {
		if v, ok := readInt64(filepath.Join(gpu, "gpu_busy_percent")); ok {
			s.GPUBusy = v
		}
	}
	return s
}

// getUptime returns the system uptime.
func getUptime() time.Duration {
	fields := strings.Fields(readFirstLine("/proc/uptime"))
	if len(fields) == 0 {
		return 0
	}
	seconds, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0
	}
	return time.Duration(seconds) * time.Second
}
