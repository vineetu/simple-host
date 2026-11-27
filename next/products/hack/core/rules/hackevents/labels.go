package hackevents

import (
	"strings"
	"unicode"
)

// JoinedViaLabel is the participants CSV's joined_via cell.
func JoinedViaLabel(joinedVia string) string {
	if joinedVia == "application" {
		return "application"
	}
	return "join link"
}

// StripInvisible drops every character that is not seen.
func StripInvisible(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case unicode.Is(unicode.Cf, r),
			r >= 0xFE00 && r <= 0xFE0F, r >= 0xE0100 && r <= 0xE01EF,
			r >= 0x180B && r <= 0x180F, r == 0x034F, r == 0x17B4, r == 0x17B5,
			r == 0x2065, r >= 0xFFF0 && r <= 0xFFF8, r >= 0x1D173 && r <= 0x1D17A, r >= 0xE0000 && r <= 0xE0FFF,
			r == 0x115F, r == 0x1160, r == 0x3164, r == 0xFFA0:
			return -1
		}
		return r
	}, s)
}
