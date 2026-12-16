package ui

import (
	"image"
	"testing"

	"palclip/pkg/clipm"
	"palclip/pkg/config"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

func TestFilterClipsMultiTokenAndSecretSafety(t *testing.T) {
	items := []clipm.ClipInfo{
		{Hash: "1", Content: "git commit -m 'refactor to gio'"},
		{Hash: "2", Content: "super-secret-password", IsSecret: true},
		{Hash: "3", Content: "Image 800x600 (12 KB)", Kind: clipm.KindImage},
	}

	got := FilterClips(items, "git gio")
	if len(got) != 1 || got[0].Hash != "1" {
		t.Fatalf("expected git/gio match, got %+v", got)
	}

	// Searching for secret plaintext must not reveal secret items.
	if got := FilterClips(items, "super-secret-password"); len(got) != 0 {
		t.Fatalf("secret content leaked in search results: %+v", got)
	}

	if got := FilterClips(items, "secret"); len(got) != 1 || got[0].Hash != "2" {
		t.Fatalf("expected 'secret' query to match secret item, got %+v", got)
	}
}

func TestBuildDisplayEntriesSectionsAndShortcuts(t *testing.T) {
	items := []clipm.ClipInfo{
		{Hash: "p1", IsPinned: true},
		{Hash: "h1", IsPinned: false},
		{Hash: "h2", IsPinned: false},
	}
	entries := BuildDisplayEntries(items)
	if len(entries) != 5 {
		t.Fatalf("expected 5 entries (2 headers + 3 items), got %d", len(entries))
	}
	if !entries[0].isHeader || entries[0].headerTitle != "PINNED" {
		t.Fatalf("expected PINNED header first, got %+v", entries[0])
	}
	if entries[1].shortcutNum != 1 || entries[1].clipIdx != 0 {
		t.Fatalf("expected shortcut 1 on first item, got %+v", entries[1])
	}
	if !entries[2].isHeader || entries[2].headerTitle != "HISTORY" {
		t.Fatalf("expected HISTORY header, got %+v", entries[2])
	}
	if entries[3].shortcutNum != 2 || entries[4].shortcutNum != 3 {
		t.Fatalf("expected sequential shortcuts 2 and 3, got %+v %+v", entries[3], entries[4])
	}
}

func TestWindowLayoutShowsListRowsAndCompactHeader(t *testing.T) {
	items := []clipm.ClipInfo{
		{Hash: "1", Content: "first copied line", Timestamp: 300, IsPinned: true},
		{Hash: "2", Content: "second copied line", Timestamp: 200},
		{Hash: "3", Content: "third copied line", Timestamp: 100},
	}
	a := &App{
		settings:       config.DefaultSettings(),
		clipData:       items,
		filteredData:   items,
		displayEntries: BuildDisplayEntries(items),
		icons:          newIconSet(),
	}
	v := &windowView{
		app:           a,
		shaper:        newAppShaper(),
		pendingScroll: -1,
	}
	v.searchEditor.SingleLine = true
	v.searchEditor.Submit = true
	v.list.Axis = layout.Vertical

	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Constraints: layout.Exact(image.Pt(480, 580)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
	}

	pal := paletteForMode(a.settings.Theme)
	th := newMaterialThemeWithShaper(pal, v.shaper)
	hdrGtx := gtx
	hdrGtx.Constraints.Min = image.Point{}
	hdrDims := v.layoutSearchHeader(hdrGtx, th, pal, a.settings, len(items), len(items))
	if hdrDims.Size.Y <= 0 || hdrDims.Size.Y > 80 {
		t.Fatalf("unexpected search header height %d (expected 1..80)", hdrDims.Size.Y)
	}

	ops.Reset()
	v.layout(gtx)
	if v.list.Position.Count != len(a.displayEntries) {
		t.Fatalf("expected all %d display entries visible in list, got Position.Count=%d", len(a.displayEntries), v.list.Position.Count)
	}
}
