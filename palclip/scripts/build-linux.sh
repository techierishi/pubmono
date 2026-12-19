#!/usr/bin/env bash
# Build PalClip on Linux without root, optionally installing it as a
# desktop application.
#
#   ./scripts/build-linux.sh            # build ./palclip (run from repo root)
#   ./scripts/build-linux.sh --install  # build + install binary, icon, .desktop entry
#
# Run from the repository root: the build operates on the current working
# directory (where go.mod, appicon.png, and the output binary live).
#
# Gio needs X11/Wayland dev packages. If the system ones are complete they
# are used directly; otherwise the missing ones are fetched into a local
# prefix (~/.cache/palclip-build-deps) and built against — no sudo needed.
set -euo pipefail

INSTALL=0
for arg in "$@"; do
  case "$arg" in
    --install|-i) INSTALL=1 ;;
    *) echo "Usage: $0 [--install]" >&2; exit 1 ;;
  esac
done

DEPS="$HOME/.cache/palclip-build-deps"
LIBDIR="$DEPS/root/usr/lib/x86_64-linux-gnu"

# --- 1. Resolve build dependencies -----------------------------------------

# System dev packages that satisfy Gio's pkg-config requirements.
REQUIRED=(egl wayland-egl wayland-client wayland-cursor x11 xkbcommon xkbcommon-x11 x11-xcb xcursor xfixes xcb-xkb)

missing=()
for p in "${REQUIRED[@]}"; do
  pkg-config --exists "$p" || missing+=("$p")
done

if [ ${#missing[@]} -eq 0 ]; then
  echo "All system dev packages present; building directly."
else
  echo "Missing pkg-config modules: ${missing[*]}"

  # Map pkg-config names to Ubuntu dev packages.
  declare -A PKGS=(
    [xkbcommon-x11]=libxkbcommon-x11-dev
    [x11-xcb]=libx11-xcb-dev
    [xcb-xkb]=libxcb-xkb-dev
    [xcursor]=libxcursor-dev
    [xfixes]=libxfixes-dev
    [xkbcommon]=libxkbcommon-dev
    [x11]=libx11-dev
    [egl]=libegl1-mesa-dev
    [wayland-egl]=libwayland-dev
    [wayland-client]=libwayland-dev
    [wayland-cursor]=libwayland-dev
  )

  mkdir -p "$DEPS/root"
  pushd "$DEPS" >/dev/null
  for p in "${missing[@]}"; do
    pkg="${PKGS[$p]:-}"
    [ -n "$pkg" ] || { echo "No package mapping for '$p'; install it manually." >&2; exit 1; }
    if ! ls "${pkg}"_*.deb >/dev/null 2>&1; then
      apt-get download "$pkg"
    fi
    dpkg-deb -x "${pkg}"_*.deb root
  done
  popd >/dev/null

  # Point extracted .pc files at the local prefix.
  find "$DEPS/root" -name '*.pc' | while read -r pc; do
    sed -i "s|^prefix=/usr$|prefix=$DEPS/root/usr|" "$pc"
  done

  # Ensure linker symlinks resolve to installed system runtime libs.
  for lib in libX11-xcb libxkbcommon-x11 libxcb-xkb; do
    target="$LIBDIR/$lib.so"
    if [ ! -e "$target" ]; then
      runtime=$(ls /usr/lib/x86_64-linux-gnu/"$lib".so.* 2>/dev/null | head -1 || true)
      [ -n "$runtime" ] || { echo "Runtime library for $lib not found; install it." >&2; exit 1; }
      ln -sf "$runtime" "$target"
    fi
  done

  export PKG_CONFIG_PATH="$LIBDIR/pkgconfig${PKG_CONFIG_PATH:+:$PKG_CONFIG_PATH}"
fi

# --- 2. Build ---------------------------------------------------------------

# Pin app.ID so the Wayland app_id / X11 WM_CLASS always match the
# .desktop entry (StartupWMClass=palclip), even if the binary is renamed.
go build -ldflags "-X 'gioui.org/app.ID=palclip'" -o palclip .
echo "Built: ./palclip"

# --- 3. Optional install ----------------------------------------------------

if [ "$INSTALL" -eq 1 ]; then
  BIN_DIR="$HOME/.local/bin"
  APPS_DIR="$HOME/.local/share/applications"
  ICON_BASE="$HOME/.local/share/icons/hicolor"

  mkdir -p "$BIN_DIR"
  install -m 0755 palclip "$BIN_DIR/palclip"

  # GTK/GNOME only scans icon theme directories that contain an index.theme.
  if [ ! -f "$ICON_BASE/index.theme" ] && [ -f /usr/share/icons/hicolor/index.theme ]; then
    install -m 0644 /usr/share/icons/hicolor/index.theme "$ICON_BASE/index.theme"
  fi

  # Install standard icon sizes (256/128/48), resized with a tiny Go helper
  # (golang.org/x/image is already a module dependency — no ImageMagick needed).
  for size in 256 128 48; do
    mkdir -p "$ICON_BASE/${size}x${size}/apps"
  done
  ICON_TOOL=$(mktemp /tmp/palclip-icon-XXXXXX.go)
  cat > "$ICON_TOOL" <<'GOEOF'
package main

import (
	"image"
	"image/png"
	"os"
	"strconv"

	"golang.org/x/image/draw"
)

func main() {
	src, err := os.Open(os.Args[1])
	if err != nil { panic(err) }
	defer src.Close()
	img, err := png.Decode(src)
	if err != nil { panic(err) }
	for i := 2; i+1 < len(os.Args); i += 2 {
		size, err := strconv.Atoi(os.Args[i])
		if err != nil { panic(err) }
		dst := image.NewRGBA(image.Rect(0, 0, size, size))
		draw.CatmullRom.Scale(dst, dst.Bounds(), img, img.Bounds(), draw.Over, nil)
		out, err := os.Create(os.Args[i+1])
		if err != nil { panic(err) }
		if err := png.Encode(out, dst); err != nil { panic(err) }
		out.Close()
	}
}
GOEOF
  go run "$ICON_TOOL" appicon.png \
    256 "$ICON_BASE/256x256/apps/palclip.png" \
    128 "$ICON_BASE/128x128/apps/palclip.png" \
    48 "$ICON_BASE/48x48/apps/palclip.png"
  rm -f "$ICON_TOOL"

  # Desktop entry: makes the icon appear in the app menu / dock / taskbar.
  mkdir -p "$APPS_DIR"
  cat > "$APPS_DIR/palclip.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=PalClip
GenericName=Clipboard Manager
Comment=Clipboard history manager
Exec=$BIN_DIR/palclip
Icon=palclip
Terminal=false
Categories=Utility;
Keywords=clipboard;copy;paste;history;
StartupWMClass=palclip
StartupNotify=true
EOF

  # Refresh desktop/icon caches (best effort).
  command -v update-desktop-database >/dev/null 2>&1 && update-desktop-database "$APPS_DIR" >/dev/null 2>&1 || true
  command -v gtk-update-icon-cache >/dev/null 2>&1 && gtk-update-icon-cache -f -t "$ICON_BASE" >/dev/null 2>&1 || true

  echo "Installed:"
  echo "  $BIN_DIR/palclip"
  echo "  $APPS_DIR/palclip.desktop"
  echo "  $ICON_BASE/256x256/apps/palclip.png"
fi
