#!/usr/bin/env bash
set -euo pipefail

if [[ "${EUID:-$(id -u)}" -eq 0 ]]; then
  INSTALL_DIR="/opt/SqRT"
  BIN_LINK="/usr/local/bin/sqrt"
  DESKTOP_FILE="/usr/share/applications/sqrt.desktop"
  ICON_FILE="/usr/share/icons/hicolor/512x512/apps/sqrt.png"
else
  INSTALL_DIR="${HOME}/.local/opt/SqRT"
  BIN_LINK="${HOME}/.local/bin/sqrt"
  DESKTOP_FILE="${HOME}/.local/share/applications/sqrt.desktop"
  ICON_FILE="${HOME}/.local/share/icons/hicolor/512x512/apps/sqrt.png"
fi

rm -f "${BIN_LINK}" "${DESKTOP_FILE}" "${ICON_FILE}"
rm -rf "${INSTALL_DIR}"
echo "SqRT uninstalled."
