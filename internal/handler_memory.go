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

import "fmt"

// KernelTweak describes a single kernel parameter that CryoUtilities can set and persist via tmpfiles.d.
type KernelTweak struct {
	// Key into UnitMatrix, also used as the tmpfiles.d file name.
	Key string
	// Name shown in the UI.
	Name string
	// Description shown in the UI.
	Description string
	// Recommended value set by "apply".
	Recommended string
	// Default value of a stock SteamOS install, set by "revert".
	Default string
	// Experimental tweaks have no proven benefit on current SteamOS and are never applied by "Recommended".
	Experimental bool
}

// KernelTweaks All kernel tweaks, in the order they are shown in the UI.
var KernelTweaks = []*KernelTweak{
	{
		Key:         "hugepages",
		Name:        "Transparent Huge Pages",
		Description: "THP 'always'. Already the SteamOS default (kernel config).",
		Recommended: RecommendedHugePages,
		Default:     DefaultHugePages,
	},
	{
		Key:         "shmem_enabled",
		Name:        "Shared Memory in THP",
		Description: "shmem 'advise'. Already the SteamOS default.",
		Recommended: RecommendedShMem,
		Default:     DefaultShMem,
	},
	{
		Key:          "compaction_proactiveness",
		Name:         "Compaction Proactiveness",
		Description:  "0 = no background memory compaction. Benefit unproven on SteamOS 3.6+.",
		Recommended:  RecommendedCompactionProactiveness,
		Default:      DefaultCompactionProactiveness,
		Experimental: true,
	},
	{
		Key:          "defrag",
		Name:         "Huge Page Defragmentation",
		Description:  "0 = khugepaged does not defragment. Benefit unproven on SteamOS 3.6+.",
		Recommended:  RecommendedHugePageDefrag,
		Default:      DefaultHugePageDefrag,
		Experimental: true,
	},
	{
		Key:          "page_lock_unfairness",
		Name:         "Page Lock Unfairness",
		Description:  "1 instead of 5. Benefit unproven on SteamOS 3.6+.",
		Recommended:  RecommendedPageLockUnfairness,
		Default:      DefaultPageLockUnfairness,
		Experimental: true,
	},
	{
		Key:          "page_cluster",
		Name:         "zram Page Cluster",
		Description:  "0 = read single pages from zram (Arch Wiki zram tuning). Only useful with zram.",
		Recommended:  RecommendedPageCluster,
		Default:      DefaultPageCluster,
		Experimental: true,
	},
}

// getKernelTweak returns the tweak with the given key.
func getKernelTweak(key string) (*KernelTweak, error) {
	for _, t := range KernelTweaks {
		if t.Key == key {
			return t, nil
		}
	}
	return nil, fmt.Errorf("unknown tweak %q", key)
}

// CurrentValue returns the value currently active in the kernel.
func (t *KernelTweak) CurrentValue() (string, error) {
	return getUnitStatus(t.Key)
}

// IsApplied reports whether the recommended value is active.
func (t *KernelTweak) IsApplied() bool {
	status, err := t.CurrentValue()
	if err != nil {
		CryoUtils.ErrorLog.Println("Unable to get current value of", t.Key)
		return false
	}
	return status == t.Recommended
}

// IsStock reports whether the recommended value equals the SteamOS default, i.e. there is nothing to change.
func (t *KernelTweak) IsStock() bool {
	return t.Recommended == t.Default
}

// Apply sets the recommended value and persists it across reboots.
func (t *KernelTweak) Apply() error {
	CryoUtils.InfoLog.Println("Applying", t.Key, "=", t.Recommended)
	if t.Key == "hugepages" {
		// Remove a file accidentally included in a beta for testing
		_ = removeFile(NHPTestingFile)
	}
	if err := setUnitValue(t.Key, t.Recommended); err != nil {
		return err
	}
	if t.IsStock() {
		// Nothing to persist, SteamOS does this on its own.
		return removeUnitFile(t.Key)
	}
	return writeUnitFile(t.Key, t.Recommended)
}

// Revert restores the SteamOS default and removes the persisted setting.
func (t *KernelTweak) Revert() error {
	CryoUtils.InfoLog.Println("Reverting", t.Key, "to", t.Default)
	if err := setUnitValue(t.Key, t.Default); err != nil {
		return err
	}
	return removeUnitFile(t.Key)
}

// Toggle applies the tweak if it isn't active, otherwise reverts it.
func (t *KernelTweak) Toggle() error {
	if t.IsApplied() && !t.IsStock() {
		return t.Revert()
	}
	return t.Apply()
}

// Thin wrappers kept for the CLI.

func SetHugePages() error                  { return mustTweak("hugepages").Apply() }
func RevertHugePages() error               { return mustTweak("hugepages").Revert() }
func SetShMem() error                      { return mustTweak("shmem_enabled").Apply() }
func RevertShMem() error                   { return mustTweak("shmem_enabled").Revert() }
func SetCompactionProactiveness() error    { return mustTweak("compaction_proactiveness").Apply() }
func RevertCompactionProactiveness() error { return mustTweak("compaction_proactiveness").Revert() }
func SetDefrag() error                     { return mustTweak("defrag").Apply() }
func RevertDefrag() error                  { return mustTweak("defrag").Revert() }
func SetPageLockUnfairness() error         { return mustTweak("page_lock_unfairness").Apply() }
func RevertPageLockUnfairness() error      { return mustTweak("page_lock_unfairness").Revert() }
func SetPageCluster() error                { return mustTweak("page_cluster").Apply() }
func RevertPageCluster() error             { return mustTweak("page_cluster").Revert() }

func mustTweak(key string) *KernelTweak {
	t, err := getKernelTweak(key)
	if err != nil {
		panic(err)
	}
	return t
}
