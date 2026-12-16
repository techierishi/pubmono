#!/usr/bin/env bash
# Build PalClip as a macOS .app bundle so double-clicking launches it
# as a normal application instead of opening Terminal.
set -euo pipefail

APP_NAME="PalClip"
BUNDLE_ID="com.palclip.app"
VERSION="${PALCLIP_VERSION:-1.0.0}"
APP_DIR="${APP_NAME}.app"
CONTENTS_DIR="${APP_DIR}/Contents"
MACOS_DIR="${CONTENTS_DIR}/MacOS"
RESOURCES_DIR="${CONTENTS_DIR}/Resources"

cd "$(dirname "$0")"

# 1. Build the Go binary into the bundle.
echo "Building ${APP_NAME}..."
mkdir -p "${MACOS_DIR}"
go build -o "${MACOS_DIR}/${APP_NAME}" .

# 2. Generate an .icns icon from the app icon (best-effort, only on macOS).
mkdir -p "${RESOURCES_DIR}"
ICON_SRC=""
for cand in appicon.png appicon.jpg; do
  if [[ -f "$cand" ]]; then ICON_SRC="$cand"; break; fi
done
if [[ -n "${ICON_SRC}" ]] && command -v sips >/dev/null 2>&1 && command -v iconutil >/dev/null 2>&1; then
  echo "Generating icon from ${ICON_SRC}..."
  ICONSET="${RESOURCES_DIR}/AppIcon.iconset"
  mkdir -p "${ICONSET}"

  # Trim the white "safe padding" so the icon fills the full square. This
  # only affects the built .icns; the source file (appicon.png) is untouched.
  SRC_FOR_ICONSET="${ICON_SRC}"
  if command -v python3 >/dev/null 2>&1 && python3 -c "import PIL" >/dev/null 2>&1; then
    TRIMMED="${RESOURCES_DIR}/AppIcon-trimmed.png"
    python3 - "${ICON_SRC}" "${TRIMMED}" <<'PY'
import sys
from PIL import Image
src, out = sys.argv[1], sys.argv[2]
im = Image.open(src).convert('RGB')
w, h = im.size
px = im.load()
thr = 20
def is_bg(p):
    return abs(p[0]-255) <= thr and abs(p[1]-255) <= thr and abs(p[2]-255) <= thr
minx, miny, maxx, maxy = w, h, -1, -1
for y in range(h):
    for x in range(w):
        if not is_bg(px[x, y]):
            if x < minx: minx = x
            if x > maxx: maxx = x
            if y < miny: miny = y
            if y > maxy: maxy = y
if maxx < 0:
    minx, miny, maxx, maxy = 0, 0, w - 1, h - 1
im.crop((minx, miny, maxx + 1, maxy + 1)).resize((1024, 1024), Image.LANCZOS).save(out)
print(f"trimmed padding: {minx},{miny}..{maxx},{maxy} -> 1024x1024")
PY
    SRC_FOR_ICONSET="${TRIMMED}"
  fi

  sips -s format png -z 16 16     "${SRC_FOR_ICONSET}" --out "${ICONSET}/icon_16x16.png"       >/dev/null
  sips -s format png -z 32 32     "${SRC_FOR_ICONSET}" --out "${ICONSET}/icon_16x16@2x.png"    >/dev/null
  sips -s format png -z 32 32     "${SRC_FOR_ICONSET}" --out "${ICONSET}/icon_32x32.png"       >/dev/null
  sips -s format png -z 64 64     "${SRC_FOR_ICONSET}" --out "${ICONSET}/icon_32x32@2x.png"    >/dev/null
  sips -s format png -z 128 128   "${SRC_FOR_ICONSET}" --out "${ICONSET}/icon_128x128.png"     >/dev/null
  sips -s format png -z 256 256   "${SRC_FOR_ICONSET}" --out "${ICONSET}/icon_128x128@2x.png"  >/dev/null
  sips -s format png -z 256 256   "${SRC_FOR_ICONSET}" --out "${ICONSET}/icon_256x256.png"     >/dev/null
  sips -s format png -z 512 512   "${SRC_FOR_ICONSET}" --out "${ICONSET}/icon_256x256@2x.png"  >/dev/null
  sips -s format png -z 512 512   "${SRC_FOR_ICONSET}" --out "${ICONSET}/icon_512x512.png"     >/dev/null
  sips -s format png -z 1024 1024 "${SRC_FOR_ICONSET}" --out "${ICONSET}/icon_512x512@2x.png"  >/dev/null
  iconutil -c icns "${ICONSET}" -o "${RESOURCES_DIR}/AppIcon.icns"
  rm -rf "${ICONSET}" "${TRIMMED:-/nonexistent}"
  ICON_FILE="AppIcon.icns"
else
  echo "Skipping icon generation (sips/iconutil unavailable or no app icon found)."
  ICON_FILE=""
fi

# 3. Write Info.plist.
echo "Writing Info.plist..."
cat > "${CONTENTS_DIR}/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>CFBundleName</key>
    <string>${APP_NAME}</string>
    <key>CFBundleDisplayName</key>
    <string>${APP_NAME}</string>
    <key>CFBundleIdentifier</key>
    <string>${BUNDLE_ID}</string>
    <key>CFBundleExecutable</key>
    <string>${APP_NAME}</string>
    <key>CFBundlePackageType</key>
    <string>APPL</string>
    <key>CFBundleShortVersionString</key>
    <string>${VERSION}</string>
    <key>CFBundleVersion</key>
    <string>${VERSION}</string>
    <key>CFBundleInfoDictionaryVersion</key>
    <string>6.0</string>
    <key>LSMinimumSystemVersion</key>
    <string>11.0</string>
    <key>NSHighResolutionCapable</key>
    <true/>
PLIST

if [[ -n "${ICON_FILE}" ]]; then
  cat >> "${CONTENTS_DIR}/Info.plist" <<PLIST
    <key>CFBundleIconFile</key>
    <string>${ICON_FILE}</string>
PLIST
fi

cat >> "${CONTENTS_DIR}/Info.plist" <<PLIST
</dict>
</plist>
PLIST

echo "Done: ${APP_DIR}"
echo "Double-click ${APP_DIR} in Finder to launch PalClip."
