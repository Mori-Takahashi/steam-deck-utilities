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
	"image/color"
	"os"
	"path/filepath"
)

// CurrentVersionNumber Version number to build with, Fyne can't support build flags just yet.
var CurrentVersionNumber = "2.3.0"

// Get home Directory
var HomeDirectory, _ = os.UserHomeDir()

// InstallDirectory Location the program is installed.
var InstallDirectory = filepath.Join(HomeDirectory, ".cryo_utilities")

// LogFilePath Location of the log file
var LogFilePath = filepath.Join(InstallDirectory, "cryoutilities.log")

//////////////////////////
// Recommended Settings //
//////////////////////////

var RecommendedSwapSize = 16
var RecommendedSwapSizeBytes = int64(RecommendedSwapSize * GigabyteMultiplier)

// RecommendedSwappiness is used when only a swap file exists (no zram). A low value keeps data in RAM and avoids
// unnecessary writes to the SSD.
var RecommendedSwappiness = "1"

// RecommendedSwappinessZram is used when zram is active (SteamOS 3.6+). zram lives in RAM, so a value of 1 would
// effectively disable it. Valve's default is kept as the safe recommendation.
var RecommendedSwappinessZram = "60"

// ExperimentalSwappinessZram is the value suggested by the Arch Wiki for zram setups. Untested on the Deck.
var ExperimentalSwappinessZram = "180"

var RecommendedHugePages = "always"
var RecommendedCompactionProactiveness = "0"
var RecommendedHugePageDefrag = "0"
var RecommendedPageLockUnfairness = "1"
var RecommendedShMem = "advise"
var RecommendedPageCluster = "0"
var RecommendedVRAM = 4096

//////////////////////
// Default Settings //
//////////////////////

// These reflect a stock SteamOS 3.6+ install (verified on SteamOS 3.9). Valve has adopted THP "always" (kernel
// config) and shmem "advise", so reverting must restore those instead of the old upstream kernel defaults.

var DefaultSwapFileLocation = "/home/swapfile"
var DefaultSwapSize = 1
var DefaultSwapSizeBytes = int64(DefaultSwapSize * GigabyteMultiplier)
var DefaultSwappiness = "60"
var DefaultHugePages = "always"
var DefaultCompactionProactiveness = "20"
var DefaultHugePageDefrag = "1"
var DefaultPageLockUnfairness = "5"
var DefaultShMem = "advise"
var DefaultPageCluster = "3"

////////////////
// Unit Files //
////////////////

var TmpFilesRoot = "/etc/tmpfiles.d"

var TemplateUnitFile = "# Path Mode UID GID Age Argument\nw PARAM - - - - VALUE"

var UnitMatrix = map[string]string{
	"swappiness":               "/proc/sys/vm/swappiness",
	"page_lock_unfairness":     "/proc/sys/vm/page_lock_unfairness",
	"compaction_proactiveness": "/proc/sys/vm/compaction_proactiveness",
	"hugepages":                "/sys/kernel/mm/transparent_hugepage/enabled",
	"shmem_enabled":            "/sys/kernel/mm/transparent_hugepage/shmem_enabled",
	"defrag":                   "/sys/kernel/mm/transparent_hugepage/khugepaged/defrag",
	"page_cluster":             "/proc/sys/vm/page-cluster",
}

var OldSwappinessUnitFile = "/etc/sysctl.d/zzz-custom-swappiness.conf"
var NHPTestingFile = "/proc/sys/vm/nr_hugepages"

//////////////////////////
// System / Experimental //
//////////////////////////

// ScxServiceName The systemd unit SteamOS ships (disabled) to run a sched_ext scheduler (scx_lavd by default).
var ScxServiceName = "scx.service"

// SchedExtRoot sysfs location describing the state of sched_ext.
var SchedExtRoot = "/sys/kernel/sched_ext"

// NtsyncDevice The device node exposed by the ntsync kernel driver (SteamOS 3.7.20+).
var NtsyncDevice = "/dev/ntsync"

// GEProtonNtsyncMajor / GEProtonNtsyncMinor First GE-Proton release that enables ntsync by default (GE-Proton10-10).
var GEProtonNtsyncMajor = 10
var GEProtonNtsyncMinor = 10

// ValveProtonNtsyncMajor First Valve Proton major version with ntsync support (Proton 11, Wine 11).
var ValveProtonNtsyncMajor = 11

/////////////////
// UI Settings //
/////////////////

// HeaderTextSize Header Text Size
var HeaderTextSize = float32(32)

// SubHeadingTextSize Subheader Text Size
var SubHeadingTextSize = float32(16)

// Green UI Color
var Green = color.RGBA{R: 0, G: 155, B: 0, A: 255}

// Gray UI Color
var Gray = color.RGBA{R: 155, G: 155, B: 155, A: 255}

// Red UI Color
var Red = color.RGBA{R: 255, G: 0, B: 0, A: 255}

// White UI Color
var White = color.RGBA{R: 255, G: 255, B: 255, A: 255}

// Orange UI Color, used to mark experimental settings
var Orange = color.RGBA{R: 255, G: 150, B: 0, A: 255}

// ExperimentalTag Prefix for anything that is not proven to help on current SteamOS.
var ExperimentalTag = "[EXPERIMENTAL] "

//////////////////////////////////
// Swap and swappiness settings //
//////////////////////////////////

// AvailableSwapSizes A list of swap sizes available to choose from, in GB
var AvailableSwapSizes = []string{"2", "4", "6", "8", "12", "16", "20", "24", "32"}

// AvailableSwappinessOptions A list of swappiness options to choose from, valid range 0-200
var AvailableSwappinessOptions = []string{"0", "1 (Recommended without zram)", "10", "25", "50",
	"60 (SteamOS Default, recommended with zram)", "75", "90", "100", "150", "180 (zram, EXPERIMENTAL)", "200"}

// SpaceOverhead The amount of space to keep available above the swapfile size, should prevent boot loops
var SpaceOverhead = 1 * GigabyteMultiplier // 1GB

// GigabyteMultiplier Used to convert gigabytes to bytes
var GigabyteMultiplier = 1024 * 1024 * 1024

////////////////////////
// Game Data settings //
////////////////////////

// LibraryVDFLocation The default location of Steam's library VDF
var LibraryVDFLocation = filepath.Join(HomeDirectory, ".steam/steam/steamapps/libraryfolders.vdf")

// MountDirectory The folder where all external devices are mounts
var MountDirectory = "/run/media"

// SteamDataRoot The default location where Steam keeps compatdata and shadercache
var SteamDataRoot = filepath.Join(HomeDirectory, ".local/share/Steam")

// SteamCompatRoot Generates the full path of the compatdata folder, on SSD
var SteamCompatRoot = filepath.Join(SteamDataRoot, "steamapps/compatdata")

// SteamShaderRoot Generates the full path of the shadercache folder, on SSD
var SteamShaderRoot = filepath.Join(SteamDataRoot, "steamapps/shadercache")

// ExternalDataRoot The location where I'll keep compatdata and shadercache on microSD cards
var ExternalDataRoot = "cryoutilities_steam_data"

// ExternalCompatRoot Generates the full path of the compatdata folder, on microSD
var ExternalCompatRoot = filepath.Join(ExternalDataRoot, "compatdata")

// ExternalShaderRoot Generates the full path of the shadercache folder, on microSD
var ExternalShaderRoot = filepath.Join(ExternalDataRoot, "shadercache")

// SteamStoreAppDetailsUrl Store endpoint used to resolve names of games that are no longer installed.
// The old ISteamApps/GetAppList endpoint was retired by Valve and now returns 404.
var SteamStoreAppDetailsUrl = "https://store.steampowered.com/api/appdetails?filters=basic&appids="

// SteamStoreLookupLimit Maximum number of online name lookups per run, to stay polite to the store API.
var SteamStoreLookupLimit = 60

// SteamGameMaxInteger Anything over this number is presumed to be a Proton version
// Prevents accidental removal of Proton files
var SteamGameMaxInteger = 1000000000
