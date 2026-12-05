package hackevents

import (
	"regexp"
	"simplehost/products/hack/core/rules/model"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type ValidationError struct{ Code, Message string }

var trackSlug = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,78}[a-z0-9])?$`)

func TrackSlug(s string) bool { return trackSlug.MatchString(s) }

func Text(s, field string, min, max int) (string, *ValidationError) {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n"))
	if HasBadControls(s) {
		return "", &ValidationError{"invalid_" + field, field + " contains characters that are not allowed"}
	}
	n := utf8.RuneCountInString(s)
	if n < min || n > max {
		if min > 0 && n < min {
			return "", &ValidationError{"invalid_" + field, field + " is required"}
		}
		return "", &ValidationError{"invalid_" + field, field + " is too long"}
	}
	return s, nil
}

func Line(s, field string, min, max int) (string, *ValidationError) {
	if strings.ContainsAny(strings.TrimSpace(s), "\n\r\t\u0085\u2028\u2029") {
		return "", &ValidationError{"invalid_" + field, field + " must be one line"}
	}
	s = strings.Join(strings.Fields(s), " ")
	if min > 0 && !HasVisible(s) {
		return "", &ValidationError{"invalid_" + field, field + " is required"}
	}
	return Text(s, field, min, max)
}

// Match direct requests for restricted information, including short form labels.
// An event can still ask which workshop or project track someone wants.
const questionStart = `(?i)(?:\b(?:enter|paste|share|provide|send|type|list|what(?: is|'s| are)|do you have)\s+(?:(?:your|the|a|an|any)\s+)?|^(?:your\s+)?)`
const qualifiers = `((?:[\pL\pN_'’-]+[\s-]+){0,4})`
const questionEnd = `(?:[?.:! ]*$|\s+(?:here|below|to (?:register|join))\b)`

// The noun families also cover conventional compounds such as API-key and apitoken.
const credential = `(?:(?:api|access|auth|bearer|refresh|session|login)[ -]?)?(?:tokens?|secrets?|credentials?)|` +
	`passwords?|passphrases?|passcodes?|pins?(?:[ -](?:number|code))?|login details|personal identification number`
const authCode = `(?:otp|mfa|2fa)(?:[ -]codes?)?|(?:one[ -]time|verification|auth(?:entication)?|recovery|backup|security|login|sign[ -]?in|(?:two|multi)[ -]factor(?: authentication)?)[ -](?:codes?|passwords?)`
const keyOrPhrase = `(?:api|private|secret|signing|access|ssh|licen[cs]e)[ -]?keys?|(?:seed|recovery)[ -]phrases?`
const payment = `(?:credit|debit|payment) card(?: details| information| data)?|card[ -](?:numbers?|expir(?:y|ation)(?: date| month| year)?|cvv2?|cvc2?|security code)|cvv2?(?:/cvc2?)?|cvc2?|bank account(?: number)?|routing numbers?|iban(?: number)?`
const governmentID = `(?:government[ -](?:issued[ -])?|voter[ -])(?:ids?|identifiers?)(?: number)?|` +
	`social security number|ssn(?: number)?|passport(?: number)?|(?:driver(?:['’]s|s)?|driving)[ -]licen[cs]e(?: number)?|` +
	`national (?:id|identifier|identity(?: card)?|insurance)(?: number)?|` +
	`(?:tax(?:payer)?|employer) (?:id|identification|identifier)(?: number)?|tax (?:file|reference) number|(?:tin|itin|ein|aadhaar)(?: number)?|pan (?:card|number)`
const medicalData = `phi|(?:medical|health) (?:diagnos[ie]s|conditions?|history|information|data|records?|details|status)|diagnos[ie]s|medications?|blood (?:type|group)`

const specialCategory = `race|ethnicity|(?:racial|ethnic) (?:origin|background)|political (?:opinions?|affiliations?)|` +
	`religion|religious affiliation|(?:religious|philosophical) beliefs?|(?:trade[ -])?union membership|sexual orientation|gender identity|sex life|` +
	`biometrics|(?:genetic|biometric) (?:data|information|identifiers?)|fingerprints?|(?:(?:regulated )?sensitive(?: personal)?|special[ -]category) data`
const chatContext = `(?:chat|conversation) (?:history|histories|transcripts?|logs?|context)|prior[ -]turn arrays?|protected context|broad (?:context(?:ual fields?)?|profile data)`
const trackingData = `ip address(?:es)?|(?:session|trace|request|correlation) ids?|(?:login|session|request|query) timestamps?|(?:query|browsing|search) (?:patterns?|history)|logging metadata|raw prompt text`

// Keep location qualifiers specific to the person. A venue address or a
// workshop's coordinates are valid logistics even when the same noun is used.
const personalLocation = `(?:(?:current|personal|exact|precise|home|residential|mailing|postal|street|physical)[ -])*` +
	`(?:address|city|(?:gps[ -])?(?:coordinates?|location)|latitude(?: (?:and|&) longitude|/longitude)?|longitude)`

var restrictedQuestion = regexp.MustCompile(questionStart + `(?:` + qualifiers + `(?:` +
	credential + `|` + authCode + `|` + keyOrPhrase + `|` + payment + `|` + governmentID + `|` + medicalData + `|` +
	specialCategory + `|` + chatContext + `|` + trackingData + `)|` + personalLocation + `)` + questionEnd)

// A workshop, track or talk can have a restricted noun as its subject.
const sessionNoun = `(?:workshops?|tracks?|talks?|sessions?|topics?)\b`

var topicQualifiers = regexp.MustCompile(`(?i)^(?:which|choose|select)\s+(?:[\w-]+\s+){0,2}` + sessionNoun +
	`|\b` + sessionNoun + `\s+(?:(?:is|are)\s+)?(?:about|on|cover(?:s|ing)?|discuss(?:es|ing)?|focus(?:es)? on)\b`)

func questionPolicy(prompt string) *ValidationError {
	for _, match := range restrictedQuestion.FindAllStringSubmatch(prompt, -1) {
		if !topicQualifiers.MatchString(match[1]) {
			return &ValidationError{"restricted_question", "Ask the organiser to replace the question with one about event logistics."}
		}
	}
	return nil
}

func Questions(in []model.SignupQuestion) ([]model.SignupQuestion, *ValidationError) {
	if len(in) > 8 {
		return nil, &ValidationError{"too_many_questions", "up to eight sign-up questions are allowed"}
	}
	out := make([]model.SignupQuestion, 0, len(in))
	seen := map[string]bool{}
	for i, q := range in {
		id := strings.TrimSpace(q.ID)
		if id == "" {
			id = "q" + strconv.Itoa(i+1)
		}
		if !TrackSlug(id) || seen[id] {
			return nil, &ValidationError{"invalid_question_id", "question ids must be unique lowercase names"}
		}
		seen[id] = true
		prompt, e := Line(q.Prompt, "question", 1, 160)
		if e != nil {
			return nil, e
		}
		if e := questionPolicy(prompt); e != nil {
			return nil, e
		}
		out = append(out, model.SignupQuestion{ID: id, Prompt: prompt, Required: q.Required})
	}
	return out, nil
}

func Tracks(in []model.EventTrack) ([]model.EventTrack, *ValidationError) {
	if len(in) > 12 {
		return nil, &ValidationError{"too_many_tracks", "up to twelve tracks are allowed"}
	}
	out := make([]model.EventTrack, 0, len(in))
	seen := map[string]bool{}
	for _, t := range in {
		slug := strings.TrimSpace(t.Slug)
		if !TrackSlug(slug) || seen[slug] {
			return nil, &ValidationError{"invalid_track_slug", "track " + t.Name + ": slug must be a unique lowercase name up to 80 characters"}
		}
		seen[slug] = true
		name, e := Line(t.Name, "track_name", 1, 80)
		if e != nil {
			return nil, e
		}
		challenge, e := Text(t.Challenge, "challenge", 0, 3000)
		if e != nil {
			return nil, e
		}
		prize, e := Text(t.Prize, "track_prize", 0, 1000)
		if e != nil {
			return nil, e
		}
		out = append(out, model.EventTrack{Slug: slug, Name: name, Challenge: challenge, Prize: prize})
	}
	return out, nil
}

// HasBadControls reports controls that can disguise text (bidi overrides, zero-width space, BOM); joiners, direction marks, soft hyphens and emoji tags stay allowed.
func HasBadControls(s string) bool {
	for _, r := range s {
		if r == '\n' || r == '\t' {
			continue
		}
		if unicode.IsControl(r) {
			return true
		}
		switch {
		case r >= 0x202A && r <= 0x202E, r >= 0x2066 && r <= 0x2069, r == 0x200B, r == 0xFEFF:
			return true
		}
	}
	return false
}

// HasVisible reports whether s has at least one character that shows (not only spaces, marks or blank-looking letters such as the Hangul filler).
func HasVisible(s string) bool {
	for _, r := range s {
		switch r {
		case 0x3164, 0x115F, 0x1160, 0xFFA0, 0x2800, 0x180E:
			continue
		}
		if unicode.IsSpace(r) || unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Mn, r) {
			continue
		}
		return true
	}
	return false
}

// SignupAnswers checks lengths, required answers and unknown question IDs.
func SignupAnswers(questions []model.SignupQuestion, in map[string]string) ([]model.SignupAnswer, *ValidationError) {
	if len(in) > len(questions) {
		return nil, &ValidationError{"invalid_answers", "answer only the listed questions"}
	}
	answers := make([]model.SignupAnswer, 0, len(questions))
	allowed := map[string]bool{}
	for _, q := range questions {
		if e := questionPolicy(q.Prompt); e != nil && (q.Required || in[q.ID] != "") {
			return nil, e
		}
		allowed[q.ID] = true
		answer, e := Text(in[q.ID], "answer", 0, 500)
		if e != nil {
			return nil, e
		}
		if q.Required && answer == "" {
			return nil, &ValidationError{"answer_required", "answer every required question"}
		}
		answers = append(answers, model.SignupAnswer{ID: q.ID, Prompt: q.Prompt, Answer: answer})
	}
	for id := range in {
		if !allowed[id] {
			return nil, &ValidationError{"invalid_answers", "answer only the listed questions"}
		}
	}
	return answers, nil
}

// UniqueError reports the existing database uniqueness error convention.
func UniqueError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "23505") || strings.Contains(strings.ToLower(msg), "unique")
}
