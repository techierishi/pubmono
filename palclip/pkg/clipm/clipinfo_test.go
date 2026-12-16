package clipm

import (
	"path/filepath"
	"testing"
	"time"

	"palclip/pkg/config"

	bolt "go.etcd.io/bbolt"
)

func openTestClipM(t *testing.T) *ClipM {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := bolt.Open(dbPath, 0600, &bolt.Options{Timeout: time.Second})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if err := db.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists(config.ClipBucket)
		return err
	}); err != nil {
		t.Fatalf("create bucket: %v", err)
	}
	return &ClipM{DB: db}
}

func TestCreatePreservesPinAndSecret(t *testing.T) {
	cm := openTestClipM(t)

	if err := cm.Create("h1", ClipInfo{Content: "api-key-123", Timestamp: 100}); err != nil {
		t.Fatal(err)
	}
	if err := cm.TogglePin("h1"); err != nil {
		t.Fatal(err)
	}
	if err := cm.MarkSecret("h1"); err != nil {
		t.Fatal(err)
	}

	// Re-copying same hash updates timestamp & copy count but preserves flags.
	if err := cm.Create("h1", ClipInfo{Content: "api-key-123", Timestamp: 200}); err != nil {
		t.Fatal(err)
	}

	got, err := cm.Read("h1")
	if err != nil {
		t.Fatal(err)
	}
	if !got.IsPinned || !got.IsSecret {
		t.Fatalf("expected IsPinned and IsSecret preserved, got %+v", got)
	}
	if got.Timestamp != 200 || got.CopyCount != 2 {
		t.Fatalf("expected timestamp 200 and copy count 2, got %+v", got)
	}
}

func TestClearUnpinnedAndEnforceLimit(t *testing.T) {
	cm := openTestClipM(t)

	_ = cm.Create("p1", ClipInfo{Content: "pinned", Timestamp: 10})
	_ = cm.TogglePin("p1")
	_ = cm.Create("u1", ClipInfo{Content: "old", Timestamp: 20})
	_ = cm.Create("u2", ClipInfo{Content: "mid", Timestamp: 30})
	_ = cm.Create("u3", ClipInfo{Content: "new", Timestamp: 40})

	if err := cm.EnforceLimit(2); err != nil {
		t.Fatal(err)
	}
	all, err := cm.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(*all) != 3 {
		t.Fatalf("expected 1 pinned + 2 unpinned = 3 items, got %d", len(*all))
	}
	if _, err := cm.Read("u1"); err == nil {
		t.Fatalf("expected oldest unpinned u1 to be evicted")
	}

	if err := cm.ClearUnpinned(); err != nil {
		t.Fatal(err)
	}
	all, err = cm.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(*all) != 1 || (*all)[0].Hash != "p1" {
		t.Fatalf("expected only pinned p1 to remain, got %+v", *all)
	}
}

func TestSortByPinnedAndTimestamp(t *testing.T) {
	cm := &ClipM{}
	items := []ClipInfo{
		{Hash: "u-new", Timestamp: 500, IsPinned: false},
		{Hash: "p-old", Timestamp: 100, IsPinned: true},
		{Hash: "u-old", Timestamp: 50, IsPinned: false},
		{Hash: "p-new", Timestamp: 300, IsPinned: true},
	}
	cm.SortByPinnedAndTimestamp(items)
	want := []string{"p-new", "p-old", "u-new", "u-old"}
	for i, w := range want {
		if items[i].Hash != w {
			t.Fatalf("index %d: got %s, want %s", i, items[i].Hash, w)
		}
	}
}
