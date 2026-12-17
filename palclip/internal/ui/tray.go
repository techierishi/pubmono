package ui

import (
	"runtime"
	"sync"

	"fyne.io/systray"
)

type trayController struct {
	mu        sync.Mutex
	pauseItem *systray.MenuItem
}

func (a *App) startTray() {
	if len(a.iconPNG) == 0 {
		return
	}

	var pauseItem *systray.MenuItem
	start, _ := systray.RunWithExternalLoop(func() {
		if runtime.GOOS == "windows" {
			systray.SetIcon(pngToTrayICO(a.iconPNG))
		} else {
			systray.SetIcon(resizePNG(a.iconPNG, 64))
		}
		systray.SetTitle("")
		systray.SetTooltip("PalClip — Clipboard Manager")

		toggleItem := systray.AddMenuItem("Show / Hide PalClip", "Toggle clipboard popup")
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

	// start() (systray.nativeStart) must run on the main thread on macOS:
	// it creates an NSStatusItem, which instantiates an NSWindow that AppKit
	// only allows on the main thread. startTray is invoked synchronously from
	// StartBackground on the main goroutine, which systray's init() locks to
	// the OS main thread, so calling start() directly here is safe on every
	// platform (on Linux it connects to DBus, on Windows it spawns the
	// message pump).
	start()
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
	if item == nil {
		return
	}
	label := a.trayPauseLabel()
	// item.SetTitle marshals to the main thread and blocks the caller until
	// it completes. Called from the Gio frame loop (UpdateSettings) that
	// blocks frame submission and deadlocks, because the main thread is
	// waiting for that same frame. Run it on a detached goroutine instead.
	go item.SetTitle(label)
}
