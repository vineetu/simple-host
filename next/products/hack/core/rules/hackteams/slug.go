package hackteams

import (
	"strconv"
	"strings"
)

// DefaultMaxTeamSlugLen is the longest a team slug may be.
const DefaultMaxTeamSlugLen = 30

// MaxTeamSlugLen is the longest a team slug may be in the event, so that the
// one-level team host "<team>--<event>" fits one 63-character DNS label.
func MaxTeamSlugLen(eventSlug string) int {
	max := 63 - 2 - len(eventSlug)
	if max > DefaultMaxTeamSlugLen {
		max = DefaultMaxTeamSlugLen
	}
	if max < 1 {
		max = 1
	}
	return max
}

// ValidSlug: an event or team slug is lower-case letters, digits and single
// hyphens, never "--" (the separator of "<team>--<event>"), at most max long.
func ValidSlug(s string, max int) bool {
	if s == "" || len(s) > max || s[0] == '-' || s[len(s)-1] == '-' || strings.Contains(s, "--") {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
			return false
		}
	}
	return true
}

// DeriveTeamSlug converts a team name to a slug base, at most max characters
// (MaxTeamSlugLen).
func DeriveTeamSlug(name string, max int) string {
	s := strings.ToLower(name)
	var b strings.Builder
	dash := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
			continue
		}
		if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if max < 1 {
		max = 1
	}
	if len(out) > max {
		out = strings.Trim(out[:max], "-")
	}
	if out == "" {
		out = "group"
		if len(out) > max {
			out = out[:max]
		}
	}
	return out
}

// TeamSlugCandidate returns a numbered candidate, at most max characters.
func TeamSlugCandidate(base string, n, max int) string {
	if max < 1 {
		max = 1
	}
	if n == 0 {
		if len(base) > max {
			return base[:max]
		}
		return base
	}
	suf := "-" + strconv.Itoa(n+1)
	keep := max - len(suf)
	if keep < 1 {
		keep = 1
	}
	root := base
	if len(root) > keep {
		root = strings.Trim(root[:keep], "-")
	}
	if root == "" {
		root = "g"
	}
	return root + suf
}
