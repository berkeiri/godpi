#!/usr/bin/env bash
set -e

# Multiplatform build script for GoDPI
export PATH="/opt/homebrew/bin:/usr/local/bin:$PATH"

DIST_DIR="dist"
mkdir -p "$DIST_DIR"

VERSION="1.0.0"
LDFLAGS="-s -w -X main.Version=${VERSION}"

echo "========================================="
echo " Building GoDPI (DPI Bypass Tool) v${VERSION}"
echo "========================================="

# 1. macOS ARM64 (Apple Silicon M1/M2/M3/M4)
echo "[+] Building macOS ARM64 (Apple Silicon)..."
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -ldflags="${LDFLAGS}" -o "${DIST_DIR}/godpi-darwin-arm64" .

# 2. macOS AMD64 (Intel)
echo "[+] Building macOS AMD64 (Intel)..."
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags="${LDFLAGS}" -o "${DIST_DIR}/godpi-darwin-amd64" .

# 3. Windows AMD64 (64-bit .exe)
echo "[+] Building Windows 64-bit (.exe)..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="${LDFLAGS}" -o "${DIST_DIR}/godpi-windows-amd64.exe" .

# 4. Linux AMD64 (64-bit)
echo "[+] Building Linux 64-bit..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="${LDFLAGS}" -o "${DIST_DIR}/godpi-linux-amd64" .

# 5. Build GoDPI.app bundle for macOS
echo "[+] Building GoDPI.app macOS Bundle..."
APP_DIR="${DIST_DIR}/GoDPI.app/Contents"
mkdir -p "${APP_DIR}/MacOS" "${APP_DIR}/Resources"

cat << 'EOF' > "${APP_DIR}/Info.plist"
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>CFBundleExecutable</key>
    <string>launcher</string>
    <key>CFBundleIdentifier</key>
    <string>com.godpi.bypass</string>
    <key>CFBundleName</key>
    <string>GoDPI</string>
    <key>CFBundlePackageType</key>
    <string>APPL</string>
    <key>CFBundleShortVersionString</key>
    <string>1.0.0</string>
    <key>CFBundleVersion</key>
    <string>1.0.0</string>
    <key>LSMinimumSystemVersion</key>
    <string>10.13</string>
    <key>NSHighResolutionCapable</key>
    <true/>
</dict>
</plist>
EOF

cat << 'EOF' > "${APP_DIR}/MacOS/launcher"
#!/bin/bash
DIR="$(cd "$(dirname "$0")" && pwd)"
ARCH=$(uname -m)

if [ "$ARCH" = "arm64" ]; then
    BIN="$DIR/godpi-darwin-arm64"
else
    BIN="$DIR/godpi-darwin-amd64"
fi

osascript <<EAS
tell application "Terminal"
    activate
    do script "echo -e '\\033]0;GoDPI - DPI Bypass\\007'; '$BIN'"
end tell
EAS
EOF

chmod +x "${APP_DIR}/MacOS/launcher"
cp "${DIST_DIR}/godpi-darwin-arm64" "${APP_DIR}/MacOS/"
cp "${DIST_DIR}/godpi-darwin-amd64" "${APP_DIR}/MacOS/"
chmod +x "${APP_DIR}/MacOS/godpi-darwin-arm64" "${APP_DIR}/MacOS/godpi-darwin-amd64"

# Clean up legacy good-* files if present
rm -f "${DIST_DIR}/good-*"
rm -rf "${DIST_DIR}/GOOD.app"

echo "========================================="
echo " All builds completed successfully in /${DIST_DIR}:"
ls -lh "${DIST_DIR}"
echo "========================================="
