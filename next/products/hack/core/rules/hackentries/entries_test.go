package hackentries

import (
	"simplehost/products/hack/core/rules/model"
	"slices"
	"testing"
)

// TestEvaluateEntryOneOfGroupSizes: an empty group never adds "one_of"; a
// group of exactly one field behaves like that field being required; a
// group of several is satisfied by any one of them.
func TestEvaluateEntryOneOfGroupSizes(t *testing.T) {
	empty := map[string]string{"title": "required"}
	if got := Evaluate(empty, model.EventEntry{Title: "T"}, false, false, nil); !got.Complete {
		t.Fatalf("no one_of group configured should never block: %v", got.Missing)
	}

	one := map[string]string{"title": "required", "video_url": "one_of"}
	if got := Evaluate(one, model.EventEntry{Title: "T"}, false, false, nil); got.Complete || !slices.Contains(got.Missing, "one_of") {
		t.Fatalf("single-member one_of unmet: %v", got.Missing)
	}
	if got := Evaluate(one, model.EventEntry{Title: "T", VideoURL: "https://example.com/v"}, false, false, nil); !got.Complete {
		t.Fatalf("single-member one_of met: %v", got.Missing)
	}

	two := map[string]string{"title": "required", "video_url": "one_of", "site": "one_of"}
	if got := Evaluate(two, model.EventEntry{Title: "T"}, true, false, nil); !got.Complete {
		t.Fatalf("two-member one_of met by site alone: %v", got.Missing)
	}
	if got := Evaluate(two, model.EventEntry{Title: "T", VideoURL: "https://example.com/v"}, false, false, nil); !got.Complete {
		t.Fatalf("two-member one_of met by video alone: %v", got.Missing)
	}
	if got := Evaluate(two, model.EventEntry{Title: "T"}, false, false, nil); got.Complete {
		t.Fatalf("two-member one_of should still block when neither is present")
	}
}

// TestEntryRulesSummary: the one sentence organisers and participants read,
// built server-side so every surface words it identically (section 3).
func TestEntryRulesSummary(t *testing.T) {
	if got := RulesSummary(NormaliseRules(Default)); got != "a video or a published website" {
		t.Fatalf("default summary = %q", got)
	}
	code := NormaliseRules(map[string]string{"code_url": "required", "video_url": "one_of", "site": "one_of"})
	if got := RulesSummary(code); got != "your code link, and a video or your website" {
		t.Fatalf("code summary = %q", got)
	}
	all := NormaliseRules(map[string]string{"video_url": "required", "site": "required", "code_url": "required"})
	if got := RulesSummary(all); got != "a video, your website, and your code link" {
		t.Fatalf("all three summary = %q", got)
	}
	// Every evidence field off: nothing to show.
	off := NormaliseRules(map[string]string{"video_url": "off", "site": "off", "code_url": "off", "screenshot": "off"})
	if got := RulesSummary(off); got != "" {
		t.Fatalf("no evidence summary = %q", got)
	}
}

// TestEntryMissingMessageCanonicalOrder: missing fields read in
// RuleFields order, with "one_of" (naming the event's own group) last.
func TestEntryMissingMessageCanonicalOrder(t *testing.T) {
	fields := NormaliseRules(map[string]string{"problem": "required", "tagline": "required", "audience": "required", "track": "required",
		"video_url": "one_of", "site": "one_of", "screenshot": "one_of"})
	check := Evaluate(fields, model.EventEntry{}, false, true, nil)
	if !slices.Equal(check.Missing, []string{"title", "problem", "tagline", "audience", "track", "one_of"}) {
		t.Fatalf("canonical order: %v", check.Missing)
	}
	msg := MissingMessage(check.Missing, fields)
	want := "a project name, the problem, the solution, who it's for, a track, and a video or a published website or a screenshot"
	if msg != want {
		t.Fatalf("message = %q, want %q", msg, want)
	}
}

// TestNormaliseEntryRulesDropsBad: an unknown field, an unknown mode, and
// one_of on a field that may not carry it are all dropped to "optional";
// title is always forced to "required" regardless of input.
func TestNormaliseEntryRulesDropsBad(t *testing.T) {
	in := map[string]string{
		"title":     "optional", // forced back to required
		"problem":   "one_of",   // not an OneOfFields member: dropped to optional
		"tagline":   "nonsense", // unknown mode: dropped to optional
		"video_url": "one_of",   // allowed
		"nope":      "required", // unknown field: ignored entirely
	}
	out := NormaliseRules(in)
	if out["title"] != "required" {
		t.Fatalf("title = %q", out["title"])
	}
	if out["problem"] != "optional" {
		t.Fatalf("problem (bad one_of) = %q", out["problem"])
	}
	if out["tagline"] != "optional" {
		t.Fatalf("tagline (bad mode) = %q", out["tagline"])
	}
	if out["video_url"] != "one_of" {
		t.Fatalf("video_url (valid one_of) = %q", out["video_url"])
	}
	if _, ok := out["nope"]; ok {
		t.Fatalf("unknown field leaked into output: %v", out)
	}
	// Every known field is present (defaults to optional) even when the
	// input map is nil or empty.
	nilOut := NormaliseRules(nil)
	for _, f := range RuleFields {
		if _, ok := nilOut[f]; !ok {
			t.Fatalf("field %s missing from a nil-input normalise: %v", f, nilOut)
		}
	}
	if nilOut["title"] != "required" {
		t.Fatalf("nil input title = %q", nilOut["title"])
	}
}

func TestNewlyShort(t *testing.T) {
	ok, short := Check{Complete: true}, func(m ...string) Check { return Check{Missing: m} }
	for _, tc := range []struct {
		name          string
		before, after Check
		want          bool
	}{
		{"still complete", ok, ok, false},
		{"newly short", ok, short("video_url"), true},
		{"short the same way", short("title"), short("title"), false},
		{"short one more way", short("title"), short("title", "site"), true},
	} {
		if got := NewlyShort(tc.before, tc.after); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}
