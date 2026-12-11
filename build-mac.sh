#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"

APP_NAME="Ampere"
BUNDLE_DIR="build/bin/${APP_NAME}.app"
CONTENTS_DIR="${BUNDLE_DIR}/Contents"
MACOS_DIR="${CONTENTS_DIR}/MacOS"
RESOURCES_DIR="${CONTENTS_DIR}/Resources"

rm -rf "${BUNDLE_DIR}"
mkdir -p "${MACOS_DIR}" "${RESOURCES_DIR}"

echo "Building ${APP_NAME} (macOS production binary)..."
CGO_ENABLED=1 go build -tags desktop,production -ldflags "-w -s" -o "${MACOS_DIR}/${APP_NAME}" .

echo "Generating macOS app icon (.icns)..."
ICONSET_DIR="$(mktemp -d)/Ampere.iconset"
mkdir -p "${ICONSET_DIR}"
SRC_ICON="build/appicon.png"
sips -s format png -z 16 16     "${SRC_ICON}" --out "${ICONSET_DIR}/icon_16x16.png" >/dev/null
sips -s format png -z 32 32     "${SRC_ICON}" --out "${ICONSET_DIR}/icon_16x16@2x.png" >/dev/null
sips -s format png -z 32 32     "${SRC_ICON}" --out "${ICONSET_DIR}/icon_32x32.png" >/dev/null
sips -s format png -z 64 64     "${SRC_ICON}" --out "${ICONSET_DIR}/icon_32x32@2x.png" >/dev/null
sips -s format png -z 128 128   "${SRC_ICON}" --out "${ICONSET_DIR}/icon_128x128.png" >/dev/null
sips -s format png -z 256 256   "${SRC_ICON}" --out "${ICONSET_DIR}/icon_128x128@2x.png" >/dev/null
sips -s format png -z 256 256   "${SRC_ICON}" --out "${ICONSET_DIR}/icon_256x256.png" >/dev/null
sips -s format png -z 512 512   "${SRC_ICON}" --out "${ICONSET_DIR}/icon_256x256@2x.png" >/dev/null
sips -s format png -z 512 512   "${SRC_ICON}" --out "${ICONSET_DIR}/icon_512x512.png" >/dev/null
sips -s format png -z 1024 1024 "${SRC_ICON}" --out "${ICONSET_DIR}/icon_512x512@2x.png" >/dev/null
iconutil -c icns "${ICONSET_DIR}" -o "${RESOURCES_DIR}/iconfile.icns"
rm -rf "$(dirname "${ICONSET_DIR}")"

echo "Writing Info.plist..."
cat > "${CONTENTS_DIR}/Info.plist" << 'EOF'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>CFBundlePackageType</key>
    <string>APPL</string>
    <key>CFBundleName</key>
    <string>Ampere</string>
    <key>CFBundleDisplayName</key>
    <string>Ampere</string>
    <key>CFBundleExecutable</key>
    <string>Ampere</string>
    <key>CFBundleIdentifier</key>
    <string>com.wails.Ampere</string>
    <key>CFBundleVersion</key>
    <string>1.0.0</string>
    <key>CFBundleShortVersionString</key>
    <string>1.0.0</string>
    <key>CFBundleIconFile</key>
    <string>iconfile</string>
    <key>LSMinimumSystemVersion</key>
    <string>11.0.0</string>
    <key>NSHighResolutionCapable</key>
    <string>true</string>
    <key>NSHumanReadableCopyright</key>
    <string>Copyright © 2026 Alex Kuszewski</string>
</dict>
</plist>
EOF

echo "Ad-hoc signing ${BUNDLE_DIR}..."
codesign --force --deep --sign - "${BUNDLE_DIR}"
codesign --verify --deep --strict "${BUNDLE_DIR}"

echo "Built successfully: $(pwd)/${BUNDLE_DIR}"

if [ "${CI:-false}" != "true" ] && [ "${AMPERE_SKIP_INSTALL:-0}" != "1" ]; then
  INSTALL_DIR="${HOME}/Documents/Photos"
  INSTALL_APP="${INSTALL_DIR}/${APP_NAME}.app"
  mkdir -p "${INSTALL_DIR}"
  rm -rf "${INSTALL_APP}"
  ditto "${BUNDLE_DIR}" "${INSTALL_APP}"
  xattr -cr "${INSTALL_APP}" 2>/dev/null || true
  codesign --force --deep --sign - "${INSTALL_APP}"
  codesign --verify --deep --strict "${INSTALL_APP}"

  LSREGISTER="/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister"
  if [ -x "${LSREGISTER}" ]; then
    "${LSREGISTER}" -u "$(pwd)/${BUNDLE_DIR}" 2>/dev/null || true
    "${LSREGISTER}" -f "${INSTALL_APP}"
  fi
  mdimport "${INSTALL_APP}" 2>/dev/null || true
  echo "Installed for Spotlight: ${INSTALL_APP}"
fi
