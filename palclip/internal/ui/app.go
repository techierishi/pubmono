package ui

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"palclip/pkg/clipm"
	"palclip/pkg/config"
	"palclip/pkg/util"

	"gioui.org/app"
	"gioui.org/io/system"
	"gioui.org/unit"
	"golang.design/x/clipboard"
	"golang.design/x/hotkey"
)

type displayEntry struct {
	isHeader    bool
	headerTitle string
	clipIdx     int
	shortcutNum int // 1..9 for first 9 items, 0 otherwise
}

// App coordinates clipboard history, persistence, hotkey, tray, and the Gio window.
type App struct {
	mu             sync.RWMutex
	cfg            *config.Config
	clipMgr        *clipm.ClipM
	settings       config.Settings
	clipData       []clipm.ClipInfo
	filteredData   []clipm.ClipInfo
	displayEntries []displayEntry
	searchQuery    string
	selectedIdx    int

	activeWin *app.Window
	winSeq    uint64
	icons     IconSet
	iconPNG   []byte

	refreshCh chan struct{}
	quitCh    chan struct{}
	quitOnce  sync.Once
	cancelCtx context.CancelFunc

	toastMsg   string
	toastUntil time.Time

	hotkeyStatus string
	tray         trayController
}

func NewApp(cfg *config.Config, iconPNG []byte, cancelCtx context.CancelFunc) *App {
	settings := cfg.LoadSettings()
	clipm.SetPaused(settings.Paused)

	a := &App{
		cfg: cfg,
		clipMgr: &clipm.ClipM{
			DB:     cfg.DB,
			Logger: util.GetLogInstance(),
		},
		settings:     settings,
		icons:        newIconSet(),
		iconPNG:      iconPNG,
		refreshCh:    make(chan struct{}, 4),
		quitCh:       make(chan struct{}),
		cancelCtx:    cancelCtx,
		hotkeyStatus: "Ctrl+Shift+Space",
	}

	clipm.SetRefreshCallback(func() {
		a.TriggerRefresh()
	})
	a.ReloadData()
	return a
}

// StartBackground launches the refresh listener, global hotkey, and system tray.
func (a *App) StartBackground() {
	go a.refreshLoop()
	go a.registerHotkeyLoop()
	a.startTray()
}

// TriggerRefresh requests an asynchronous reload from BoltDB.
func (a *App) TriggerRefresh() {
	select {
	case a.refreshCh <- struct{}{}:
	default:
	}
}

func (a *App) refreshLoop() {
	for {
		select {
		case <-a.quitCh:
			return
		case <-a.refreshCh:
			a.ReloadData()
			a.invalidateWindow()
		}
	}
}

// ReloadData reads all clipboard items from BoltDB, sorts pinned-first, and re-applies the active filter.
func (a *App) ReloadData() {
	list, err := a.clipMgr.ReadAll()
	if err != nil {
		util.GetLogInstance().Error().Err(err).Msg("Failed to read clipboard history")
		return
	}
	items := *list
	a.clipMgr.SortByPinnedAndTimestamp(items)

	a.mu.Lock()
	a.clipData = items
	a.rebuildFilteredLocked()
	a.mu.Unlock()
}

// SetSearchQuery updates the filter query and recomputes visible entries.
func (a *App) SetSearchQuery(q string) {
	a.mu.Lock()
	if a.searchQuery == q {
		a.mu.Unlock()
		return
	}
	a.searchQuery = q
	a.selectedIdx = 0
	a.rebuildFilteredLocked()
	a.mu.Unlock()
}

func (a *App) rebuildFilteredLocked() {
	filtered := FilterClips(a.clipData, a.searchQuery)
	a.filteredData = filtered
	a.displayEntries = BuildDisplayEntries(filtered)
	a.selectedIdx = ClampSelection(a.selectedIdx, len(a.filteredData))
}

// FilterClips filters items by case-insensitive multi-token substring match.
// Space-separated tokens must all appear in the content (or "image" for images).
func FilterClips(items []clipm.ClipInfo, query string) []clipm.ClipInfo {
	q := strings.TrimSpace(strings.ToLower(query))
	if q == "" {
		out := make([]clipm.ClipInfo, len(items))
		copy(out, items)
		return out
	}
	tokens := strings.Fields(q)
	filtered := make([]clipm.ClipInfo, 0, len(items))
	for _, item := range items {
		if item.IsSecret {
			// Do not leak secret text in search results unless searching specifically for "secret" or "hidden".
			if matchTokens("secret hidden", tokens) {
				filtered = append(filtered, item)
			}
			continue
		}
		haystack := strings.ToLower(item.Content)
		if item.EffectiveKind() == clipm.KindImage {
			haystack += " image png"
		}
		if matchTokens(haystack, tokens) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func matchTokens(haystack string, tokens []string) bool {
	for _, tok := range tokens {
		if !strings.Contains(haystack, tok) {
			return false
		}
	}
	return true
}

// BuildDisplayEntries groups filtered items into PINNED and HISTORY sections and assigns 1..9 quick shortcuts.
func BuildDisplayEntries(filtered []clipm.ClipInfo) []displayEntry {
	if len(filtered) == 0 {
		return nil
	}
	entries := make([]displayEntry, 0, len(filtered)+2)
	hasPinned := false
	hasUnpinned := false
	for _, c := range filtered {
		if c.IsPinned {
			hasPinned = true
		} else {
			hasUnpinned = true
		}
	}

	pinnedHeaderAdded := false
	historyHeaderAdded := false
	shortcut := 1

	for idx, c := range filtered {
		if c.IsPinned {
			if hasPinned && !pinnedHeaderAdded {
				entries = append(entries, displayEntry{isHeader: true, headerTitle: "PINNED", clipIdx: -1})
				pinnedHeaderAdded = true
			}
		} else {
			if hasUnpinned && !historyHeaderAdded {
				entries = append(entries, displayEntry{isHeader: true, headerTitle: "HISTORY", clipIdx: -1})
				historyHeaderAdded = true
			}
		}
		num := 0
		if shortcut <= 9 {
			num = shortcut
			shortcut++
		}
		entries = append(entries, displayEntry{
			clipIdx:     idx,
			shortcutNum: num,
		})
	}
	return entries
}

// ClampSelection keeps index within [0, count-1], or 0 when empty.
func ClampSelection(idx, count int) int {
	if count <= 0 {
		return 0
	}
	if idx < 0 {
		return 0
	}
	if idx >= count {
		return count - 1
	}
	return idx
}

func (a *App) MoveSelection(delta int) int {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.filteredData) == 0 {
		a.selectedIdx = 0
		return 0
	}
	next := a.selectedIdx + delta
	if next < 0 {
		next = 0
	} else if next >= len(a.filteredData) {
		next = len(a.filteredData) - 1
	}
	a.selectedIdx = next
	return a.entryIndexForClipLocked(next)
}

func (a *App) SetSelection(idx int) int {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.selectedIdx = ClampSelection(idx, len(a.filteredData))
	return a.entryIndexForClipLocked(a.selectedIdx)
}

func (a *App) entryIndexForClipLocked(clipIdx int) int {
	for i, e := range a.displayEntries {
		if !e.isHeader && e.clipIdx == clipIdx {
			return i
		}
	}
	return 0
}

func (a *App) selectedClip() (clipm.ClipInfo, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.selectedIdx < 0 || a.selectedIdx >= len(a.filteredData) {
		return clipm.ClipInfo{}, false
	}
	return a.filteredData[a.selectedIdx], true
}

func (a *App) clipAt(idx int) (clipm.ClipInfo, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if idx < 0 || idx >= len(a.filteredData) {
		return clipm.ClipInfo{}, false
	}
	return a.filteredData[idx], true
}

// CopyClip writes the clip back to the system clipboard and bumps its timestamp.
func (a *App) CopyClip(clip clipm.ClipInfo, allowSecret bool) bool {
	if clip.IsSecret && !allowSecret {
		a.setToast("Secret item — unlock or preview to copy")
		return false
	}

	clipm.SuppressNextHash(clip.Hash)
	if clip.EffectiveKind() == clipm.KindImage && len(clip.ImagePNG) > 0 {
		clipboard.Write(clipboard.FmtImage, clip.ImagePNG)
	} else {
		clipboard.Write(clipboard.FmtText, []byte(clip.Content))
	}

	_ = a.clipMgr.TouchTimestamp(clip.Hash, util.UnixMilli())
	a.ReloadData()
	a.setToast("Copied to clipboard")

	if a.getSettings().CloseOnCopy {
		a.HideWindow()
	} else {
		a.invalidateWindow()
	}
	return true
}

func (a *App) TogglePin(hash string) {
	if err := a.clipMgr.TogglePin(hash); err != nil {
		util.GetLogInstance().Error().Err(err).Msg("TogglePin failed")
		return
	}
	a.ReloadData()
	if item, err := a.clipMgr.Read(hash); err == nil && item.IsPinned {
		a.setToast("Pinned to top")
	} else {
		a.setToast("Unpinned")
	}
	a.invalidateWindow()
}

func (a *App) ToggleSecret(hash string) {
	if err := a.clipMgr.MarkSecret(hash); err != nil {
		util.GetLogInstance().Error().Err(err).Msg("MarkSecret failed")
		return
	}
	a.ReloadData()
	if item, err := a.clipMgr.Read(hash); err == nil && item.IsSecret {
		a.setToast("Marked as secret")
	} else {
		a.setToast("Unmasked secret")
	}
	a.invalidateWindow()
}

func (a *App) DeleteClip(hash string) {
	if err := a.clipMgr.Delete(hash); err != nil {
		util.GetLogInstance().Error().Err(err).Msg("Delete failed")
		return
	}
	a.ReloadData()
	a.setToast("Removed item")
	a.invalidateWindow()
}

func (a *App) ClearUnpinned() {
	if err := a.clipMgr.ClearUnpinned(); err != nil {
		util.GetLogInstance().Error().Err(err).Msg("ClearUnpinned failed")
		return
	}
	a.ReloadData()
	a.setToast("Cleared unpinned history")
	a.invalidateWindow()
}

func (a *App) ClearAll() {
	if err := a.clipMgr.DeleteBucket(); err != nil {
		util.GetLogInstance().Error().Err(err).Msg("ClearAll failed")
		return
	}
	a.ReloadData()
	a.setToast("Cleared all history")
	a.invalidateWindow()
}

func (a *App) TogglePaused() {
	a.mu.Lock()
	s := a.settings
	s.Paused = !s.Paused
	a.settings = s
	a.mu.Unlock()

	clipm.SetPaused(s.Paused)
	_ = a.cfg.SaveSettings(s)
	a.syncTrayPauseLabel()
	if s.Paused {
		a.setToast("Clipboard recording paused")
	} else {
		a.setToast("Clipboard recording resumed")
	}
	a.invalidateWindow()
}

func (a *App) UpdateSettings(s config.Settings) {
	a.mu.Lock()
	a.settings = s
	a.mu.Unlock()

	clipm.SetPaused(s.Paused)
	if err := a.cfg.SaveSettings(s); err != nil {
		util.GetLogInstance().Error().Err(err).Msg("SaveSettings failed")
	}
	if s.MaxHistory > 0 {
		_ = a.clipMgr.EnforceLimit(s.MaxHistory)
		a.ReloadData()
	}
	a.syncTrayPauseLabel()
	a.invalidateWindow()
}

func (a *App) getSettings() config.Settings {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.settings
}

func (a *App) setToast(msg string) {
	a.mu.Lock()
	a.toastMsg = msg
	a.toastUntil = time.Now().Add(1800 * time.Millisecond)
	a.mu.Unlock()
	a.invalidateWindow()

	go func() {
		time.Sleep(1850 * time.Millisecond)
		a.invalidateWindow()
	}()
}

func (a *App) currentToast() string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.toastMsg == "" || time.Now().After(a.toastUntil) {
		return ""
	}
	return a.toastMsg
}

func (a *App) ShowWindow() {
	a.mu.Lock()
	w := a.activeWin
	if w != nil {
		a.mu.Unlock()
		w.Perform(system.ActionRaise)
		w.Invalidate()
		return
	}
	a.winSeq++
	seq := a.winSeq
	if a.settings.ClearSearchOnOpen {
		a.searchQuery = ""
		a.selectedIdx = 0
		a.rebuildFilteredLocked()
	}
	a.mu.Unlock()

	go a.runWindow(seq)
}

func (a *App) HideWindow() {
	a.mu.RLock()
	w := a.activeWin
	a.mu.RUnlock()
	if w != nil {
		w.Perform(system.ActionClose)
	}
}

func (a *App) ToggleWindow() {
	a.mu.RLock()
	hasWin := a.activeWin != nil
	a.mu.RUnlock()
	if hasWin {
		a.HideWindow()
	} else {
		a.ShowWindow()
	}
}

func (a *App) invalidateWindow() {
	a.mu.RLock()
	w := a.activeWin
	a.mu.RUnlock()
	if w != nil {
		w.Invalidate()
	}
}

// Quit stops background services and exits the process cleanly.
func (a *App) Quit() {
	a.quitOnce.Do(func() {
		close(a.quitCh)
		if a.cancelCtx != nil {
			a.cancelCtx()
		}
		// Intentionally do NOT call systray's Quit() (via stopTray) or hide
		// the window here. On macOS, systray.Quit() invokes [NSApp terminate:]
		// on the main thread and waits for it; termination closes the Gio
		// window, which waits for this goroutine (the window event loop) to
		// drain the closing event — but this goroutine is blocked waiting for
		// terminate to return. That's a deadlock. os.Exit tears the process
		// (and the tray icon/window) down immediately instead.
		if a.cfg != nil && a.cfg.DB != nil {
			_ = a.cfg.DB.Close()
		}
		os.Exit(0)
	})
}

func (a *App) registerHotkeyLoop() {
	defer func() {
		if r := recover(); r != nil {
			a.setHotkeyStatus(fmt.Sprintf("Unavailable (%v)", r))
		}
	}()

	hk := hotkey.New([]hotkey.Modifier{hotkey.ModCtrl, hotkey.ModShift}, hotkey.KeySpace)
	if err := hk.Register(); err != nil {
		util.GetLogInstance().Warn().Err(err).Msg("Global hotkey registration failed")
		a.setHotkeyStatus("Unavailable on this display server")
		return
	}
	defer func() { _ = hk.Unregister() }()

	a.setHotkeyStatus("Ctrl+Shift+Space")
	util.GetLogInstance().Info().Msg("Global hotkey Ctrl+Shift+Space registered")

	for {
		select {
		case <-a.quitCh:
			return
		case <-hk.Keydown():
		case <-hk.Keyup():
			a.ToggleWindow()
			a.TriggerRefresh()
		}
	}
}

func (a *App) setHotkeyStatus(status string) {
	a.mu.Lock()
	a.hotkeyStatus = status
	a.mu.Unlock()
}

func (a *App) getHotkeyStatus() string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.hotkeyStatus
}

func newWindowInstance() *app.Window {
	w := new(app.Window)
	opts := []app.Option{
		app.Title("PalClip"),
		app.Size(unit.Dp(480), unit.Dp(580)),
		app.MinSize(unit.Dp(380), unit.Dp(400)),
		app.Decorated(false),
		app.TopMost(true),
	}
	opts = append(opts, platformWindowOptions()...)
	w.Option(opts...)
	return w
}
