#!/bin/bash
# Author: CryoByte33 and contributors to the CryoUtilities project
#
# Installed as ~/.cryo_utilities/update.sh by install-local.sh. If a local build is installed, it asks before the
# published release replaces it, and keeps a backup of the local binary. Otherwise it runs the installer directly.

INSTALL_DIR="$HOME/.cryo_utilities"
MARKER="$INSTALL_DIR/local-build"
REPO="Mori-Takahashi/steam-deck-utilities"
INSTALLER_URL="https://raw.githubusercontent.com/$REPO/main/install.sh"

marker_value() {
  sed -n "s/^$1=//p" "$MARKER" | head -n 1
}

if [ -f "$MARKER" ] && [ -f "$INSTALL_DIR/cryo_utilities" ]; then
  expected="$(marker_value sha256)"
  actual="$(sha256sum "$INSTALL_DIR/cryo_utilities" | cut -d' ' -f1)"
  if [ -n "$expected" ] && [ "$expected" = "$actual" ]; then
    text="A <b>local build</b> of CryoUtilities is installed:\n\nVersion $(marker_value version), commit $(marker_value commit), installed $(marker_value date)\n\n"
    text+="Updating replaces it with the latest published release, which may not contain your local changes.\n"
    text+="A copy of the local build is kept as cryo_utilities.local-backup."
    if ! zenity --question --title="Local build installed" --text="$text" \
      --ok-label="Replace with release" --cancel-label="Keep local build" --width=550 2>/dev/null; then
      exit 0
    fi
    cp -f "$INSTALL_DIR/cryo_utilities" "$INSTALL_DIR/cryo_utilities.local-backup"
  fi
fi

installer="$(curl -fsSL "$INSTALLER_URL")" || {
  zenity --error --text="Couldn't download the CryoUtilities installer.\n\nThis may be a network or GitHub issue." --width=400 2>/dev/null
  exit 1
}
# The marker is only removed once the published release is installed, so a failed update keeps the local build marked.
if bash -s -- <<<"$installer"; then
  rm -f "$MARKER"
fi
