#!/usr/bin/env bash
# DisplayLink-Setup für das Steam Deck (SteamOS)
# Installiert evdi (Kernel-Modul) + DisplayLink-Dienst aus dem AUR.
#
# Aufruf (als Benutzer "deck", NICHT mit sudo):
#   bash displaylink-setup.sh              # installieren / reparieren
#   bash displaylink-setup.sh --uninstall  # entfernen
#
# Umgebungsvariablen (werden von der grafischen Oberfläche gesetzt):
#   SUDO_ASKPASS=...   Passwort grafisch abfragen statt im Terminal
#   AUTO_YES=1         keine Rückfragen
#
# Nach jedem SteamOS-Update muss das Skript erneut ausgeführt werden.

set -euo pipefail

APP_DIR="$(dirname "$(readlink -f "$0")")"
BUILD_DIR="$APP_DIR/build"
LOG="$APP_DIR/setup.log"
AUR_PKGS=(evdi-dkms displaylink)
MODE="${1:-install}"

mkdir -p "$BUILD_DIR"
exec > >(tee -a "$LOG") 2>&1
echo; echo "######## $(date '+%F %T')  Modus: $MODE ########"

step() { echo; echo "==> $*"; }
fail() { echo; echo "FEHLER: $*"; echo "Log: $LOG"; exit 1; }

# --- sudo vorbereiten --------------------------------------------------------
[[ $EUID -eq 0 ]] && fail "Bitte NICHT mit sudo starten, sondern als normaler Benutzer."
grep -q '^ID=steamos' /etc/os-release || fail "Das ist kein SteamOS."

step "Administrator-Passwort abfragen"
if [[ -n "${SUDO_ASKPASS:-}" ]]; then
    sudo -A -v || fail "Passwort falsch oder abgebrochen."
else
    sudo -v || fail "sudo fehlgeschlagen (falsches Passwort?)."
fi
( while true; do sudo -n true; sleep 50; kill -0 "$$" 2>/dev/null || exit; done ) 2>/dev/null &
KEEPALIVE=$!
trap 'kill $KEEPALIVE 2>/dev/null || true' EXIT

readonly_back_on() {
    if [[ "${AUTO_YES:-}" == 1 ]]; then
        ans=j
    else
        read -r -p "Schreibschutz von SteamOS wieder einschalten? [J/n] " ans
    fi
    if [[ ! "$ans" =~ ^[nN] ]]; then
        sudo steamos-readonly enable || true
        echo "Schreibschutz ist wieder an."
    fi
}

# --- Deinstallieren ----------------------------------------------------------
if [[ "$MODE" == "--uninstall" ]]; then
    step "Schreibschutz abschalten"
    sudo steamos-readonly disable || true
    step "DisplayLink-Dienst stoppen"
    sudo systemctl disable --now displaylink.service 2>/dev/null || true
    sudo modprobe -r evdi 2>/dev/null || true
    step "Pakete entfernen"
    mapfile -t INSTALLED < <(pacman -Qq displaylink displaylink-debug evdi-dkms evdi-dkms-debug 2>/dev/null || true)
    if (( ${#INSTALLED[@]} )); then
        sudo pacman -Rns --noconfirm "${INSTALLED[@]}"
    else
        echo "Keine DisplayLink-Pakete installiert."
    fi
    sudo rm -rf /opt/displaylink
    readonly_back_on
    echo; echo "DisplayLink wurde entfernt."
    exit 0
fi

# --- 0. Vorabprüfungen -------------------------------------------------------
curl -sfI https://aur.archlinux.org >/dev/null || fail "Keine Internetverbindung zum AUR."
KERNEL_PKG=$(pacman -Qoq "/usr/lib/modules/$(uname -r)/vmlinuz")
HEADERS_PKG="${KERNEL_PKG}-headers"
echo "Kernel: $(uname -r)  ->  Header-Paket: $HEADERS_PKG"

# --- 1. Schreibschutz aus + pacman vorbereiten ------------------------------
step "Schreibschutz von SteamOS abschalten"
sudo steamos-readonly disable || true

step "pacman-Schlüssel einrichten"
sudo pacman-key --init
sudo pacman-key --populate archlinux holo

step "Paketlisten aktualisieren"
sudo pacman -Sy

# --- 2. Build-Werkzeuge + Kernel-Header -------------------------------------
step "Build-Werkzeuge und Kernel-Header installieren"
sudo pacman -S --needed --noconfirm \
    base-devel git wget dkms "$HEADERS_PKG" \
    libusb libdrm pybind11 python-setuptools

# SteamOS liefert Pakete ohne /usr/include aus -> betroffene Pakete neu installieren
step "Fehlende Header-Dateien (/usr/include) wiederherstellen"
NEEDED=(glibc linux-api-headers libxcrypt zlib zstd xz openssl libelf libdrm libusb python)
MISSING=()
for p in "${NEEDED[@]}"; do
    # pacman -Qk liefert Exit-Code 1 bei fehlenden Dateien -> Ausgabe erst einsammeln
    out=$(LANG=C pacman -Qk "$p" 2>&1 || true)
    if grep -q '^warning: .*/usr/include/' <<<"$out"; then
        MISSING+=("$p")
    fi
done
if (( ${#MISSING[@]} )); then
    echo "Neu installieren: ${MISSING[*]}"
    # Die vielen "konnte Dateiinformationen nicht ermitteln"-Warnungen ausblenden.
    # Ob es geklappt hat, prüft die stdio.h-Kontrolle direkt danach.
    { sudo pacman -S --noconfirm "${MISSING[@]}" 2>&1 | grep -v 'konnte Dateiinformationen\|could not get file information'; } || true
else
    echo "Nichts fehlt."
fi
[[ -f /usr/include/stdio.h ]] || fail "/usr/include/stdio.h fehlt weiterhin – Compiler wird nicht funktionieren."
[[ -d "/usr/lib/modules/$(uname -r)/build" ]] || fail "Kernel-Header für $(uname -r) fehlen."

# --- 3. AUR-Pakete bauen und installieren -----------------------------------
already_ok() {
    case "$1" in
        evdi-dkms)   pacman -Q evdi-dkms &>/dev/null && dkms status 2>/dev/null | grep -q "$(uname -r).*installed" ;;
        displaylink) pacman -Q displaylink &>/dev/null ;;
    esac
}

for pkg in "${AUR_PKGS[@]}"; do
    if already_ok "$pkg"; then
        step "$pkg ist schon installiert – überspringe"
        continue
    fi
    step "AUR-Paket bauen: $pkg"
    cd "$BUILD_DIR"
    rm -rf "$pkg"
    git clone --depth 1 "https://aur.archlinux.org/${pkg}.git"
    cd "$pkg"
    makepkg -sf --noconfirm
    step "Installieren: $pkg"
    # Debug-Pakete weglassen; Reste einer früheren Installation dürfen überschrieben werden
    mapfile -t FILES < <(ls ./*.pkg.tar.zst | grep -v -- '-debug-')
    echo "Hinweis: Eine Meldung 'module not found: blake2b_generic' ist harmlos (im Kernel fest eingebaut)."
    sudo pacman -U --noconfirm --overwrite '/opt/displaylink/*' "${FILES[@]}"
done

# --- 4. Modul prüfen und Dienst starten -------------------------------------
step "evdi-Modul prüfen"
dkms status | grep -i evdi || fail "evdi wurde nicht von DKMS gebaut."
sudo modprobe evdi || fail "evdi-Modul lässt sich nicht laden."
lsmod | grep -q '^evdi' && echo "evdi geladen."

step "DisplayLink-Dienst aktivieren"
sudo systemctl daemon-reload
sudo systemctl enable --now displaylink.service
systemctl is-active displaylink.service || fail "DisplayLink-Dienst startet nicht."

# --- 5. Schreibschutz wieder an ---------------------------------------------
readonly_back_on

cat <<'EOF'

==========================================================
 Fertig!
 - Dock anschließen (USB-C) und Monitor einstecken.
 - Funktioniert im DESKTOP-Modus, im Spielmodus meist nicht.
 - Nach einem SteamOS-Update erneut "Installieren" wählen.
==========================================================
EOF
