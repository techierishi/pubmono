//go:build windows || darwin

package ui

import (
	"sync"

	"palclip/pkg/config"
	"palclip/pkg/util"

	"golang.design/x/hotkey"
)

// globalHotkeyManager keeps the single active global hotkey and the channels
// used to terminate its listener goroutine when the preset changes.
type globalHotkeyManager struct {
	mu   sync.Mutex
	hk   *hotkey.Hotkey
	stop chan struct{}
	done chan struct{}
}

var hotkeyMgr globalHotkeyManager

// hotkeyRequests serializes global hotkey preset changes. A single worker
// goroutine drains it, so register/unregister operations never overlap and —
// crucially — never run on the Gio client goroutine. Register/Unregister
// internally dispatch_sync to the main thread; running them from a detached
// goroutine keeps the frame loop free to submit frames, which is what lets
// that dispatch_sync complete instead of deadlocking.
var (
	hotkeyWorkerOnce sync.Once
	hotkeyRequests   chan config.HotkeyPreset
)

// startGlobalHotkey registers the configured global hotkey at startup. It is
// best-effort: on macOS the hotkey is delivered through a CGEventTap, which
// requires Accessibility (Input Monitoring) permission, so Register returns an
// error when that permission has not been granted. The app keeps running and
// the tray menu still toggles the window.
func (a *App) startGlobalHotkey() {
	a.reloadGlobalHotkey(a.getSettings().Hotkey)
}

// reloadGlobalHotkey queues a request to switch the global hotkey to the given
// preset. It returns immediately; the actual (un)registration happens on a
// dedicated worker goroutine.
func (a *App) reloadGlobalHotkey(preset config.HotkeyPreset) {
	hotkeyWorkerOnce.Do(func() {
		hotkeyRequests = make(chan config.HotkeyPreset, 1)
		go a.hotkeyWorker()
	})

	// Coalesce: only the latest pending preset matters.
	select {
	case hotkeyRequests <- preset:
	default:
		select {
		case <-hotkeyRequests:
		default:
		}
		hotkeyRequests <- preset
	}
}

func (a *App) hotkeyWorker() {
	for preset := range hotkeyRequests {
		a.applyHotkeyPreset(preset)
	}
}

func (a *App) applyHotkeyPreset(preset config.HotkeyPreset) {
	// Detach the previous hotkey and stop its listener before touching the
	// event tap, so the listener never observes a closed keydown channel.
	hotkeyMgr.mu.Lock()
	old := hotkeyMgr.hk
	oldStop := hotkeyMgr.stop
	oldDone := hotkeyMgr.done
	hotkeyMgr.hk = nil
	hotkeyMgr.stop = nil
	hotkeyMgr.done = nil
	hotkeyMgr.mu.Unlock()

	if oldStop != nil {
		close(oldStop)
		<-oldDone
	}
	if old != nil {
		_ = old.Unregister()
	}

	if preset == config.HotkeyNone {
		util.GetLogInstance().Info().Msg("Global hotkey disabled")
		return
	}

	mods, key, ok := hotkeyForPreset(preset)
	if !ok {
		mods, key, _ = hotkeyForPreset(config.HotkeyCtrlShiftSpace)
	}

	hk := hotkey.New(mods, key)
	if err := hk.Register(); err != nil {
		util.GetLogInstance().Warn().Err(err).
			Msg("Failed to register global hotkey (grant Accessibility/Input Monitoring permission on macOS)")
		return
	}

	stop := make(chan struct{})
	done := make(chan struct{})
	hotkeyMgr.mu.Lock()
	hotkeyMgr.hk = hk
	hotkeyMgr.stop = stop
	hotkeyMgr.done = done
	hotkeyMgr.mu.Unlock()

	go func() {
		defer close(done)
		for {
			select {
			case <-stop:
				return
			case <-hk.Keydown():
				a.ToggleWindow()
			}
		}
	}()

	util.GetLogInstance().Info().Msg("Global hotkey registered: " + hk.String())
}

// hotkeyForPreset maps a predefined hotkey preset to the platform-specific
// modifier/key combination used by golang.design/x/hotkey.
func hotkeyForPreset(preset config.HotkeyPreset) ([]hotkey.Modifier, hotkey.Key, bool) {
	switch preset {
	case config.HotkeyCtrlShiftSpace:
		return []hotkey.Modifier{hotkey.ModCtrl, hotkey.ModShift}, hotkey.KeySpace, true
	case config.HotkeyCtrlShiftV:
		return []hotkey.Modifier{hotkey.ModCtrl, hotkey.ModShift}, hotkey.KeyV, true
	case config.HotkeyAltSpace:
		return []hotkey.Modifier{hotkeyAltModifier()}, hotkey.KeySpace, true
	case config.HotkeyCmdShiftSpace:
		return []hotkey.Modifier{hotkeyMetaModifier(), hotkey.ModShift}, hotkey.KeySpace, true
	default:
		return nil, 0, false
	}
}
