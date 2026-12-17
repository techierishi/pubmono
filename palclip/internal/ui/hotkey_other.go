//go:build !windows && !darwin

package ui

import "palclip/pkg/config"

// startGlobalHotkey is a no-op on platforms without global hotkey support
// (e.g. Linux). The tray menu remains the way to toggle the window there.
func (a *App) startGlobalHotkey() {}

// reloadGlobalHotkey is a no-op on platforms without global hotkey support.
func (a *App) reloadGlobalHotkey(config.HotkeyPreset) {}
