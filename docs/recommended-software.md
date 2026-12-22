# Recommended Software

The *Software* tab in CryoUtilities shows these with their install status. Flatpaks are installed for the current
user from Flathub (`flatpak install --user`), no password required. Everything else links to the official website.

| Software | Label | Why |
|---|---|---|
| [Decky Loader](https://decky.xyz) | Recommended | Plugin loader for Game Mode. Install from the website in Desktop Mode. |
| ProtonUp-Qt (`net.davidotek.pupgui2`) | Recommended | Installs/updates GE-Proton. GE-Proton10-10+ uses ntsync automatically. |
| Flatseal (`com.github.tchx84.Flatseal`) | Recommended | Manage Flatpak permissions, e.g. microSD card access. |
| Heroic Games Launcher (`com.heroicgameslauncher.hgl`) | Optional | Epic Games, GOG and Amazon games. |
| Warehouse (`io.github.flattool.Warehouse`) | Optional | Manage Flatpaks and remove leftover data. |
| [EmuDeck](https://www.emudeck.com) | Optional | Emulators and Steam ROM Manager, only for emulation. |
| DisplayLink (USB docks) | EXPERIMENTAL | Driver for docks/adapters with a DisplayLink chip. See below. |
| PowerTools (Decky plugin) | EXPERIMENTAL | CPU/GPU clocks and SMT. Mostly saves battery; wrong values can cause instability. |
| Frame generation (lsfg-vk, Decky plugin) | EXPERIMENTAL | Needs the paid Windows app "Lossless Scaling". Higher FPS counter, but more input latency and artifacts. |

## DisplayLink (EXPERIMENTAL)

Docks and USB adapters with a DisplayLink chip (USB vendor ID `17e9`) need a proprietary driver that is not part of
SteamOS. CryoUtilities bundles a manager that installs it, but this is **experimental and invasive**:

* It turns off the SteamOS read-only mode (and turns it back on afterwards).
* It installs build tools and kernel headers with `pacman` and reinstalls a few system packages to restore the C
  headers SteamOS strips out.
* It builds `evdi-dkms` (kernel module) and `displaylink` from the AUR.
* **Every SteamOS update removes it again.** A login check reminds you to repair it.
* It works in **Desktop Mode only**; Game Mode usually doesn't use DisplayLink screens.

The *Software* tab shows the real state (packages, module built for the running kernel, service, dock connected)
and offers *Install*, *Repair* (after a SteamOS update) or *Open manager* (status, restart service, log, uninstall).
The scripts are extracted to `~/.cryo_utilities/displaylink/`, where the build files and `setup.log` also live.

The DisplayLink driver itself is proprietary software by Synaptics and is downloaded from the AUR during the
installation; it is not shipped with CryoUtilities.

## Useful Decky Plugins

Installed from the Decky store in Game Mode:

* **Storage Cleaner**: removes shader cache and compatibility data of uninstalled games.
* **ProtonDB Badges**: shows ProtonDB ratings in the library.
* **SteamGridDB**: custom artwork for non-Steam games.
* **CSS Loader**: themes for the Steam UI.

## Built Into SteamOS (no install needed)

* **Performance overlay** (MangoHud): Quick Access Menu > Performance. Use the frametime graph to compare tweaks.
* **Frame limiter, TDP limit, GPU clock, half-rate shading, FSR**: Quick Access Menu > Performance.
* **TRIM**: runs automatically on current SteamOS.
