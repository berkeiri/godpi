#!/usr/bin/env bash
set -e

# Multiplatform build script for GoDPI Desktop (macOS & Windows GUI + CLI)
export PATH="$HOME/go/bin:/opt/homebrew/bin:/usr/local/bin:$PATH"

DIST_DIR="dist"
CLI_DIR="${DIST_DIR}/cli"
rm -rf "$DIST_DIR"
mkdir -p "$DIST_DIR" "$CLI_DIR"

VERSION="1.0.0"
LDFLAGS="-s -w -X main.Version=${VERSION}"

echo "=========================================================="
echo " Building GoDPI Native Desktop Applications v${VERSION}"
echo "=========================================================="

# 0. Regenerate icons
echo "[1/5] Generating multi-resolution platform icons..."
python3 scripts/generate_icons.py

# 1. Build Frontend
echo "[2/5] Compiling shadcn/ui Frontend Dashboard..."
(cd frontend && npm install && npm run build)

# 2. Build macOS Universal GUI Desktop App (.app)
echo "[3/5] Building macOS Native GUI App (Apple Silicon & Intel Universal)..."
wails build -platform darwin/universal -clean

cp -R "build/bin/GoDPI.app" "${DIST_DIR}/"
cp "build/darwin/icon.icns" "${DIST_DIR}/GoDPI.app/Contents/Resources/iconfile.icns" 2>/dev/null || true
cp "build/darwin/icon.icns" "${DIST_DIR}/GoDPI.app/Contents/Resources/icon.icns" 2>/dev/null || true

# Touch app bundle to refresh Finder icon cache
touch "${DIST_DIR}/GoDPI.app"

# Create a zip archive for easy Mac distribution
(cd "${DIST_DIR}" && zip -rq "GoDPI-macOS-Universal.zip" "GoDPI.app")
echo "      -> Created ${DIST_DIR}/GoDPI.app and ${DIST_DIR}/GoDPI-macOS-Universal.zip"

# 3. Build Windows 64-bit GUI Executable (.exe)
echo "[4/5] Building Windows 64-bit Native GUI App (.exe)..."
wails build -platform windows/amd64 -clean

cp "build/bin/godpi.exe" "${DIST_DIR}/GoDPI.exe"
echo "      -> Created ${DIST_DIR}/GoDPI.exe"

# 4. Build Standalone CLI Headless Binaries (placed cleanly in dist/cli)
echo "[5/5] Building Standalone CLI Binaries in ${CLI_DIR}..."
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -ldflags="${LDFLAGS}" -o "${CLI_DIR}/godpi-cli-darwin-arm64" .
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags="${LDFLAGS}" -o "${CLI_DIR}/godpi-cli-darwin-amd64" .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="${LDFLAGS}" -o "${CLI_DIR}/godpi-cli-windows-amd64.exe" .
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="${LDFLAGS}" -o "${CLI_DIR}/godpi-cli-linux-amd64" .

# Clean up obsolete root scripts if present
rm -f GoDPI.bat GoDPI.command

echo "=========================================================="
echo " All builds completed successfully in /${DIST_DIR}:"
ls -lh "${DIST_DIR}"
echo ""
echo " CLI binaries available in /${CLI_DIR}:"
ls -lh "${CLI_DIR}"
echo "=========================================================="
