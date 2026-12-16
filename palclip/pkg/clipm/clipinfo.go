package clipm

import (
	"encoding/json"
	"fmt"
	"sort"

	"palclip/pkg/config"

	"github.com/rs/zerolog"
	bolt "go.etcd.io/bbolt"
)

const (
	KindText  = "text"
	KindImage = "image"
)

type ClipM struct {
	Logger *zerolog.Logger
	DB     *bolt.DB
}

type ClipInfo struct {
	Application string   `json:"application"`
	Timestamp   int64    `json:"timestamp"`
	Content     string   `json:"content"`
	Hash        string   `json:"hash"`
	IsSecret    bool     `json:"is_secret"`
	IsPinned    bool     `json:"is_pinned"`
	Kind        string   `json:"kind,omitempty"`
	ImagePNG    []byte   `json:"image_png,omitempty"`
	ImageWidth  int      `json:"image_width,omitempty"`
	ImageHeight int      `json:"image_height,omitempty"`
	CopyCount   int      `json:"copy_count,omitempty"`
	Tag         []string `json:"tag"`
}

// EffectiveKind returns the normalized item kind ("text" or "image").
func (c ClipInfo) EffectiveKind() string {
	if c.Kind == KindImage || len(c.ImagePNG) > 0 {
		return KindImage
	}
	return KindText
}

func (clipm *ClipM) logWarn(msg string, args ...any) {
	if clipm.Logger != nil {
		clipm.Logger.Printf(msg, args...)
	}
}

// Create stores or updates a clipboard entry, preserving pin/secret flags if it already exists.
func (clipm *ClipM) Create(key string, clipInfo ClipInfo) error {
	return clipm.DB.Update(func(tx *bolt.Tx) error {
		bucket, err := tx.CreateBucketIfNotExists(config.ClipBucket)
		if err != nil {
			return err
		}
		clipInfo.Hash = key
		if clipInfo.Kind == "" {
			clipInfo.Kind = KindText
		}
		if existing := bucket.Get([]byte(key)); len(existing) > 0 {
			var prev ClipInfo
			if err := json.Unmarshal(existing, &prev); err == nil {
				clipInfo.IsPinned = prev.IsPinned
				clipInfo.IsSecret = prev.IsSecret
				if len(clipInfo.Tag) == 0 {
					clipInfo.Tag = prev.Tag
				}
				clipInfo.CopyCount = prev.CopyCount + 1
			}
		}
		if clipInfo.CopyCount == 0 {
			clipInfo.CopyCount = 1
		}
		data, err := json.Marshal(clipInfo)
		if err != nil {
			return err
		}
		return bucket.Put([]byte(key), data)
	})
}

func (clipm *ClipM) Read(key string) (*ClipInfo, error) {
	var clipInfo ClipInfo
	err := clipm.DB.View(func(tx *bolt.Tx) error {
		bucket := tx.Bucket(config.ClipBucket)
		if bucket == nil {
			return fmt.Errorf("clipboard bucket not found")
		}
		data := bucket.Get([]byte(key))
		if data == nil {
			return fmt.Errorf("clip %s not found", key)
		}
		if err := json.Unmarshal(data, &clipInfo); err != nil {
			return err
		}
		clipInfo.Hash = key
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &clipInfo, nil
}

func (clipm *ClipM) ReadAll() (*[]ClipInfo, error) {
	var clipInfos []ClipInfo

	err := clipm.DB.View(func(tx *bolt.Tx) error {
		bucket := tx.Bucket(config.ClipBucket)
		if bucket == nil {
			return nil
		}

		return bucket.ForEach(func(k, v []byte) error {
			var data ClipInfo
			if err := json.Unmarshal(v, &data); err != nil {
				clipm.logWarn("Error decoding JSON for key %s: %v", k, err)
				return nil
			}
			data.Hash = string(k)
			if data.Kind == "" {
				data.Kind = data.EffectiveKind()
			}
			clipInfos = append(clipInfos, data)
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	return &clipInfos, nil
}

func (clipm *ClipM) Update(key string, clipInfo ClipInfo) error {
	return clipm.DB.Update(func(tx *bolt.Tx) error {
		bucket := tx.Bucket(config.ClipBucket)
		if bucket == nil {
			return fmt.Errorf("clipboard bucket not found")
		}
		clipInfo.Hash = key
		data, err := json.Marshal(clipInfo)
		if err != nil {
			return err
		}
		return bucket.Put([]byte(key), data)
	})
}

func (clipm *ClipM) MarkSecret(key string) error {
	return clipm.updateItem(key, func(info *ClipInfo) {
		info.IsSecret = !info.IsSecret
	})
}

func (clipm *ClipM) TogglePin(key string) error {
	return clipm.updateItem(key, func(info *ClipInfo) {
		info.IsPinned = !info.IsPinned
	})
}

func (clipm *ClipM) TouchTimestamp(key string, ts int64) error {
	return clipm.updateItem(key, func(info *ClipInfo) {
		info.Timestamp = ts
		info.CopyCount++
	})
}

func (clipm *ClipM) updateItem(key string, fn func(*ClipInfo)) error {
	return clipm.DB.Update(func(tx *bolt.Tx) error {
		bucket := tx.Bucket(config.ClipBucket)
		if bucket == nil {
			return fmt.Errorf("clipboard bucket not found")
		}
		raw := bucket.Get([]byte(key))
		if raw == nil {
			return fmt.Errorf("clip %s not found", key)
		}
		var clipInfo ClipInfo
		if err := json.Unmarshal(raw, &clipInfo); err != nil {
			return err
		}
		clipInfo.Hash = key
		fn(&clipInfo)
		data, err := json.Marshal(clipInfo)
		if err != nil {
			return err
		}
		return bucket.Put([]byte(key), data)
	})
}

func (clipm *ClipM) Delete(key string) error {
	return clipm.DB.Update(func(tx *bolt.Tx) error {
		bucket := tx.Bucket(config.ClipBucket)
		if bucket == nil {
			return nil
		}
		return bucket.Delete([]byte(key))
	})
}

// ClearUnpinned removes all unpinned items while preserving pinned entries.
func (clipm *ClipM) ClearUnpinned() error {
	return clipm.DB.Update(func(tx *bolt.Tx) error {
		bucket := tx.Bucket(config.ClipBucket)
		if bucket == nil {
			return nil
		}
		var toDelete [][]byte
		if err := bucket.ForEach(func(k, v []byte) error {
			var info ClipInfo
			if err := json.Unmarshal(v, &info); err != nil || !info.IsPinned {
				cp := make([]byte, len(k))
				copy(cp, k)
				toDelete = append(toDelete, cp)
			}
			return nil
		}); err != nil {
			return err
		}
		for _, k := range toDelete {
			if err := bucket.Delete(k); err != nil {
				return err
			}
		}
		return nil
	})
}

func (clipm *ClipM) DeleteBucket() error {
	err := clipm.DB.Update(func(tx *bolt.Tx) error {
		if tx.Bucket(config.ClipBucket) == nil {
			return nil
		}
		return tx.DeleteBucket(config.ClipBucket)
	})
	if err != nil {
		return err
	}

	return clipm.DB.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists(config.ClipBucket)
		return err
	})
}

// EnforceLimit trims the oldest unpinned entries if unpinned count exceeds maxUnpinned.
// Pinned entries are never evicted. If maxUnpinned <= 0, no limit is enforced.
func (clipm *ClipM) EnforceLimit(maxUnpinned int) error {
	if maxUnpinned <= 0 {
		return nil
	}
	return clipm.DB.Update(func(tx *bolt.Tx) error {
		bucket := tx.Bucket(config.ClipBucket)
		if bucket == nil {
			return nil
		}
		var unpinned []ClipInfo
		if err := bucket.ForEach(func(k, v []byte) error {
			var info ClipInfo
			if err := json.Unmarshal(v, &info); err != nil {
				return nil
			}
			info.Hash = string(k)
			if !info.IsPinned {
				unpinned = append(unpinned, info)
			}
			return nil
		}); err != nil {
			return err
		}
		if len(unpinned) <= maxUnpinned {
			return nil
		}
		sort.Sort(ByTimestamp(unpinned))
		for _, victim := range unpinned[maxUnpinned:] {
			if err := bucket.Delete([]byte(victim.Hash)); err != nil {
				return err
			}
		}
		return nil
	})
}

func (clipm *ClipM) Reverse(clipInfos []ClipInfo) {
	for i, j := 0, len(clipInfos)-1; i < j; i, j = i+1, j-1 {
		clipInfos[i], clipInfos[j] = clipInfos[j], clipInfos[i]
	}
}

func (clipm *ClipM) SortByTimestamp(clipInfos []ClipInfo) {
	sort.Sort(ByTimestamp(clipInfos))
}

// SortByPinnedAndTimestamp places pinned items first (newest first), followed by unpinned items (newest first).
func (clipm *ClipM) SortByPinnedAndTimestamp(clipInfos []ClipInfo) {
	sort.SliceStable(clipInfos, func(i, j int) bool {
		if clipInfos[i].IsPinned != clipInfos[j].IsPinned {
			return clipInfos[i].IsPinned
		}
		return clipInfos[i].Timestamp > clipInfos[j].Timestamp
	})
}

type ByTimestamp []ClipInfo

func (a ByTimestamp) Len() int           { return len(a) }
func (a ByTimestamp) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a ByTimestamp) Less(i, j int) bool { return a[i].Timestamp > a[j].Timestamp }
