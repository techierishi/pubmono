package util

import (
	"strings"
	"unicode/utf8"
)

type CleanStr string

func (cstr CleanStr) StandardizeSpaces() CleanStr {
	return CleanStr(strings.Join(strings.Fields(string(cstr)), " "))
}

func (cstr CleanStr) ReplaceNewLine() CleanStr {
	lstr := strings.ReplaceAll(string(cstr), "\n", " ")
	lstr = strings.ReplaceAll(lstr, "\r", " ")
	return CleanStr(lstr)
}

// TruncateText truncates text to at most max runes without splitting UTF-8 characters.
func (cstr CleanStr) TruncateText(max int) CleanStr {
	if max <= 0 {
		return ""
	}
	s := string(cstr)
	if utf8.RuneCountInString(s) <= max {
		return cstr
	}
	runes := []rune(s)
	return CleanStr(string(runes[:max]) + "…")
}
