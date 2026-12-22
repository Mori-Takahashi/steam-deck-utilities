# CryoUtilities

Scripts and utilities to improve performance and manage storage on the Steam Deck. (May work with other Linux distros.)

[![Watch me on YouTube:](https://img.shields.io/youtube/channel/subscribers/UCJ2wc4hCWI8bEki48Zv45fQ?color=%23FF0000&label=Subscribe%20on%20YouTube&style=flat-square)](https://www.youtube.com/@cryobyte33) 
[![Support me on Patreon](https://img.shields.io/endpoint.svg?url=https%3A%2F%2Fshieldsio-patreon.vercel.app%2Fapi%3Fusername%3Dcryobyte33%26type%3Dpatrons&style=flat)](https://patreon.com/cryobyte33)

> **About this fork:** this is a community continuation of
> [CryoByte33/steam-deck-utilities](https://github.com/CryoByte33/steam-deck-utilities), which has had no updates since
> February 2024. CryoUtilities was created by CryoByte33 and contributors; the links above go to the original author.
> Please report problems with this version here and not to the original project. Licensed under the
> [GPL-3.0](LICENSE), like the original.

## Update

### 2.3.0: SteamOS 3.6+ (zram) support, experimental labels, status and software tabs

SteamOS now ships **zram** (compressed swap in RAM) and has adopted several former CryoUtilities tweaks as defaults.
This release adapts the tool to that:

* **zram is detected and kept active.** Older versions disabled *all* swap (`swapoff -a`) while resizing the swap
  file, which turned zram off until the next reboot, and failed to find the swap file when zram was listed first.
* **Swappiness is zram-aware.** With zram the recommendation is Valve's default (60); a value of 1 would leave zram
  mostly unused. Without zram the old recommendation (1) still applies.
* **"Stock" restores the real SteamOS defaults** (THP `always`, shmem `advise`) instead of old upstream kernel values.
* **"Recommended" only applies settings with a proven benefit.** Tweaks without measurements on current SteamOS are
  now labeled **EXPERIMENTAL** and must be enabled individually in the *Tweaks* tab.
* **New *Status* tab** (also available as `cryo_utilities status`), refreshing live every 3 seconds:
    * **Updates:** Steam client and SteamOS update channel. An active **beta** is highlighted, and the Home tab shows
      a notice, because issues may come from the beta rather than from a tweak. Decky Loader users on the Steam beta
      get a hint to switch Decky to its "Prerelease" channel.
    * **Memory:** RAM, dedicated VRAM, GPU shared memory, zram, swap file and swap usage, swappiness.
    * **Storage:** free and used space on the internal SSD and microSD/USB drives, size of shader cache and Proton
      prefixes.
    * **Hardware:** battery level, charge/discharge power and health, CPU/GPU/SSD/battery temperatures, fan speed,
      APU power, GPU clock and load.
    * **Gaming:** ntsync, installed Proton versions (with a hint if GE-Proton is too old for ntsync), CPU scheduler.
* **Diagnostic report:** *Copy report* / *Save report* in the *Status* tab (or `cryo_utilities report`) creates a
  plain-text report with the full status and the value of every kernel tweak, ready to paste into a bug report. It
  contains no serial numbers or account data.
* **Local builds are protected from the updater:** `install-local.sh` installs a self-built binary, and the
  *Update* icons then ask before replacing it with the published release. See [Local builds](#local-builds).
* **New *Software* tab:** commonly recommended apps (Decky Loader, ProtonUp-Qt, Flatseal, ...) with install status.
  Flatpaks are installed for the current user from Flathub without a password.
* **EXPERIMENTAL DisplayLink support:** install, repair (after SteamOS updates) and manage the driver for
  DisplayLink docks from the *Software* tab. Invasive, Desktop Mode only, see
  [recommended software](docs/recommended-software.md#displaylink-experimental).
* **EXPERIMENTAL CPU scheduler toggle:** enables `scx_lavd`, which SteamOS ships but leaves disabled.
* **Game names work again.** Valve retired the `GetAppList` API; names now come from local Steam manifests, with
  the Steam store as a fallback for uninstalled games.
* **Bug fixes**, including "Delete All Uninstalled" deleting data even when the confirmation was cancelled.

See [the tweak explanation page](docs/tweak-explanation.md) for what is recommended and what is experimental, and
[recommended software](docs/recommended-software.md) for the software list.

#### Labels used in this project

| Label | Meaning |
|---|---|
| **Recommended** | Proven benefit or a SteamOS default. Applied by the "Recommended" button. |
| **Optional** | Useful for some people (e.g. emulation, Epic/GOG games). |
| **EXPERIMENTAL** | No proven benefit on current SteamOS, may help or hurt. Never applied automatically. Try one at a time. |

### Notes on the Steam Deck OLED
The latest update resolves the scaling issues on the new OLED Deck, and I figured I should provide an update here:
1. **This (CU2) is still fully compatible with the new OLED models.**
2. Performance improvements should be similar (or possibly slightly better) than on the LCD model (thorough testing pending)

### General Linux Compatibility
As of the latest update, this _should_ be compatible with most Linux systems, with the following limitations:
1. This will not operate on swap partitions, only files.
2. The Game Data and VRAM tabs will likely not work
3. Pop_OS! has a custom swappiness that will override any value set here after reboot.

Please keep in mind that support for non-Steam Deck devices is on a "best effort" basis, and will have a low priority.
Unfortunately, the amount of effort and support that would be needed to guarantee functionality for all distros would
require me to be working on this full-time, which is not the case.

If you want to use the tweaks here without relying on this tool, please see the "How Does it Work" section below.

### VRAM Tab
There's a new VRAM tab which will tell you the current "UMA Frame Buffer Size" setting, and how to configure it if
you haven't already!

### Swap Improvements
The swapfile path is now completely dynamic and the resize functionality can recover in the event of an earlier failure!
You no longer need to manually intervene if a previous swap resize failed, just run the resize again and it'll work its
magic.

### One-Click Game Data Cleanup
There's now a simple "Delete all uninstalled" button in the "Clean Game Data" window. Just click it and all the data
from uninstalled games will be removed! 

**Please keep in mind that non-cloud-saved save games should still be backed up manually before using this.**

## Explanation and Tutorial

If you're interested, please see the [announcement video here](https://youtu.be/C9EjXYZUqUs), where I go over all the
new features and how they work.

## Functionality

* One-click set-to-recommended settings (non-experimental only)
* One-click revert-to-stock settings (SteamOS defaults)
* Live system status: update channels (beta detection), RAM/VRAM, storage, battery, temperatures, fan, zram, ntsync,
  Proton, CPU scheduler
* Swap Tuner
    * Swap File Resizer + Recovery (keeps zram active)
    * zram-aware Swappiness Changer
* Kernel Tweaks
    * HugePages Toggle (SteamOS default)
    * Shared Memory (shmem) Toggle (SteamOS default)
    * Compaction Proactiveness Changer (EXPERIMENTAL)
    * HugePage Defragmentation Toggle (EXPERIMENTAL)
    * Page Lock Unfairness Changer (EXPERIMENTAL)
    * zram page-cluster (EXPERIMENTAL)
    * sched_ext CPU scheduler `scx_lavd` (EXPERIMENTAL)
* Recommended software with install status and one-click Flatpak install
* DisplayLink dock driver manager (EXPERIMENTAL)
* Storage Manager
    * Sync shadercache and compatdata to the same location the game is installed
    * Delete shadercache and compatdata for whichever games you select
    * Delete the shadercache and compatdata for all uninstalled games with a single click
* Full CLI mode

Look below for common questions and answers, or go check out my [YouTube Channel](https://www.youtube.com/@cryobyte33)
for examples on how to use this and what performance you can expect.

## Install

### Simple

[Download this link](https://raw.githubusercontent.com/Mori-Takahashi/steam-deck-utilities/main/InstallCryoUtilities.desktop)
to your desktop (right click and save file) on your Steam Deck, remove the `.download` from the end of the file name, 
then double-click it.

This will install the program, create desktop icons, and create menu entries.

### Manual

See [manual-install.md](https://github.com/Mori-Takahashi/steam-deck-utilities/blob/main/docs/manual-install.md).

### Local builds

To install a binary you built yourself (e.g. `go build ./cmd/cryoutilities` in the repository):

```
./install-local.sh            # uses ./cryoutilities or ./cryo_utilities
./install-local.sh /path/to/binary
```

This installs the binary, launcher, icon and shortcuts, and writes `~/.cryo_utilities/local-build` (version, commit,
SHA-256). The *Update* icons then run `~/.cryo_utilities/update.sh`, which asks before replacing the local build with
the published release and keeps a copy as `cryo_utilities.local-backup`. The binary installed before the first local build is kept once
as `cryo_utilities.previous`. The *Status* tab shows which build is installed and warns if the marker no longer
matches the installed binary or an *Update* icon still downloads the published release directly.

### Offline/Firewalled

In case you're in a firewalled country like China, please see [this post on the original author's website](https://cryobyte.io/posts/2023/03/cryoutilities-offline-installation/)
for install directions and a non-GitHub download link (original version, not this fork).

## Usage

**NOTE:** This **REQUIRES** a password set on the Steam Deck. That can be done with the `passwd` command.

### GUI

After installation, just run the "CryoUtilities" icon on the desktop or the application menu under "Utilities".

### CLI

The latest version has a full CLI handler, which can be used to perform all tweaks, but doesn't perform game data
operations.

```
sudo ~/.cryo_utilities/cryo_utilities <command> [parameter]
```

To see the current system status (no sudo needed):

```
~/.cryo_utilities/cryo_utilities status
```

To create a diagnostic report for a bug report (no sudo needed):

```
~/.cryo_utilities/cryo_utilities report > ~/Desktop/cryoutilities-report.txt
```

If you want to see the available commands and accepted values, you can use:

```
sudo ~/.cryo_utilities/cryo_utilities help
```

**Note:** You _need_ to use sudo for the tweaks to work, otherwise it can't write to the necessary locations on disk.

## Upgrade

Double-click the "Update CryoUtilities" icon on the desktop, you will get a dialog box when the update is complete.
If a [local build](#local-builds) is installed, you are asked first whether to replace it with the published release.

## Uninstall

Double-click the "Uninstall CryoUtilities" icon on the desktop, you will be asked if you're sure, then asked if you want
to revert the tweaks that have been made.

## Revert To Default Settings

To revert to the Steam Deck defaults, do one of the following:

* Boot CryoUtilities and click "Stock" on the homepage.
* Uninstall CryoUtilities, you'll be asked if you want to revert to stock settings. Choose yes.

After choosing these options, the Deck will be identical to an unmodified version.

## Known Issues

* If the drive becomes full during the swap file resize, you can trigger a known SteamOS bug that causes boot loops.
    * CryoUtilities is programmed in such a way to not allow this, but in the very worst cases it's still possible if
      something is operating/downloading in the background, at the same time CryoUtilities resizes the swap file.
    * In the event that it happens, you need to either get into a live environment and delete some files, or reinstall
      SteamOS with the non-destructive method.
* SteamOS updates or a reinstall can reset settings stored in `/etc`. Check the *Status* and *Tweaks* tabs after a
  major SteamOS update and re-apply if needed.
* While using CLI mode, it is possible that the swap file resize takes long enough that the sudo credentials will time
  out.
    * This does not occur in GUI mode, due to how I was able to implement authentication, and will be patched out of
      CLI-only mode soon.

## FAQ

See [the FAQ page](https://github.com/Mori-Takahashi/steam-deck-utilities/blob/main/docs/faq.md).

## What does it do?

See [the tweak explanation page](https://github.com/Mori-Takahashi/steam-deck-utilities/blob/main/docs/tweak-explanation.md).

## Troubleshooting

### CryoUtilities doesn't appear after double-clicking the icon on the desktop

* Make sure that you're using SteamOS 3.4 or later (3.6+ recommended)
* Verify that `/home/deck/.cryo_utilities/cryo_utilities` and `/home/deck/.cryo_utilities/launcher.sh` exist
    * `/home/deck/.cryo_utilities` is a hidden directory, so ensure that you can view hidden files

If the above doesn't work, please open an issue here or contact the original project's [Discord](https://discord.gg/ySe8WGVNPv)!

### I have instability in a game after using CryoUtilities' recommended settings

Try rebooting the Deck and trying again, I haven't heard of instability post-reboot, but if you find some please let
me know!

### Right-clicking the link to save it doesn't open a dialog box

Reboot the Deck or restart desktop mode, afterwards the link should work.

### The .desktop file just opens with KWrite after I download it.

Make sure the `CryoUtilities.desktop` file is on the desktop when you run it. If that still doesn't work, try one of the
following:

* Run `chmod +x ~/Downloads/InstallCryoUtilities.desktop` and then try again.
* Add `CryoUtilities.desktop` as a Non-Steam game and run it from Steam.

### The swap resize times out

Go to Game Mode, navigate to Settings > System, then press "Run storage device maintenance tasks" at the very bottom.
After it's completed, you should be able to resize the swap file easily.

### Trying to do anything crashes the program

Make sure that you installed using the installer. If you can't, then run:

```bash
chown -R deck:deck ~/.cryo_utilities
chmod -R 777 ~/.cryo_utilities
```

These permissions are more open than necessary, though, so only do it as a last resort.

