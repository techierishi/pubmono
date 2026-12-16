package clipm

import (
	"bytes"
	"context"
	"fmt"
	"image/png"
	"sync"
	"sync/atomic"
	"time"

	"palclip/pkg/config"
	"palclip/pkg/util"

	"golang.design/x/clipboard"
)

const maxImageBytes = 8 * 1024 * 1024 // 8 MB cap per clipboard image

// ClipboardEventCallback is a function type for clipboard event notifications.
type ClipboardEventCallback func()

var (
	refreshCallback ClipboardEventCallback
	callbackMu      sync.RWMutex
	pausedFlag      atomic.Bool

	suppressMu    sync.Mutex
	suppressedKey string
	suppressUntil time.Time
)

func SetRefreshCallback(callback ClipboardEventCallback) {
	callbackMu.Lock()
	refreshCallback = callback
	callbackMu.Unlock()
}

func notifyRefresh() {
	callbackMu.RLock()
	cb := refreshCallback
	callbackMu.RUnlock()
	if cb != nil {
		cb()
	}
}

// SetPaused pauses or resumes recording new clipboard entries.
func SetPaused(paused bool) {
	pausedFlag.Store(paused)
}

// IsPaused reports whether clipboard recording is currently paused.
func IsPaused() bool {
	return pausedFlag.Load()
}

// SuppressNextHash skips the next watcher event for hash within a short window
// so self-initiated copies do not double-process.
func SuppressNextHash(hash string) {
	suppressMu.Lock()
	suppressedKey = hash
	suppressUntil = time.Now().Add(1500 * time.Millisecond)
	suppressMu.Unlock()
}

func isSuppressed(hash string) bool {
	suppressMu.Lock()
	defer suppressMu.Unlock()
	if suppressedKey == hash && time.Now().Before(suppressUntil) {
		suppressedKey = ""
		return true
	}
	return false
}

// Record watches system clipboard changes for text and images and persists them.
func Record(ctx context.Context) error {
	logger := util.GetLogInstance()
	logger.Info().Msg("Clipboard recording started...")

	if err := clipboard.Init(); err != nil {
		logger.Error().Err(err).Msg("Clipboard init failed")
		return err
	}

	textCh := clipboard.Watch(ctx, clipboard.FmtText)
	imgCh := clipboard.Watch(ctx, clipboard.FmtImage)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case data, ok := <-textCh:
			if !ok {
				textCh = nil
				if imgCh == nil {
					return nil
				}
				continue
			}
			handleTextClip(data)
		case data, ok := <-imgCh:
			if !ok {
				imgCh = nil
				if textCh == nil {
					return nil
				}
				continue
			}
			handleImageClip(data)
		}
	}
}

func handleTextClip(data []byte) {
	if IsPaused() || len(data) == 0 {
		return
	}
	copiedStr := string(data)
	hash := util.CalculateHash(copiedStr)
	if isSuppressed(hash) {
		return
	}

	clipDb := config.GetInstance()
	cm := ClipM{
		DB:     clipDb.DB,
		Logger: util.GetLogInstance(),
	}
	info := ClipInfo{
		Timestamp: util.UnixMilli(),
		Content:   copiedStr,
		Kind:      KindText,
	}
	if err := cm.Create(hash, info); err != nil {
		cm.logWarn("Failed to save text clip: %v", err)
		return
	}
	settings := clipDb.LoadSettings()
	_ = cm.EnforceLimit(settings.MaxHistory)

	preview := util.CleanStr(copiedStr).StandardizeSpaces().TruncateText(24).ReplaceNewLine()
	util.GetLogInstance().Info().Msg(string(preview) + " COPIED")
	notifyRefresh()
}

func handleImageClip(data []byte) {
	if IsPaused() || len(data) == 0 || len(data) > maxImageBytes {
		return
	}
	hash := util.CalculateBytesHash(data)
	if isSuppressed(hash) {
		return
	}

	w, h := 0, 0
	if cfg, err := png.DecodeConfig(bytes.NewReader(data)); err == nil {
		w, h = cfg.Width, cfg.Height
	}
	label := fmt.Sprintf("Image (%s)", util.FormatBytes(len(data)))
	if w > 0 && h > 0 {
		label = fmt.Sprintf("Image %d×%d (%s)", w, h, util.FormatBytes(len(data)))
	}

	clipDb := config.GetInstance()
	cm := ClipM{
		DB:     clipDb.DB,
		Logger: util.GetLogInstance(),
	}
	info := ClipInfo{
		Timestamp:   util.UnixMilli(),
		Content:     label,
		Kind:        KindImage,
		ImagePNG:    data,
		ImageWidth:  w,
		ImageHeight: h,
	}
	if err := cm.Create(hash, info); err != nil {
		cm.logWarn("Failed to save image clip: %v", err)
		return
	}
	settings := clipDb.LoadSettings()
	_ = cm.EnforceLimit(settings.MaxHistory)

	util.GetLogInstance().Info().Msg(label + " COPIED")
	notifyRefresh()
}
