package hackteams

import (
	"strings"
	"testing"
)

// TestDeriveTeamSlugCollapsesHyphenRuns: a derived team slug can never
// contain "--", whatever the input throws at it — the separator
// TEAM_SITE_FLAT_HOSTS' <team>--<event> single label relies on being
// unambiguous.
func TestDeriveTeamSlugCollapsesHyphenRuns(t *testing.T) {
	cases := map[string]string{
		"a---b":          "a-b",
		"Team -- Rocket": "team-rocket",
		"a_b__c---d":     "a-b-c-d",
		"  leading":      "leading",
		"trailing  ":     "trailing",
		"":               "group",
		"----":           "group",
	}
	for in, want := range cases {
		if got := DeriveTeamSlug(in, DefaultMaxTeamSlugLen); got != want {
			t.Errorf("DeriveTeamSlug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTeamSlugCandidateNeverDoublesHyphens(t *testing.T) {
	base := DeriveTeamSlug("Team Rocket", DefaultMaxTeamSlugLen)
	for n := 0; n < 5; n++ {
		got := TeamSlugCandidate(base, n, DefaultMaxTeamSlugLen)
		if got == "" {
			t.Fatalf("candidate %d of %q is empty", n, base)
		}
		for i := 0; i+1 < len(got); i++ {
			if got[i] == '-' && got[i+1] == '-' {
				t.Errorf("candidate %d of %q = %q contains \"--\"", n, base, got)
			}
		}
	}
}

// TestMaxTeamSlugLen: "<team>--<event>" always fits one label, and a slug
// never holds "--".
func TestMaxTeamSlugLen(t *testing.T) {
	for n := 1; n <= 60; n++ {
		event := strings.Repeat("e", n)
		max := MaxTeamSlugLen(event)
		if max > DefaultMaxTeamSlugLen || (max+2+n > 63 && max > 1) {
			t.Errorf("event %d chars: max %d", n, max)
		}
	}
	if ValidSlug("a--b", 30) || !ValidSlug("a-b", 30) || ValidSlug("-a", 30) || ValidSlug("A", 30) {
		t.Error("ValidSlug")
	}
}
