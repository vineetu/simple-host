package hackevents

import (
	"simplehost/products/hack/core/rules/model"
	"strings"
	"testing"
)

func TestTrackSlugLength(t *testing.T) {
	for _, n := range []int{1, 32, 79, 80, 81} {
		if got := TrackSlug(strings.Repeat("a", n)); got != (n <= 80) {
			t.Errorf("length %d: %v", n, got)
		}
	}
}

func TestSignupQuestionsProtectAnswers(t *testing.T) {
	for _, prompt := range []string{"Enter your password", "What is your API key?", "Credit card number", "Government ID",
		"Enter your OTP code", "Provide your MFA code", "What is your medical diagnosis?",
		"Enter your one-time password", "Authentication code", "Your two-factor authentication code",
		"What are your health conditions?", "Do you have any medical conditions?", "List your medications"} {
		q := []model.SignupQuestion{{ID: "q", Prompt: prompt, Required: true}}
		if _, err := Questions(q); err == nil {
			t.Errorf("accepted %q", prompt)
		}
		if _, err := SignupAnswers(q, map[string]string{"q": "test"}); err == nil {
			t.Errorf("accepted existing question %q", prompt)
		}
	}
	for _, prompt := range []string{"Which password manager workshop will you attend?", "Will you attend the medical technology workshop?", "Which health track will your team enter?"} {
		q := []model.SignupQuestion{{ID: "q", Prompt: prompt, Required: true}}
		if _, err := Questions(q); err != nil {
			t.Errorf("%q: %v", prompt, err)
		}
		if _, err := SignupAnswers(q, map[string]string{"q": "test"}); err != nil {
			t.Errorf("%q: %v", prompt, err)
		}
	}
}
