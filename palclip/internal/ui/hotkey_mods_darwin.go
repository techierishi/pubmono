//go:build darwin

package ui

import "golang.design/x/hotkey"

// hotkeyAltModifier maps the logical "Alt" preset modifier to the macOS
// Option key.
func hotkeyAltModifier() hotkey.Modifier { return hotkey.ModOption }

// hotkeyMetaModifier maps the logical "Cmd" preset modifier to the macOS
// Command key.
func hotkeyMetaModifier() hotkey.Modifier { return hotkey.ModCmd }
