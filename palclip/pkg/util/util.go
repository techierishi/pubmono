package util

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func Itob(v int) []byte {
	return []byte(strconv.Itoa(v))
}

func CalculateHash(input string) string {
	return CalculateBytesHash([]byte(input))
}

func CalculateBytesHash(input []byte) string {
	hasher := sha1.New()
	hasher.Write(input)
	return hex.EncodeToString(hasher.Sum(nil))
}

func UnixMilli() int64 {
	return time.Now().UnixMilli()
}

// FormatRelativeTime formats a unix millisecond timestamp into a compact relative label.
func FormatRelativeTime(tsMilli int64) string {
	if tsMilli <= 0 {
		return ""
	}
	d := time.Since(time.UnixMilli(tsMilli))
	if d < 0 {
		d = 0
	}
	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	case d < 30*24*time.Hour:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	default:
		return time.UnixMilli(tsMilli).Format("Jan 2")
	}
}

// FormatBytes formats byte count concisely.
func FormatBytes(n int) string {
	switch {
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	default:
		return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
	}
}

// ContentCategory classifies text clipboard items for visual cues.
const (
	CategoryText = "text"
	CategoryURL  = "url"
	CategoryCode = "code"
)

// ClassifyContent heuristically detects URLs or code snippets.
func ClassifyContent(s string) string {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return CategoryText
	}
	if !strings.ContainsAny(trimmed, " \t\n\r") {
		if u, err := url.ParseRequestURI(trimmed); err == nil && (u.Scheme == "http" || u.Scheme == "https" || u.Scheme == "ftp") && u.Host != "" {
			return CategoryURL
		}
	}
	codeSignals := 0
	for _, tok := range []string{"func ", "function ", "const ", "import ", "package ", "class ", "return ", "=>", "{", "}", "</", "SELECT ", "FROM "} {
		if strings.Contains(trimmed, tok) {
			codeSignals++
		}
	}
	if codeSignals >= 2 || (strings.Contains(trimmed, "\n") && codeSignals >= 1) {
		return CategoryCode
	}
	return CategoryText
}
