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
	"net/url"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// experimentalLabel returns an orange "EXPERIMENTAL" marker.
func experimentalLabel() *canvas.Text {
	t := canvas.NewText(strings.TrimSpace(ExperimentalTag), Orange)
	t.TextStyle.Bold = true
	return t
}

// categoryLabel returns a colored marker for a software category.
func categoryLabel(c SoftwareCategory) *canvas.Text {
	var t *canvas.Text
	switch c {
	case CategoryRecommended:
		t = canvas.NewText("RECOMMENDED", Green)
	case CategoryExperimental:
		return experimentalLabel()
	default:
		t = canvas.NewText("OPTIONAL", Gray)
	}
	t.TextStyle.Bold = true
	return t
}

// runWithProgress shows a modal while fn runs, then shows either the error or the success message.
func runWithProgress(title string, details fyne.CanvasObject, fn func() error, success string) {
	content := container.NewVBox(canvas.NewText(title, White))
	if details != nil {
		content.Add(details)
	}
	content.Add(widget.NewProgressBarInfinite())
	modal := widget.NewModalPopUp(content, CryoUtils.MainWindow.Canvas())
	modal.Show()
	renewSudoAuth()
	err := fn()
	modal.Hide()
	CryoUtils.refreshAllContent()
	if err != nil {
		presentErrorInUI(err, CryoUtils.MainWindow)
		return
	}
	dialog.ShowInformation("Success!", success, CryoUtils.MainWindow)
}

// Home tab for "recommended" and "default" buttons
func (app *Config) homeTab() *fyne.Container {
	welcomeText := canvas.NewText("Welcome to CryoUtilities!", White)
	welcomeText.TextSize = HeaderTextSize
	welcomeText.TextStyle.Bold = true

	subheadingText := canvas.NewText("Quick settings. Use the tabs at the top of the window to use "+
		"settings individually.", White)
	subheadingText.TextSize = SubHeadingTextSize

	chosenSize, err := getRecommendedSwapSizeForDevice()
	if err != nil {
		presentErrorInUI(err, app.MainWindow)
	}

	swappinessNote := ""
	if isZramActive() {
		swappinessNote = " (zram active)"
	}
	actionText := widget.NewLabel(fmt.Sprintf(
		"Swap file: %dGB, Swappiness: %s%s\n"+
			"Transparent Huge Pages + Shared Memory in THP (SteamOS defaults)\n"+
			"Experimental tweaks are NOT applied, see the Tweaks tab.",
		chosenSize, getRecommendedSwappiness(), swappinessNote))

	recommendedButton := widget.NewButton("Recommended", func() {
		runWithProgress("Applying recommended settings...", widget.NewLabel(actionText.Text), UseRecommendedSettings,
			"Recommended settings applied!")
	})
	stockButton := widget.NewButton("Stock", func() {
		runWithProgress("Reverting to stock settings...", nil, UseStockSettings,
			"Stock SteamOS settings applied!")
	})

	recommendedSettings := widget.NewCard("Recommended Settings", "Only settings with a proven benefit.",
		container.NewVBox(actionText, recommendedButton))
	stockSettings := widget.NewCard("Stock Settings", "Reset everything to SteamOS defaults, excludes "+
		"'Storage' locations.", stockButton)

	app.BetaBanner = container.NewVBox()
	app.refreshBetaBanner()

	homeVBox := container.NewVBox(
		welcomeText,
		subheadingText,
		app.BetaBanner,
		recommendedSettings,
		stockSettings,
	)
	app.HomeContainer = homeVBox

	return container.NewBorder(nil, nil, nil, nil, container.NewVScroll(homeVBox))
}

// Read-only overview of the system. Live values refresh automatically while the tab is visible.
func (app *Config) statusTab() *fyne.Container {
	app.StatusContainer = container.NewVBox()
	refreshButton := widget.NewButtonWithIcon("Refresh", theme.ViewRefreshIcon(), func() {
		app.updateSteamDataSizes()
		app.refreshStatusContent()
	})
	copyButton := widget.NewButtonWithIcon("Copy report", theme.ContentCopyIcon(), func() {
		app.MainWindow.Clipboard().SetContent(app.diagnosticReport())
		dialog.ShowInformation("Report copied", "The diagnostic report is in the clipboard.\n"+
			"It contains no serial numbers or account data.", app.MainWindow)
	})
	saveButton := widget.NewButtonWithIcon("Save report", theme.DocumentSaveIcon(), func() {
		path, err := SaveDiagnosticReport(app.diagnosticReport())
		if err != nil {
			presentErrorInUI(err, app.MainWindow)
			return
		}
		dialog.ShowInformation("Report saved", "Saved to:\n"+path, app.MainWindow)
	})
	app.refreshStatusContent()
	app.updateSteamDataSizes()
	buttons := container.NewGridWithColumns(3, refreshButton, copyButton, saveButton)
	return container.NewBorder(nil, buttons, nil, nil, container.NewVScroll(app.StatusContainer))
}

// diagnosticReport builds the report with the storage sizes the status tab already calculated.
func (app *Config) diagnosticReport() string {
	app.StatusMutex.Lock()
	sizes := app.SteamDataSizes
	app.StatusMutex.Unlock()
	// nil while still calculating: the report then says "calculating..." instead of blocking the UI.
	return DiagnosticReport(sizes)
}

// updateSteamDataSizes calculates shader cache / prefix sizes in the background.
func (app *Config) updateSteamDataSizes() {
	go func() {
		sizes := GetSteamDataSizes()
		app.StatusMutex.Lock()
		app.SteamDataSizes = &sizes
		app.StatusMutex.Unlock()
		app.refreshStatusContent()
	}()
}

// startStatusAutoRefresh refreshes the status tab every few seconds while it is visible.
func (app *Config) startStatusAutoRefresh() {
	go func() {
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			if app.StatusVisible {
				app.refreshStatusContent()
			}
		}
	}()
}

// betaBanner shows an orange notice on the home tab if a beta channel is active.
func (app *Config) refreshBetaBanner() {
	if app.BetaBanner == nil {
		return
	}
	app.BetaBanner.Objects = nil
	for _, w := range getBetaWarnings(getSteamClientChannel(), getSteamOSChannel(), isDeckyInstalled()) {
		t := canvas.NewText(w, Orange)
		t.TextStyle.Bold = true
		app.BetaBanner.Add(t)
	}
	app.BetaBanner.Refresh()
}

// Swap tab for all swap-related tasks.
func (app *Config) swapTab() *fyne.Container {
	app.SwapText = canvas.NewText("Swap File Size: Unknown", Gray)
	app.SwappinessText = canvas.NewText("Swappiness: Unknown", Gray)
	app.ZramText = canvas.NewText("zram: Unknown", Gray)
	// Main content including buttons to resize swap and change swappiness
	swapResizeButton := widget.NewButton("Resize", func() {
		swapSizeWindow()
		app.refreshSwapContent()
	})
	swappinessChangeButton := widget.NewButton("Change", func() {
		swappinessWindow()
		app.refreshSwappinessContent()
	})

	swapCard := widget.NewCard("Swap File", "Overflow when RAM and zram are full.", swapResizeButton)
	swappinessCard := widget.NewCard("Swappiness", "With zram: keep 60. Without zram: 1.", swappinessChangeButton)

	// Swap info gathering
	app.refreshSwapContent()
	app.refreshSwappinessContent()

	app.SwapBar = container.NewGridWithColumns(3,
		container.NewCenter(app.ZramText),
		container.NewCenter(app.SwapText),
		container.NewCenter(app.SwappinessText))

	topBar := container.NewVBox(
		container.NewGridWithRows(1),
		container.NewGridWithRows(1, container.NewCenter(canvas.NewText("Current Swap Status:", White))),
		app.SwapBar,
	)

	swapVBox := container.NewVBox(
		swapCard,
		swappinessCard,
	)

	return container.NewBorder(topBar, nil, nil, nil, container.NewVScroll(swapVBox))
}

// Game Data tab to move and delete prefixes and shadercache.
func (app *Config) storageTab() *fyne.Container {
	// These can take a minute to come up, so create a loading bar to show things are happening.
	syncDataButton := widget.NewButton("Sync", func() {
		progressText := canvas.NewText("Calculating device status...", White)
		progressBar := widget.NewProgressBarInfinite()
		progressGroup := container.NewVBox(progressText, progressBar)
		modal := widget.NewModalPopUp(progressGroup, CryoUtils.MainWindow.Canvas())
		modal.Show()
		syncGameDataWindow()
		modal.Hide()
	})
	cleanupDataButton := widget.NewButton("Clean", func() {
		progressText := canvas.NewText("Calculating device status (looking up game names)...", White)
		progressBar := widget.NewProgressBarInfinite()
		progressGroup := container.NewVBox(progressText, progressBar)
		modal := widget.NewModalPopUp(progressGroup, CryoUtils.MainWindow.Canvas())
		modal.Show()
		cleanupDataWindow()
		modal.Hide()
	})

	syncData := widget.NewCard("Sync Game Data", "Sync prefix and shaders to the device where the game "+
		"is installed", syncDataButton)
	cleanStaleData := widget.NewCard("Delete Game Data", "Delete prefixes and shaders for selected games.",
		cleanupDataButton)

	gameDataVBox := container.NewVBox(
		syncData,
		cleanStaleData,
	)
	app.GameDataContainer = gameDataVBox

	return gameDataVBox
}

// Tab for kernel tweaks and the experimental CPU scheduler.
func (app *Config) tweaksTab() *fyne.Container {
	app.TweakUI = map[string]*TweakWidgets{}
	cards := container.NewVBox()

	intro := widget.NewLabel("Tweaks marked EXPERIMENTAL have no proven benefit on current SteamOS.\n" +
		"Try them one at a time and compare. 'Stock' on the Home tab reverts everything.")
	cards.Add(intro)

	for _, tweak := range KernelTweaks {
		t := tweak
		w := &TweakWidgets{
			Status: canvas.NewText("", Gray),
		}
		w.Button = widget.NewButton("", func() {
			renewSudoAuth()
			if err := t.Toggle(); err != nil {
				presentErrorInUI(err, CryoUtils.MainWindow)
			}
			app.refreshTweakContent(t)
		})
		app.TweakUI[t.Key] = w

		row := container.NewHBox()
		if t.Experimental {
			row.Add(experimentalLabel())
		}
		row.Add(w.Status)
		content := container.NewVBox(
			widget.NewLabel(t.Description),
			container.NewBorder(nil, nil, nil, w.Button, row),
		)
		cards.Add(widget.NewCard(t.Name, "", content))
		app.refreshTweakContent(t)
	}

	// Experimental CPU scheduler
	app.SchedulerText = canvas.NewText("", Gray)
	app.SchedulerButton = widget.NewButton("", func() {
		if !isScxEnabled() && !isScxActive() {
			dialog.ShowConfirm("Experimental CPU scheduler",
				"This enables scx_lavd, the latency-focused scheduler developed for the Steam Deck.\n"+
					"SteamOS ships it, but disabled. It may improve frame pacing, or make things worse.\n\n"+
					"You can disable it here or with 'Stock' at any time. Continue?",
				func(ok bool) {
					if !ok {
						return
					}
					renewSudoAuth()
					if err := EnableScxScheduler(); err != nil {
						presentErrorInUI(err, CryoUtils.MainWindow)
					}
					app.refreshSchedulerContent()
				}, CryoUtils.MainWindow)
			return
		}
		renewSudoAuth()
		if err := DisableScxScheduler(); err != nil {
			presentErrorInUI(err, CryoUtils.MainWindow)
		}
		app.refreshSchedulerContent()
	})
	schedulerContent := container.NewVBox(
		widget.NewLabel("sched_ext scheduler configured by SteamOS in /etc/default/scx (scx_lavd)."),
		container.NewBorder(nil, nil, nil, app.SchedulerButton,
			container.NewHBox(experimentalLabel(), app.SchedulerText)),
	)
	cards.Add(widget.NewCard("CPU Scheduler (LAVD)", "", schedulerContent))
	app.refreshSchedulerContent()

	return container.NewBorder(nil, nil, nil, nil, container.NewVScroll(cards))
}

func (app *Config) vramTab() *fyne.Container {
	app.VRAMText = canvas.NewText("Current VRAM size: Unknown", Gray)

	// Get VRAM value
	app.refreshVRAMContent()

	textHowTo := widget.NewLabel("1. Turn off the Steam Deck\n\n" +
		"2. Press and hold the volume up button, press the power button, then release both\n\n" +
		"3. Navigate to Setup Utility -> Advanced -> UMA Frame Buffer Size")

	textRecommended := widget.NewLabelWithStyle("4G is the recommended setting for most situations", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	textWarning := widget.NewLabel("Please be aware that some games (RDR2) may experience degraded performance.")

	textVBox := container.NewVBox(
		textHowTo,
		textRecommended,
		textWarning,
	)

	vramCard := widget.NewCard("Minimum VRAM", "How to change the minimum VRAM:", textVBox)

	vramBAR := container.NewGridWithColumns(1,
		container.NewCenter(app.VRAMText))
	topBar := container.NewVBox(
		container.NewGridWithRows(1),
		container.NewGridWithRows(1, container.NewCenter(canvas.NewText("Current Tweak Status:", White))),
		vramBAR,
	)

	vramVBOX := container.NewVBox(
		vramCard,
	)
	scroll := container.NewScroll(vramVBOX)
	full := container.NewBorder(topBar, nil, nil, nil, scroll)

	return full
}

// Software tab: commonly recommended apps and plugins, with install status.
func (app *Config) softwareTab() *fyne.Container {
	list := container.NewVBox(widget.NewLabel(
		"Flatpaks are installed for your user from Flathub, no password needed.\n" +
			"Everything else opens its official website."))

	var updaters []func()
	for _, software := range RecommendedSoftware {
		s := software
		status := canvas.NewText("", Gray)
		var button *widget.Button
		installed := false

		updateStatus := func() {
			var text string
			var level StatusLevel
			if s.StatusFunc != nil {
				installed, text, level = s.StatusFunc()
			} else {
				installed = s.IsInstalled()
				text, level = "Not installed", LevelNormal
				if installed {
					text, level = "Installed", LevelGood
				}
			}
			status.Text = text
			status.Color = levelColor(level)
			if level == LevelNormal {
				status.Color = Gray
			}
			status.Refresh()

			button.Enable()
			switch {
			case installed && s.ManageFunc != nil:
				button.SetText("Open manager")
			case installed:
				button.SetText("Installed")
				button.Disable()
			case s.StatusFunc != nil && level == LevelBad && s.CanInstall():
				button.SetText("Repair")
			case s.CanInstall():
				button.SetText("Install")
			case s.URL != "":
				button.SetText("Open website")
			default:
				button.SetText("Via Decky store")
				button.Disable()
			}
		}

		install := func() {
			if s.InstallFunc != nil {
				// Custom installers open their own windows, so don't block CryoUtilities.
				if err := s.Install(); err != nil {
					presentErrorInUI(err, CryoUtils.MainWindow)
				}
				return
			}
			runWithProgress("Installing "+s.Name+"...", nil, s.Install, s.Name+" was installed!")
			updateStatus()
		}

		button = widget.NewButton("", func() {
			switch {
			case installed && s.ManageFunc != nil:
				if err := s.ManageFunc(); err != nil {
					presentErrorInUI(err, CryoUtils.MainWindow)
				}
			case s.CanInstall() && s.Warning != "":
				dialog.ShowConfirm(strings.TrimSpace(ExperimentalTag)+": "+s.Name, s.Warning, func(ok bool) {
					if ok {
						install()
					}
				}, CryoUtils.MainWindow)
			case s.CanInstall():
				install()
			case s.URL != "":
				u, err := url.Parse(s.URL)
				if err == nil {
					err = CryoUtils.App.OpenURL(u)
				}
				if err != nil {
					presentErrorInUI(err, CryoUtils.MainWindow)
				}
			}
		})
		updateStatus()
		updaters = append(updaters, updateStatus)

		content := container.NewVBox(
			widget.NewLabel(s.Description),
			container.NewBorder(nil, nil, nil, button, container.NewHBox(categoryLabel(s.Category), status)),
		)
		list.Add(widget.NewCard(s.Name, "", content))
	}

	refresh := widget.NewButtonWithIcon("Refresh status", theme.ViewRefreshIcon(), func() {
		for _, update := range updaters {
			update()
		}
	})

	return container.NewBorder(nil, refresh, nil, nil, container.NewVScroll(list))
}
