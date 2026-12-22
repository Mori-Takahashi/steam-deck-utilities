#!/bin/bash
# Author: CryoByte33 and contributors to the CryoUtilities project
#
# Installs a self-built CryoUtilities binary (e.g. from `go build ./cmd/cryoutilities`) and protects it from the
# updater: the "Update CryoUtilities" shortcuts are pointed at update.sh, which asks before replacing a
# local build with the published release.
#
# Usage: ./install-local.sh [path/to/binary]
#        Without an argument, ./cryoutilities or ./cryo_utilities in the repository is used.
set -euo pipefail

REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
INSTALL_DIR="$HOME/.cryo_utilities"
MARKER="$INSTALL_DIR/local-build"

BINARY="${1:-}"
if [ -z "$BINARY" ]; then
  for candidate in "$REPO_DIR/cryoutilities" "$REPO_DIR/cryo_utilities"; do
    if [ -f "$candidate" ]; then
      BINARY="$candidate"
      break
    fi
  done
fi
if [ -z "$BINARY" ] || [ ! -f "$BINARY" ]; then
  echo "Error: no binary found. Build it first (go build ./cmd/cryoutilities) or pass its path." >&2
  exit 1
fi
if [ "$(head -c 4 "$BINARY" | od -An -c | tr -d ' ')" != '177ELF' ]; then
  echo "Error: $BINARY is not a Linux executable." >&2
  exit 1
fi

# Build metadata. The binary is not run here: starting it would truncate the log file.
VERSION="$(sed -n 's/^var CurrentVersionNumber = "\(.*\)"/\1/p' "$REPO_DIR/internal/config.go")"
COMMIT="unknown"
DIRTY="false"
if git -C "$REPO_DIR" rev-parse --git-dir &>/dev/null; then
  COMMIT="$(git -C "$REPO_DIR" rev-parse --short HEAD)"
  if [ -n "$(git -C "$REPO_DIR" status --porcelain --untracked-files=no)" ]; then
    DIRTY="true"
  fi
fi

mkdir -p "$INSTALL_DIR"

# Keep the binary that was installed before the first local build, so it can be restored without a download.
# It is usually a published release, but may be a build that was copied in by hand.
if [ -f "$INSTALL_DIR/cryo_utilities" ] && [ ! -f "$MARKER" ]; then
  cp -f "$INSTALL_DIR/cryo_utilities" "$INSTALL_DIR/cryo_utilities.previous"
  echo "Backed up the previous binary to $INSTALL_DIR/cryo_utilities.previous"
fi

# Install via rename, so a running CryoUtilities doesn't cause "Text file busy".
install -m 755 "$BINARY" "$INSTALL_DIR/cryo_utilities.new"
mv -f "$INSTALL_DIR/cryo_utilities.new" "$INSTALL_DIR/cryo_utilities"

install -m 755 "$REPO_DIR/launcher.sh" "$INSTALL_DIR/launcher.sh"
install -m 755 "$REPO_DIR/update-local.sh" "$INSTALL_DIR/update.sh"
install -m 755 "$REPO_DIR/uninstall.sh" "$INSTALL_DIR/uninstall.sh"
install -m 644 "$REPO_DIR/cmd/cryoutilities/Icon.png" "$INSTALL_DIR/cryo-utilities.png"
xdg-icon-resource install --novendor --size 64 "$INSTALL_DIR/cryo-utilities.png" cryo-utilities 2>/dev/null || true

cat >"$MARKER" <<EOF
# Written by install-local.sh. Delete this file to treat the installed binary as a published release.
version=$VERSION
commit=$COMMIT
dirty=$DIRTY
date=$(date +%Y-%m-%d)
sha256=$(sha256sum "$INSTALL_DIR/cryo_utilities" | cut -d' ' -f1)
EOF

# write_entry <file> <name> <exec> <icon> [category]
write_entry() {
  local categories=""
  if [ -n "${5:-}" ]; then
    categories="Categories=$5"$'\n'
  fi
  mkdir -p "$(dirname "$1")"
  printf '#!/usr/bin/env xdg-open\n[Desktop Entry]\nName=%s\nExec=%s\nIcon=%s\nTerminal=false\nType=Application\n%sStartupNotify=false\n' \
    "$2" "$3" "$4" "$categories" >"$1"
  chmod +x "$1"
}

APPS="$HOME/.local/share/applications"
write_entry "$HOME/Desktop/CryoUtilities.desktop" "CryoUtilities" "bash $INSTALL_DIR/launcher.sh" "cryo-utilities"
write_entry "$HOME/Desktop/UpdateCryoUtilities.desktop" "Update CryoUtilities" "bash $INSTALL_DIR/update.sh" "bittorrent-sync"
write_entry "$HOME/Desktop/CryoUtilitiesUninstall.desktop" "Uninstall CryoUtilities" "bash $INSTALL_DIR/uninstall.sh" "delete"
write_entry "$APPS/CryoUtilities.desktop" "CryoUtilities" "bash $INSTALL_DIR/launcher.sh" "cryo-utilities" "Utility"
write_entry "$APPS/UpdateCryoUtilities.desktop" "CryoUtilities - Update" "bash $INSTALL_DIR/update.sh" "bittorrent-sync" "Utility"
write_entry "$APPS/CryoUtilitiesUninstall.desktop" "CryoUtilities - Uninstall" "bash $INSTALL_DIR/uninstall.sh" "delete" "Utility"
update-desktop-database "$APPS" 2>/dev/null || true

DIRTY_NOTE=""
if [ "$DIRTY" = "true" ]; then
  DIRTY_NOTE=" (with uncommitted changes)"
fi
echo "Installed local build $VERSION, commit $COMMIT$DIRTY_NOTE."
echo "The Update shortcuts now ask before replacing it with the published release."
