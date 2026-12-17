package config

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/pkg/errors"
	bolt "go.etcd.io/bbolt"
)

var (
	ClipBucket     = []byte("Clipboard")
	SettingsBucket = []byte("Settings")
	settingsKey    = []byte("preferences")
)

// ThemeMode defines the UI appearance.
type ThemeMode string

const (
	ThemeDark  ThemeMode = "dark"
	ThemeLight ThemeMode = "light"
)

// HotkeyPreset identifies one of the predefined global hotkey combinations.
// Only a fixed set of presets is supported so users cannot bind arbitrary keys.
type HotkeyPreset string

const (
	HotkeyCtrlShiftSpace HotkeyPreset = "ctrl_shift_space"
	HotkeyCtrlShiftV     HotkeyPreset = "ctrl_shift_v"
	HotkeyAltSpace       HotkeyPreset = "alt_space"
	HotkeyCmdShiftSpace  HotkeyPreset = "cmd_shift_space"
	HotkeyNone           HotkeyPreset = "none"
)

// HotkeyPresetOptions returns the predefined global hotkey presets in
// display order.
func HotkeyPresetOptions() []HotkeyPreset {
	return []HotkeyPreset{
		HotkeyCtrlShiftSpace,
		HotkeyCtrlShiftV,
		HotkeyAltSpace,
		HotkeyCmdShiftSpace,
		HotkeyNone,
	}
}

// Label returns a human-readable, platform-aware label for the preset.
func (p HotkeyPreset) Label() string {
	switch p {
	case HotkeyCtrlShiftSpace:
		return "Ctrl+Shift+Space"
	case HotkeyCtrlShiftV:
		return "Ctrl+Shift+V"
	case HotkeyAltSpace:
		if runtime.GOOS == "darwin" {
			return "Option+Space"
		}
		return "Alt+Space"
	case HotkeyCmdShiftSpace:
		if runtime.GOOS == "darwin" {
			return "Cmd+Shift+Space"
		}
		return "Win+Shift+Space"
	case HotkeyNone:
		return "Disabled"
	default:
		return string(p)
	}
}

func (p HotkeyPreset) valid() bool {
	switch p {
	case HotkeyCtrlShiftSpace, HotkeyCtrlShiftV, HotkeyAltSpace, HotkeyCmdShiftSpace, HotkeyNone:
		return true
	}
	return false
}

// Settings stores user-configurable preferences persisted in BoltDB.
type Settings struct {
	MaxHistory        int          `json:"max_history"` // 0 means unlimited
	Theme             ThemeMode    `json:"theme"`
	Hotkey            HotkeyPreset `json:"hotkey"`
	CloseOnCopy       bool         `json:"close_on_copy"`
	ShowPreviewStrip  bool         `json:"show_preview_strip"`
	ShowShortcuts     bool         `json:"show_shortcuts"`
	ShowTimestamps    bool         `json:"show_timestamps"`
	ClearSearchOnOpen bool         `json:"clear_search_on_open"`
	Paused            bool         `json:"paused"`
}

// DefaultSettings returns Maccy-inspired sensible defaults.
func DefaultSettings() Settings {
	return Settings{
		MaxHistory:        200,
		Theme:             ThemeDark,
		Hotkey:            HotkeyCtrlShiftSpace,
		CloseOnCopy:       true,
		ShowPreviewStrip:  true,
		ShowShortcuts:     true,
		ShowTimestamps:    true,
		ClearSearchOnOpen: true,
		Paused:            false,
	}
}

type Config struct {
	DB *bolt.DB
}

var (
	instance *Config
	once     sync.Once
)

func GetInstance() *Config {
	once.Do(func() {
		instance = &Config{}
		dir, err := GetDefaultConfigDir()
		if err != nil {
			log.Fatal(errors.Wrap(err, "Failed to get the default config directory"))
		}

		db, err := bolt.Open(path.Join(dir, "palcb.db"), 0600, &bolt.Options{Timeout: 1 * time.Second})
		if err != nil {
			log.Fatal("DB Open", err)
		}
		err = db.Update(func(tx *bolt.Tx) error {
			if _, err := tx.CreateBucketIfNotExists(ClipBucket); err != nil {
				return err
			}
			if _, err := tx.CreateBucketIfNotExists(SettingsBucket); err != nil {
				return err
			}
			return nil
		})
		if err != nil {
			log.Fatal("DB Update", err)
		}

		instance.DB = db
	})
	return instance
}

// LoadSettings reads persisted preferences or returns defaults if not yet saved.
func (c *Config) LoadSettings() Settings {
	s := DefaultSettings()
	if c == nil || c.DB == nil {
		return s
	}
	_ = c.DB.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(SettingsBucket)
		if b == nil {
			return nil
		}
		raw := b.Get(settingsKey)
		if len(raw) == 0 {
			return nil
		}
		var loaded Settings
		if err := json.Unmarshal(raw, &loaded); err == nil {
			if loaded.Theme != ThemeDark && loaded.Theme != ThemeLight {
				loaded.Theme = ThemeDark
			}
			if loaded.MaxHistory < 0 {
				loaded.MaxHistory = 200
			}
			if !loaded.Hotkey.valid() {
				loaded.Hotkey = HotkeyCtrlShiftSpace
			}
			s = loaded
		}
		return nil
	})
	return s
}

// SaveSettings persists preferences to BoltDB.
func (c *Config) SaveSettings(s Settings) error {
	if c == nil || c.DB == nil {
		return fmt.Errorf("database not initialized")
	}
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return c.DB.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists(SettingsBucket)
		if err != nil {
			return err
		}
		return b.Put(settingsKey, data)
	})
}

func GetUserConfigDir() (dir string, err error) {
	if runtime.GOOS == "windows" {
		dir = os.Getenv("APPDATA")
		if dir == "" {
			dir = filepath.Join(os.Getenv("USERPROFILE"), "Application Data", "pal")
		}
		dir = filepath.Join(dir, "pal")
	} else {
		dir = filepath.Join(os.Getenv("HOME"), ".config", "pal")
	}

	return dir, err
}

func GetDefaultConfigDir() (dir string, err error) {
	if env, ok := os.LookupEnv("PAL_CONFIG_DIR"); ok {
		dir = env
	} else if runtime.GOOS == "windows" {
		dir = os.Getenv("APPDATA")
		if dir == "" {
			dir = filepath.Join(os.Getenv("USERPROFILE"), "Application Data", "pal")
		}
		dir = filepath.Join(dir, "pal")
	} else {
		dir = filepath.Join(os.Getenv("HOME"), ".config", "pal")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("cannot create directory: %v", err)
	}
	return dir, nil
}

func Touch(fileName string) error {
	if _, err := os.Stat(fileName); os.IsNotExist(err) {
		file, err := os.Create(fileName)
		if err != nil {
			return err
		}
		defer file.Close()
	}
	return nil
}
