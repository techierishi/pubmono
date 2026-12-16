package ui

import (
	"runtime"
	"sync"
	"time"

	"fyne.io/systray"
)

type trayController struct {
	mu        sync.Mutex
	pauseItem *systray.MenuItem
	endFn     func()
}

func (a *App) startTray() {
	if len(a.iconPNG) == 0 {
		return
	}

	var pauseItem *systray.MenuItem
	start, end := systray.RunWithExternalLoop(func() {
		if runtime.GOOS == "windows" {
			systray.SetIcon(pngToTrayICO(a.iconPNG))
		} else {
			systray.SetIcon(resizePNG(a.iconPNG, 64))
		}
		systray.SetTitle("")
		systray.SetTooltip("PalClip — Clipboard Manager (Ctrl+Shift+Space)")

		toggleItem := systray.AddMenuItem("Show / Hide PalClip", "Toggle clipboard popup (Ctrl+Shift+Space)")
		pauseItem = systray.AddMenuItem(a.trayPauseLabel(), "Pause or resume clipboard capture")
		a.tray.mu.Lock()
		a.tray.pauseItem = pauseItem
		a.tray.mu.Unlock()

		clearItem := systray.AddMenuItem("Clear Unpinned", "Remove all unpinned clipboard items")
		systray.AddSeparator()
		quitItem := systray.AddMenuItem("Quit PalClip", "Exit PalClip")

		go func() {
			for {
				select {
				case <-a.quitCh:
					return
				case <-toggleItem.ClickedCh:
					a.ToggleWindow()
				case <-pauseItem.ClickedCh:
					a.TogglePaused()
				case <-clearItem.ClickedCh:
					a.ClearUnpinned()
				case <-quitItem.ClickedCh:
					a.Quit()
					return
				}
			}
		}()
	}, func() {})

	a.tray.mu.Lock()
	a.tray.endFn = end
	a.tray.mu.Unlock()

	// Delay slightly so Gio's app.Main() initializes NSApplication on macOS before systray attaches.
	go func() {
		time.Sleep(250 * time.Millisecond)
		select {
		case <-a.quitCh:
			return
		default:
		}
		start()
	}()
}

func (a *App) trayPauseLabel() string {
	if a.getSettings().Paused {
		return "Resume Recording"
	}
	return "Pause Recording"
}

func (a *App) syncTrayPauseLabel() {
	a.tray.mu.Lock()
	item := a.tray.pauseItem
	a.tray.mu.Unlock()
	if item != nil {
		item.SetTitle(a.trayPauseLabel())
	}
}

func (a *App) stopTray() {
	a.tray.mu.Lock()
	end := a.tray.endFn
	a.tray.endFn = nil
	a.tray.mu.Unlock()
	if end != nil {
		end()
	}
}
