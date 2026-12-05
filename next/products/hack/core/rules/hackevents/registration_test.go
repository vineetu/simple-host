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
	refused := []string{"Enter your password", "What is your API key?", "Credit card number", "Government ID",
		"Enter your OTP code", "Provide your MFA code", "What is your medical diagnosis?",
		"Enter your one-time password", "Authentication code", "Your two-factor authentication code",
		"What are your health conditions?", "Do you have any medical conditions?", "List your medications",
		"Enter your API token", "What is your blood type?", "Enter your driver license number", "Your driving licence number",
		"Provide your access token", "Bank account number", "What is your national insurance number?",
		"Enter your GitHub personal access token", "Enter your account recovery code", "Credit card security code",
		"Provide your company GitHub personal access token", "What is your current company GitHub deployment token?",
		"Primary event volunteer portal secret", "Paste your OAuth-token", "Workshop on tokens here. Enter your PIN.", "Paste your OAuth token here", "Token", "Your secret",
		"Service credentials", "Provide your database credential", "What is your passphrase?", "PIN", "PIN code", "Personal identification number", "Enter your debit card PIN",
		"One-time code", "Verification code", "Backup codes", "Security code", "2FA code", "Share your login code",
		"Private key", "Signing key", "SSH key", "Your licence key", "Wallet seed phrase", "Provide your recovery phrase",
		"Card expiry", "Credit card expiration date", "CVV/CVC", "CVV", "CVC", "Bank routing number", "IBAN", "Payment card information", "Credit card", "PHI", "Government identifiers",
		"Social Security number", "SSN", "Passport number", "Government-issued ID", "Taxpayer identification number",
		"National identity number", "Aadhaar number", "Voter ID number", "Tax file number", "PAN number", "Tax ID", "ITIN", "EIN", "Medical history", "Health details", "Blood group",
		"Home address", "What is your home street address?", "Residential address", "Your street address",
		"Provide your precise GPS coordinates", "Enter your current latitude and longitude", "Latitude", "Longitude", "Exact location", "City",
		"Ethnic origin", "What is your religion?", "Sensitive personal data", "Political opinions", "Trade union membership", "Sexual orientation",
		"Biometrics", "Biometric data", "Provide your genetic information", "Philosophical beliefs", "Sex life", "Gender identity",
		"Chat history", "Paste your raw chat transcript", "Prior-turn arrays", "Accumulated conversation context",
		"IP address", "Provide your session ID", "Query patterns", "Session timestamp", "What is your browsing history?",
	}
	allowed := []string{"Which password manager workshop will you attend?", "Will you attend the medical technology workshop?", "Which health track will your team enter?",
		"Do you have any food allergies?", "What is your T-shirt size?", "Which token economy talk will you join?", "Do you need a parking pass?",
		"What are your dietary needs?", "Do you have accessibility needs?", "T-shirt size", "Parking requirements",
		"Emergency contact name", "Emergency contact phone number", "What is your emergency contact phone?",
		"Share your preferred workshop", "Provide your track choice", "Which workshop covers SSH keys?",
		"Which talk covers passphrases?", "Which workshop uses PIN codes?", "Which track explores health records?", "Which talk is about passwords?", "Workshop on recovery codes?", "What is your preferred talk about credentials?",
		"What is your team name?", "When will you arrive?", "Which meal do you prefer?", "Dietary restrictions",
		"Which security track interests you?", "Which health workshop will you attend?", "Do you need step-free access?",
		"Will you attend the token workshop?", "What size shirt should we order?", "Please share your talk title",
		"Event venue", "What is the venue street address?", "Which city should host the event?", "Travel and parking needs",
		"Which mapping workshop will you attend?", "Which session covers GPS coordinates?", "Which workshop covers biometric data?",
		"Race start time", "Which political science track interests you?", "What time will you arrive?",
	}
	for _, group := range []struct {
		name       string
		prompts    []string
		restricted bool
	}{{"refused", refused, true}, {"allowed", allowed, false}} {
		for _, prompt := range group.prompts {
			t.Run(group.name+"/"+prompt, func(t *testing.T) {
				q := []model.SignupQuestion{{ID: "q", Prompt: prompt, Required: true}}
				_, setting := Questions(q)
				_, answering := SignupAnswers(q, map[string]string{"q": "example"})
				for action, err := range map[string]*ValidationError{"setting": setting, "answering": answering} {
					if group.restricted && (err == nil || err.Code != "restricted_question") || !group.restricted && err != nil {
						t.Errorf("%s: unexpected validation result %v", action, err)
					}
				}
			})
		}
	}
}
