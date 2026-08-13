#!/bin/bash
# GoDPI - macOS Double Click Launcher
cd "$(dirname "$0")"

ARCH=$(uname -m)
if [ "$ARCH" = "arm64" ]; then
    ./dist/godpi-darwin-arm64 "$@"
else
    ./dist/godpi-darwin-amd64 "$@"
fi
