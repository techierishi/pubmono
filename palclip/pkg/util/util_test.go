package util

import (
	"testing"
	"time"
)

func TestTruncateTextUTF8Safe(t *testing.T) {
	got := CleanStr("héllo 🌍 world").TruncateText(7)
	want := CleanStr("héllo 🌍…")
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	short := CleanStr("abc").TruncateText(10)
	if short != "abc" {
		t.Fatalf("got %q, want %q", short, "abc")
	}
}

func TestClassifyContent(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"https://github.com/org/repo", CategoryURL},
		{"http://localhost:8080/health", CategoryURL},
		{"package main\nfunc main() {\n\treturn\n}", CategoryCode},
		{"hello world meeting notes", CategoryText},
	}
	for _, tc := range cases {
		if got := ClassifyContent(tc.in); got != tc.want {
			t.Errorf("ClassifyContent(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestFormatRelativeTime(t *testing.T) {
	now := time.Now()
	if got := FormatRelativeTime(now.Add(-15 * time.Second).UnixMilli()); got != "now" {
		t.Fatalf("expected 'now', got %q", got)
	}
	if got := FormatRelativeTime(now.Add(-5 * time.Minute).UnixMilli()); got != "5m" {
		t.Fatalf("expected '5m', got %q", got)
	}
	if got := FormatRelativeTime(now.Add(-3 * time.Hour).UnixMilli()); got != "3h" {
		t.Fatalf("expected '3h', got %q", got)
	}
}
