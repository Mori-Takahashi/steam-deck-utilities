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
	"image/color"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type GameStatus struct {
	GameName    string
	IsInstalled bool
}

// Show an error message over the main window.
func presentErrorInUI(err error, win fyne.Window) {
	CryoUtils.ErrorLog.Println(err)
	dialog.ShowError(err, win)
}

// Create a CheckGroup of game data to allow for selection.
func createGameDataList() (*widget.CheckGroup, error) {
	cleanupList := widget.NewCheckGroup([]string{}, func(strings []string) {})
	cleanupList.Enable()
	cleanupList.Refresh()

	localGames, err := getLocalGameList()
	if err != nil {
		return nil, err
	}

	var sortedMap []int

	for i := range localGames {
		// Add each key to the sortedMap slice, so we can sort it afterwards.
		sortedMap = append(sortedMap, i)
	}
	// Sort the slice
	sort.Ints(sortedMap)

	// For each entry in the completed list, add an entry to the check group to return
	for key := range sortedMap {
		// Skips non-game prefixes
		if sortedMap[key] == 0 || sortedMap[key] >= SteamGameMaxInteger {
			continue
		}

		var optionStr string
		var gameStr string

		// If the game name is known, use that, otherwise ???.
		if localGames[sortedMap[key]].GameName != "" {
			gameStr = localGames[sortedMap[key]].GameName
		} else {
			gameStr = "???"
		}

		if localGames[sortedMap[key]].IsInstalled {
			optionStr = fmt.Sprintf("%d - %s - Installed", sortedMap[key], gameStr)
		} else {
			optionStr = fmt.Sprintf("%d - %s - Not Installed", sortedMap[key], gameStr)
		}
		cleanupList.Append(optionStr)
	}

	return cleanupList, nil
}

func getLocalGameList() (map[int]GameStatus, error) {
	// Get a list of games that Steam classifies as installed
	libraries, err := findDataFolders()
	if err != nil {
		return nil, err
	}
	// Get a list of all the folders in each location
	var storage []string
	for i := range libraries {
		// Get the paths to crawl
		var compat, shader string
		if libraries[i].Path == SteamDataRoot {
			compat = SteamCompatRoot
			shader = SteamShaderRoot
		} else {
			compat = filepath.Join(libraries[i].Path, ExternalCompatRoot)
			shader = filepath.Join(libraries[i].Path, ExternalShaderRoot)
		}

		// Crawl the compat and shader paths and append the folders.
		// Missing folders are fine, e.g. for users that haven't synced data yet.
		if dir, err := getDirectoryList(compat, true); err == nil {
			storage = append(storage, dir...)
		}
		if dir, err := getDirectoryList(shader, true); err == nil {
			storage = append(storage, dir...)
		}
	}

	// Collect all IDs and resolve their names (local manifests first, then the store).
	var ids []int
	for i := range storage {
		if intGame, err := strconv.Atoi(storage[i]); err == nil {
			ids = append(ids, intGame)
		}
	}
	lookupGameNames(ids)

	// Store all games present on the filesystem, in all compat and shader directories
	localGames := make(map[int]GameStatus)
	for _, id := range ids {
		localGames[id] = GameStatus{
			GameName:    CryoUtils.GameNames[id],
			IsInstalled: false,
		}
	}

	// Loop through each library location's installed games
	for i := range libraries {
		for j := range libraries[i].InstalledGames {
			// If the game has an entry in the list of localGames, then update the isInstalled flag to true for that game.
			val, keyExists := localGames[libraries[i].InstalledGames[j]]
			if keyExists {
				val.IsInstalled = true
				localGames[libraries[i].InstalledGames[j]] = val
			}
		}
	}
	return localGames, nil
}

// gameLabel returns "ID - Name" for a game folder name.
func gameLabel(folder string) string {
	gameInt, _ := strconv.Atoi(folder)
	name := CryoUtils.GameNames[gameInt]
	if name == "" {
		name = "???"
	}
	return folder + " - " + name
}

// Get data to move values as canvas elements.
func getDataToMoveUI(data DataToMove) (*widget.List, *widget.List, error) {
	var ids []int
	for _, folder := range append(append([]string{}, data.left...), data.right...) {
		if id, err := strconv.Atoi(folder); err == nil {
			ids = append(ids, id)
		}
	}
	lookupGameNames(ids)

	leftList := widget.NewList(
		func() int {
			return len(data.right)
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("Left Side")
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			o.(*widget.Label).SetText(gameLabel(data.right[i]))
		})

	rightList := widget.NewList(
		func() int {
			return len(data.left)
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("Right Side")
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			o.(*widget.Label).SetText(gameLabel(data.left[i]))
		})

	return leftList, rightList, nil
}

func (app *Config) refreshSwapContent() {
	app.InfoLog.Println("Refreshing Swap data...")
	swap, err := getSwapFileSize()
	if err != nil {
		CryoUtils.ErrorLog.Println(err)
		app.SwapText.Text = "Swap File: Unknown"
		app.SwapText.Color = Gray
	} else {
		app.SwapText.Text = fmt.Sprintf("Swap File: %dGB", swap/int64(GigabyteMultiplier))
		if swap >= RecommendedSwapSizeBytes {
			app.SwapText.Color = Green
		} else {
			app.SwapText.Color = Red
		}
	}
	app.SwapText.Refresh()

	if app.ZramText != nil {
		zram := getZramDevices()
		if len(zram) > 0 {
			var total int64
			for _, z := range zram {
				total += z.SizeKB * 1024
			}
			app.ZramText.Text = fmt.Sprintf("zram: %.1fGB (%s)", float64(total)/float64(GigabyteMultiplier), getZramAlgorithm())
			app.ZramText.Color = Green
		} else {
			app.ZramText.Text = "zram: not active"
			app.ZramText.Color = Gray
		}
		app.ZramText.Refresh()
	}
}

func (app *Config) refreshSwappinessContent() {
	app.InfoLog.Println("Refreshing Swappiness data...")
	swappiness, err := getSwappinessValue()
	if err != nil {
		CryoUtils.ErrorLog.Println(err)
		app.SwappinessText.Text = "Swappiness: Unknown"
		app.SwappinessText.Color = Gray
	} else {
		value := strconv.Itoa(swappiness)
		app.SwappinessText.Text = fmt.Sprintf("Swappiness: %d", swappiness)
		switch {
		case value == getRecommendedSwappiness():
			app.SwappinessText.Color = Green
		case isZramActive() && value == ExperimentalSwappinessZram:
			app.SwappinessText.Color = Orange
		default:
			app.SwappinessText.Color = Red
		}
	}

	app.SwappinessText.Refresh()
}

// refreshTweakContent updates the status text and button of a single kernel tweak.
func (app *Config) refreshTweakContent(t *KernelTweak) {
	w, ok := app.TweakUI[t.Key]
	if !ok {
		return
	}
	current, err := t.CurrentValue()
	switch {
	case err != nil:
		w.Status.Text, w.Status.Color = "Current: unknown", Gray
	case t.IsStock() && current == t.Default:
		w.Status.Text, w.Status.Color = fmt.Sprintf("Current: %s (SteamOS default, nothing to do)", current), Green
	case t.IsStock():
		w.Status.Text, w.Status.Color = fmt.Sprintf("Current: %s (SteamOS default is %s)", current, t.Default), Red
	case current == t.Recommended && t.Experimental:
		w.Status.Text, w.Status.Color = fmt.Sprintf("Current: %s (experimental value active)", current), Orange
	case current == t.Recommended:
		w.Status.Text, w.Status.Color = fmt.Sprintf("Current: %s (recommended)", current), Green
	case current == t.Default:
		w.Status.Text, w.Status.Color = fmt.Sprintf("Current: %s (SteamOS default)", current), Gray
	default:
		w.Status.Text, w.Status.Color = fmt.Sprintf("Current: %s (custom)", current), Gray
	}
	w.Status.Refresh()

	switch {
	case t.IsStock() && current == t.Default:
		w.Button.SetText("Restore SteamOS default")
		w.Button.Disable()
	case t.IsStock():
		w.Button.SetText("Restore SteamOS default")
		w.Button.Enable()
	case current == t.Recommended:
		w.Button.SetText(fmt.Sprintf("Revert to %s", t.Default))
		w.Button.Enable()
	default:
		w.Button.SetText(fmt.Sprintf("Set to %s", t.Recommended))
		w.Button.Enable()
	}
}

func (app *Config) refreshAllTweaks() {
	for _, t := range KernelTweaks {
		app.refreshTweakContent(t)
	}
}

func (app *Config) refreshSchedulerContent() {
	if app.SchedulerText == nil || app.SchedulerButton == nil {
		return
	}
	if !isSchedExtSupported() {
		app.SchedulerText.Text, app.SchedulerText.Color = "Not supported on this system", Gray
		app.SchedulerButton.SetText("Unavailable")
		app.SchedulerButton.Disable()
		app.SchedulerText.Refresh()
		return
	}
	state, ops := getSchedExtState()
	enabled := isScxEnabled()
	switch {
	case state == "enabled" && ops != "":
		app.SchedulerText.Text, app.SchedulerText.Color = fmt.Sprintf("Active: %s (starts at boot: %v)", ops, enabled), Orange
	case enabled:
		app.SchedulerText.Text, app.SchedulerText.Color = "Enabled, but not running (check 'journalctl -u scx')", Red
	default:
		app.SchedulerText.Text, app.SchedulerText.Color = "Off (SteamOS default scheduler)", Gray
	}
	app.SchedulerText.Refresh()
	app.SchedulerButton.Enable()
	if enabled || isScxActive() {
		app.SchedulerButton.SetText("Disable")
	} else {
		app.SchedulerButton.SetText("Enable")
	}
}

// levelColor maps a status level to a text color.
func levelColor(level StatusLevel) color.Color {
	switch level {
	case LevelGood:
		return Green
	case LevelWarn:
		return Orange
	case LevelBad:
		return Red
	}
	return theme.ForegroundColor()
}

// statusLayoutKey identifies the structure (sections and labels) of the status overview.
func statusLayoutKey(sections []StatusSection) string {
	var b strings.Builder
	for _, section := range sections {
		b.WriteString(section.Title + "|")
		for _, row := range section.Rows {
			b.WriteString(row.Label + ";")
		}
	}
	return b.String()
}

// refreshStatusContent updates the status tab. Values are updated in place; the cards are only rebuilt when the
// structure changes (e.g. a microSD card is inserted), so the scroll position stays put during auto-refresh.
func (app *Config) refreshStatusContent() {
	if app.StatusContainer == nil {
		return
	}
	app.StatusMutex.Lock()
	defer app.StatusMutex.Unlock()

	info := GetSystemInfo()
	sections := BuildStatusSections(info, app.SteamDataSizes)
	key := statusLayoutKey(sections)

	if key != app.StatusLayoutKey || app.StatusValues == nil {
		app.StatusValues = map[string]*canvas.Text{}
		app.StatusContainer.Objects = nil
		for _, section := range sections {
			form := container.New(layout.NewFormLayout())
			for _, row := range section.Rows {
				value := canvas.NewText(row.Value, levelColor(row.Level))
				app.StatusValues[section.Title+"/"+row.Label] = value
				form.Add(widget.NewLabelWithStyle(row.Label, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
				form.Add(container.NewHBox(value))
			}
			app.StatusContainer.Add(widget.NewCard(section.Title, "", form))
		}
		app.StatusLayoutKey = key
		app.StatusContainer.Refresh()
		return
	}

	for _, section := range sections {
		for _, row := range section.Rows {
			value := app.StatusValues[section.Title+"/"+row.Label]
			if value == nil {
				continue
			}
			c := levelColor(row.Level)
			if value.Text != row.Value || value.Color != c {
				value.Text = row.Value
				value.Color = c
				value.Refresh()
			}
		}
	}
}

func (app *Config) refreshVRAMContent() {
	app.InfoLog.Println("Refreshing VRAM data...")
	vram, err := getVRAMValue()
	if err != nil || vram == 0 {
		CryoUtils.ErrorLog.Println(err)
		app.VRAMText.Text = "Current VRAM: Unknown"
		app.VRAMText.Color = Gray
	} else {
		app.VRAMText.Text = fmt.Sprintf("Current VRAM: %s", getHumanVRAMSize(vram))
		if vram == RecommendedVRAM {
			app.VRAMText.Color = Green
		} else {
			app.VRAMText.Color = Red
		}
	}

	app.VRAMText.Refresh()
}

func (app *Config) refreshAllContent() {
	app.refreshSwapContent()
	app.refreshSwappinessContent()
	app.refreshAllTweaks()
	app.refreshSchedulerContent()
	app.refreshVRAMContent()
	app.refreshStatusContent()
	app.refreshBetaBanner()
}
