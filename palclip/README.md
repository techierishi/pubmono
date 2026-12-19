# PalClip

Cross-platform clipboard manager built with Go and [Gio](https://gioui.org), inspired by [Maccy](https://maccy.app).

Open PalClip from anywhere with `Ctrl+Shift+Space` (or via the system tray icon), search instantaneously as you type, navigate with your keyboard, and paste or pin snippets without lifting your hands.

## Features

- **Cross-platform native GPU UI** powered by Gio (Linux Wayland/X11, macOS, Windows)
- **Maccy-style keyboard-first workflow**:
  - Auto-focused search bar with multi-token filtering
  - `↑` / `↓`, `PageUp` / `PageDown` to navigate history
  - `Enter` to copy selected item and close
  - `Ctrl+1`–`9` / `Alt+1`–`9` (`⌘1`–`9` on macOS) for instant top-9 copy
  - `Space` (when search is empty) or `Ctrl+O` / `Alt+V` to open full content & image preview
  - `Ctrl+P` / `Alt+P` to pin/unpin items to the top **PINNED** section
  - `Ctrl+S` / `Alt+S` to mark/unmask sensitive items as **Secret**
  - `Delete` / `Ctrl+Backspace` to remove an item
  - `Ctrl+,` / `Alt+,` to open Preferences
  - `Esc` to close modals, clear search, or hide the popup
- **Text & Image support**: Captures both UTF-8 text and PNG clipboard images
- **Secret mode**: Masks sensitive entries in the list and search results
- **System tray integration**: Quick show/hide, pause/resume recording, clear unpinned, and quit
- **Persistent storage**: History and preferences stored locally in BoltDB (`palcb.db`)
- **Dark & Light themes**, configurable history limits, and pause/resume capture

## Prerequisites

### Linux (Debian / Ubuntu)
```bash
sudo apt-get install libwayland-dev libxkbcommon-dev libxkbcommon-x11-dev libx11-xcb-dev libxcursor-dev libxfixes-dev libgl1-mesa-dev libegl1-mesa-dev
```
For Wayland-only builds without X11 dev headers:
```bash
go build -tags nox11
```

### macOS & Windows
Standard Go toolchain (and Xcode Command Line Tools on macOS).

## Development

### Build
```bash
go build
```

### Build scripts
Convenience scripts live in `scripts/`:

- **Linux**: `./scripts/build-linux.sh` builds `./palclip` and fetches missing dev deps locally (no sudo); add `--install` to also install the binary, icon, and `.desktop` entry.
- **macOS**: `./scripts/build-mac.sh` builds a `PalClip.app` bundle.

Optional rounded corners on Wayland (transparent surface via a custom EGL renderer):
```bash
PALCLIP_CUSTOM_RENDERER=1 ./palclip
```

### Run
```bash
./palclip
```

### Test
```bash
go test ./...
```

## Technologies Used

- **Go** — Backend and core logic
- **Gio (`gioui.org`)** — Cross-platform immediate-mode GPU GUI
- **BoltDB (`go.etcd.io/bbolt`)** — Embedded database for history & preferences
- **golang.design/x/clipboard** — Cross-platform clipboard monitoring (text & image)
- **golang.design/x/hotkey** — Global hotkey support (`Ctrl+Shift+Space`)
- **fyne.io/systray** — Cross-platform system tray integration
