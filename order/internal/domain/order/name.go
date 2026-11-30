package order

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const MaxNameLength = 120

func NormalizeName(value string) (string, error) {
	name := strings.TrimSpace(value)
	if name == "" || utf8.RuneCountInString(name) > MaxNameLength || strings.ContainsFunc(name, unicode.IsControl) {
		return "", fmt.Errorf("%w: name must contain 1 to %d characters without control characters", ErrInvalidOrder, MaxNameLength)
	}
	return name, nil
}
