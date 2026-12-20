package validation

import (
	"strings"
	"unicode/utf8"
)

const MaxUserIDBytes = 128

func Text(value string) bool {
	return utf8.ValidString(value) && !strings.ContainsRune(value, '\x00')
}

func UserID(value string) bool {
	return value != "" && len(value) <= MaxUserIDBytes &&
		strings.TrimSpace(value) == value && Text(value)
}
