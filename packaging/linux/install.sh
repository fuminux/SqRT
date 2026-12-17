#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

ensure_linux_deps() {
  local has_webkit=false
  if command -v ldconfig >/dev/null 2>&1 && ldconfig -p 2>/dev/null | grep -q 'libwebkit2gtk-4\.1\.so'; then
    has_webkit=true
  elif ls /usr/lib*/libwebkit2gtk-4.1.so* /usr/lib/*-linux-gnu/libwebkit2gtk-4.1.so* >/dev/null 2>&1; then
    has_webkit=true
  fi

  if [[ "${has_webkit}" == "true" ]]; then
    return 0
  fi

  local sudo_cmd=""
  if [[ "${EUID:-$(id -u)}" -ne 0 ]]; then
    if command -v sudo >/dev/null 2>&1; then
      sudo_cmd="sudo"
    else
      echo "Warning: libwebkit2gtk-4.1 not found and sudo is unavailable. Install webkit2gtk-4.1 + gtk3 manually."
      return 0
    fi
  fi

  echo "Installing runtime dependencies (WebKit2GTK 4.1 + GTK3)..."
  if command -v apt-get >/dev/null 2>&1; then
    ${sudo_cmd} apt-get update && ${sudo_cmd} apt-get install -y libwebkit2gtk-4.1-0 libgtk-3-0 || true
  elif command -v dnf >/dev/null 2>&1; then
    ${sudo_cmd} dnf install -y webkit2gtk4.1 gtk3 || true
  elif command -v pacman >/dev/null 2>&1; then
    ${sudo_cmd} pacman -Sy --needed --noconfirm webkit2gtk-4.1 gtk3 || true
  elif command -v zypper >/dev/null 2>&1; then
    ${sudo_cmd} zypper --non-interactive install libwebkit2gtk-4_1-0 gtk3 || true
  else
    echo "Please install WebKit2GTK 4.1 and GTK 3 using your distro's package manager."
  fi
}

ensure_linux_deps

if [[ "${EUID:-$(id -u)}" -eq 0 ]]; then
  INSTALL_DIR="/opt/SqRT"
  BIN_DIR="/usr/local/bin"
  APP_DIR="/usr/share/applications"
  ICON_DIR="/usr/share/icons/hicolor/512x512/apps"
else
  INSTALL_DIR="${HOME}/.local/opt/SqRT"
  BIN_DIR="${HOME}/.local/bin"
  APP_DIR="${HOME}/.local/share/applications"
  ICON_DIR="${HOME}/.local/share/icons/hicolor/512x512/apps"
fi

echo "Installing SqRT into ${INSTALL_DIR}..."
mkdir -p "${INSTALL_DIR}/bin" "${BIN_DIR}" "${APP_DIR}" "${ICON_DIR}"

cp -f "${SCRIPT_DIR}/sqrt" "${INSTALL_DIR}/sqrt"
cp -f "${SCRIPT_DIR}/bin/xray" "${INSTALL_DIR}/bin/xray"
cp -f "${SCRIPT_DIR}/bin/geoip.dat" "${INSTALL_DIR}/bin/geoip.dat"
cp -f "${SCRIPT_DIR}/bin/geosite.dat" "${INSTALL_DIR}/bin/geosite.dat"
cp -f "${SCRIPT_DIR}/bin/LICENSE" "${INSTALL_DIR}/bin/LICENSE"
cp -f "${SCRIPT_DIR}/sqrt.png" "${INSTALL_DIR}/sqrt.png"
cp -f "${SCRIPT_DIR}/uninstall.sh" "${INSTALL_DIR}/uninstall.sh"

chmod +x "${INSTALL_DIR}/sqrt" "${INSTALL_DIR}/bin/xray" "${INSTALL_DIR}/uninstall.sh"
ln -sf "${INSTALL_DIR}/sqrt" "${BIN_DIR}/sqrt"
cp -f "${SCRIPT_DIR}/sqrt.png" "${ICON_DIR}/sqrt.png"

cat > "${APP_DIR}/sqrt.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=SqRT
GenericName=Multi-Hop VPN Client
Comment=Cascading Multi-Hop VPN client powered by Xray-core
Exec=${INSTALL_DIR}/sqrt
Icon=sqrt
Terminal=false
Categories=Network;Security;
StartupWMClass=SqRT
EOF

chmod 644 "${APP_DIR}/sqrt.desktop"
command -v update-desktop-database >/dev/null 2>&1 && update-desktop-database "${APP_DIR}" >/dev/null 2>&1 || true

if [[ "${EUID:-$(id -u)}" -eq 0 ]] && command -v setcap >/dev/null 2>&1; then
  echo "Granting cap_net_admin,cap_net_bind_service+ep to ${INSTALL_DIR}/bin/xray for rootless TUN..."
  setcap cap_net_admin,cap_net_bind_service+ep "${INSTALL_DIR}/bin/xray" || true
elif command -v sudo >/dev/null 2>&1 && command -v setcap >/dev/null 2>&1; then
  echo "Granting rootless TUN capability via sudo setcap (optional — skip with Ctrl+C if using System Proxy only)..."
  sudo setcap cap_net_admin,cap_net_bind_service+ep "${INSTALL_DIR}/bin/xray" || true
else
  echo ""
  echo "Tip: to use TUN mode without running SqRT as root, run:"
  echo "  sudo setcap cap_net_admin,cap_net_bind_service+ep \"${INSTALL_DIR}/bin/xray\""
fi

echo "SqRT installed! Launch via application menu or 'sqrt'."
