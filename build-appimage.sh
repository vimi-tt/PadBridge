#!/bin/bash
# PadBridge AppImage Builder
# Creates AppDir structure and generates AppImage from existing binary
# Requires: appimagetool

set -euo pipefail

PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BUILD_DIR="${PROJECT_ROOT}/build"
APPDIR="${BUILD_DIR}/PadBridge.AppDir"
BINARY_NAME="padbridge"
OUTPUT_NAME="PadBridge-x86_64.AppImage"

echo "=== PadBridge AppImage Builder ==="
echo "Project root: ${PROJECT_ROOT}"
echo "Build dir: ${BUILD_DIR}"

# Use existing binary (already built with wails)
EXISTING_BINARY="${BUILD_DIR}/bin/${BINARY_NAME}"
if [ ! -f "${EXISTING_BINARY}" ]; then
    echo "ERROR: Binary not found at ${EXISTING_BINARY}"
    echo "Run 'wails build -clean -ldflags=\"-s -w\"' first"
    exit 1
fi

# Clean AppDir only
rm -rf "${APPDIR}"
mkdir -p "${BUILD_DIR}"
mkdir -p "${APPDIR}/usr/bin"
mkdir -p "${APPDIR}/usr/share/applications"
mkdir -p "${APPDIR}/usr/share/icons/hicolor/256x256/apps"

# Step 1: Copy binary to AppDir
echo ""
echo "=== Step 1: Creating AppDir structure ==="
cp "${EXISTING_BINARY}" "${APPDIR}/usr/bin/${BINARY_NAME}"
chmod +x "${APPDIR}/usr/bin/${BINARY_NAME}"
echo "Binary copied: ${APPDIR}/usr/bin/${BINARY_NAME}"
ls -lh "${APPDIR}/usr/bin/${BINARY_NAME}"

# Step 2: Copy desktop file
cp "${PROJECT_ROOT}/padbridge.desktop" "${APPDIR}/usr/share/applications/padbridge.desktop"
cp "${PROJECT_ROOT}/padbridge.desktop" "${APPDIR}/padbridge.desktop"

# Step 3: Copy icon
cp "${PROJECT_ROOT}/padbridge.svg" "${APPDIR}/usr/share/icons/hicolor/256x256/apps/padbridge.svg"
cp "${PROJECT_ROOT}/padbridge.svg" "${APPDIR}/padbridge.svg"

# Step 4: Copy AppRun
cp "${PROJECT_ROOT}/AppRun" "${APPDIR}/AppRun"
chmod +x "${APPDIR}/AppRun"

# Step 5: Create AppImage
echo ""
echo "=== Step 2: Generating AppImage ==="

# Check if appimagetool is available
if ! command -v appimagetool &> /dev/null; then
    echo "appimagetool not found in PATH. Downloading..."
    APPIMAGETOOL_URL="https://github.com/AppImage/AppImageKit/releases/download/continuous/appimagetool-x86_64.AppImage"
    APPIMAGETOOL_PATH="${BUILD_DIR}/appimagetool.AppImage"
    wget -q -O "${APPIMAGETOOL_PATH}" "${APPIMAGETOOL_URL}"
    chmod +x "${APPIMAGETOOL_PATH}"
    APPIMAGETOOL="${APPIMAGETOOL_PATH}"
else
    APPIMAGETOOL="appimagetool"
fi

# Generate AppImage
export ARCH=x86_64
"${APPIMAGETOOL}" "${APPDIR}" "${BUILD_DIR}/${OUTPUT_NAME}"

if [ -f "${BUILD_DIR}/${OUTPUT_NAME}" ]; then
    chmod +x "${BUILD_DIR}/${OUTPUT_NAME}"
    echo ""
    echo "=== SUCCESS ==="
    echo "AppImage created: ${BUILD_DIR}/${OUTPUT_NAME}"
    ls -lh "${BUILD_DIR}/${OUTPUT_NAME}"
    echo ""
    echo "To test: ${BUILD_DIR}/${OUTPUT_NAME}"
else
    echo "ERROR: AppImage generation failed"
    exit 1
fi