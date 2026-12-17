//go:build windows

package ui

import "golang.design/x/hotkey"

// hotkeyAltModifier maps the logical "Alt" preset modifier to the Windows
// Alt key.
func hotkeyAltModifier() hotkey.Modifier { return hotkey.ModAlt }

// hotkeyMetaModifier maps the logical "Cmd" preset modifier to the Windows
// key.
func hotkeyMetaModifier() hotkey.Modifier { return hotkey.ModWin }
