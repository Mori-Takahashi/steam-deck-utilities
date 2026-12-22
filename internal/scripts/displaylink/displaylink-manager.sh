#!/usr/bin/env bash
# DisplayLink Manager – grafische Oberfläche für das Steam Deck (Desktop-Modus)
#
#   bash displaylink-manager.sh           # Hauptmenü
#   bash displaylink-manager.sh --check   # nach dem Login: prüfen, ob ein Update den Treiber gelöscht hat
#   bash displaylink-manager.sh --install # direkt installieren/reparieren (wird von CryoUtilities genutzt)

APP_DIR="$(dirname "$(readlink -f "$0")")"
SETUP="$APP_DIR/displaylink-setup.sh"
ASKPASS="$APP_DIR/askpass.sh"
LOG="$APP_DIR/setup.log"
MARKER="$APP_DIR/.installed"
AUTOSTART="$HOME/.config/autostart/displaylink-check.desktop"
TITLE="DisplayLink Manager"

ok()  { [[ $1 == 0 ]] && echo "✅" || echo "❌"; }

driver_ok() {
    pacman -Q evdi-dkms displaylink &>/dev/null &&
    dkms status 2>/dev/null | grep -q "$(uname -r).*installed"
}

status_text() {
    local k; k=$(uname -r)
    pacman -Q evdi-dkms &>/dev/null;                               local s1=$?
    dkms status 2>/dev/null | grep -q "$k.*installed";             local s2=$?
    pacman -Q displaylink &>/dev/null;                             local s3=$?
    lsmod | grep -q '^evdi';                                       local s4=$?
    systemctl is-active --quiet displaylink.service;              local s5=$?
    lsusb -d 17e9: &>/dev/null;                                    local s6=$?
    cat <<EOF
Kernel: $k

$(ok $s1)  evdi-Paket installiert
$(ok $s2)  evdi für diesen Kernel gebaut
$(ok $s3)  DisplayLink-Software installiert
$(ok $s4)  evdi-Modul geladen
$(ok $s5)  DisplayLink-Dienst läuft
$(ok $s6)  DisplayLink-Dock angeschlossen

SteamOS-Schreibschutz: $(steamos-readonly status 2>/dev/null)
EOF
}

# Startet das Setup-Skript sichtbar in einem Konsole-Fenster und wartet darauf.
run_in_konsole() {
    local mode="$1" rcfile; rcfile=$(mktemp)
    konsole --nofork --hide-menubar --hide-tabbar -p tabtitle="$TITLE" -e bash -c '
        SUDO_ASKPASS="$1" AUTO_YES=1 bash "$2" "$3"
        echo $? > "$4"
        echo; read -r -n1 -p "Beliebige Taste drücken, um dieses Fenster zu schließen …"
    ' _ "$ASKPASS" "$SETUP" "$mode" "$rcfile"
    local rc; rc=$(cat "$rcfile" 2>/dev/null || echo 1); rm -f "$rcfile"
    return "${rc:-1}"
}

enable_autostart() {
    mkdir -p "$(dirname "$AUTOSTART")"
    cat > "$AUTOSTART" <<EOF
[Desktop Entry]
Type=Application
Name=DisplayLink Update-Prüfung
Exec=bash "$APP_DIR/displaylink-manager.sh" --check
X-KDE-autostart-after=panel
NoDisplay=true
EOF
}

do_install() {
    kdialog --title "$TITLE" --yesno "DisplayLink jetzt installieren bzw. reparieren?

• Dauert etwa 5–15 Minuten (Internet nötig).
• Du wirst einmal nach deinem Passwort gefragt.
• Der Fortschritt wird in einem Konsole-Fenster angezeigt." || return
    if run_in_konsole install; then
        touch "$MARKER"
        enable_autostart
        kdialog --title "$TITLE" --msgbox "✅ Installation erfolgreich!

Schließe jetzt das Dock an und stecke den Monitor ein.
Hinweis: Funktioniert nur im Desktop-Modus.

Nach einem SteamOS-Update erinnert dich dieses Programm beim Anmelden automatisch daran, den Treiber neu zu installieren."
    else
        kdialog --title "$TITLE" --error "❌ Die Installation ist fehlgeschlagen.

Details stehen im Log:
$LOG

Über „Log anzeigen“ im Menü kannst du es öffnen."
    fi
}

do_uninstall() {
    kdialog --title "$TITLE" --warningyesno "DisplayLink wirklich vom Steam Deck entfernen?" || return
    if run_in_konsole --uninstall; then
        rm -f "$MARKER" "$AUTOSTART"
        kdialog --title "$TITLE" --msgbox "DisplayLink wurde entfernt."
    else
        kdialog --title "$TITLE" --error "Entfernen fehlgeschlagen. Details im Log:
$LOG"
    fi
}

do_restart_service() {
    SUDO_ASKPASS="$ASKPASS" sudo -A bash -c 'modprobe evdi; systemctl restart displaylink.service' \
        && kdialog --title "$TITLE" --passivepopup "DisplayLink-Dienst neu gestartet." 4 \
        || kdialog --title "$TITLE" --error "Neustart des Dienstes fehlgeschlagen."
}

# --- Prüfung beim Login ------------------------------------------------------
if [[ "${1:-}" == "--check" ]]; then
    sleep 10   # Desktop erst fertig laden lassen
    if [[ -f "$MARKER" ]] && ! driver_ok; then
        kdialog --title "$TITLE" --yesno "SteamOS wurde offenbar aktualisiert – dabei wurde der DisplayLink-Treiber entfernt.

Jetzt neu installieren?" && do_install
    fi
    exit 0
fi

# --- Direkt installieren (z. B. aus CryoUtilities) --------------------------
if [[ "${1:-}" == "--install" ]]; then
    do_install
    exit 0
fi

# --- Hauptmenü ---------------------------------------------------------------
while true; do
    if driver_ok; then head="✅ DisplayLink ist installiert."; else head="❌ DisplayLink ist nicht (vollständig) installiert."; fi
    choice=$(kdialog --title "$TITLE" --geometry 460x330 --menu "$head

Was möchtest du tun?" \
        status    "🔍  Status anzeigen" \
        install   "⬇️  Installieren / Reparieren (z. B. nach SteamOS-Update)" \
        restart   "🔄  DisplayLink-Dienst neu starten" \
        log       "📄  Log anzeigen" \
        uninstall "🗑️  Deinstallieren") || exit 0
    case "$choice" in
        status)    kdialog --title "$TITLE" --msgbox "$(status_text)" ;;
        install)   do_install ;;
        restart)   do_restart_service ;;
        log)       if [[ -f "$LOG" ]]; then kdialog --title "$TITLE – Log" --geometry 900x600 --textbox "$LOG"; else kdialog --title "$TITLE" --sorry "Noch kein Log vorhanden."; fi ;;
        uninstall) do_uninstall ;;
    esac
done
