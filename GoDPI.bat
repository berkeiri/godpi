@echo off
title GoDPI - Cross-Platform DPI Bypass Tool
echo ===================================================
echo  Starting GoDPI (DPI Bypass)...
echo  Press Ctrl+C anytime to stop and restore network.
echo ===================================================
"%~dp0dist\godpi-windows-amd64.exe"
if %ERRORLEVEL% NEQ 0 (
    echo.
    echo An error occurred while running GoDPI.
    pause
)
