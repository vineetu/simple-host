package signin_test

import (
	"net/http/httptest"
	"net/url"
	"regexp"
	"testing"

	"simplehost/access/signin"
	"simplehost/api"
	"simplehost/app"
	"simplehost/core/testkit"
)

// The plugin reviewer signs in with a password, only as the one account
// named, and only when both settings are there.
func TestReviewerPasswordSignIn(t *testing.T) {
	k := testkit.Start(t, signin.Mount, api.Mount)
	const at = "https://simple-host.app/v1/auth/reviewer"
	const email, password = "reviewer@example.com", "a-long-test-password-only"
	try := func(email, password string) testkit.Res {
		return testkit.Call(t, k.Browser(), "POST", at, map[string]string{"email": email, "password": password})
	}
	if r := try(email, password); r.Status != 404 {
		t.Fatalf("off: %d %s", r.Status, r.Body)
	}
	if _, err := signin.HashReviewPassword("short"); err == nil {
		t.Fatal("a short password was hashed")
	}
	hash, err := signin.HashReviewPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	k.App.Config.ReviewEmail, k.App.Config.ReviewPasswordHash = email, hash
	if r := try(email, password+"x"); r.Status != 401 {
		t.Fatalf("wrong password: %d %s", r.Status, r.Body)
	}
	other := k.Person(t, "other")
	if r := try(other.Email, password); r.Status != 401 {
		t.Fatalf("another account with the password: %d %s", r.Status, r.Body)
	}
	b := k.Browser()
	if r := testkit.Call(t, b, "POST", at, map[string]string{"email": " Reviewer@Example.com ", "password": password}); r.Status != 200 {
		t.Fatalf("reviewer: %d %s", r.Status, r.Body)
	}
	if r := testkit.Call(t, b, "GET", "https://simple-host.app/v1/me", nil); r.Status != 200 {
		t.Fatalf("signed in as the reviewer: %d %s", r.Status, r.Body)
	}
	if r := testkit.Call(t, k.Browser(), "POST", at, map[string]string{"email": email, "password": password}, "Origin", "https://evil.example"); r.Status != 403 {
		t.Fatalf("a request from another page: %d %s", r.Status, r.Body)
	}
	k.App.Config.ReviewPasswordHash = "pbkdf2-sha256$1000$AAAAAAAAAAAAAAAAAAAAAA$AAAA"
	if r := try(email, password); r.Status != 404 {
		t.Fatalf("a malformed hash half-enabled it: %d %s", r.Status, r.Body)
	}
}

// Guessing is limited like other sign-in.
func TestReviewerSignInIsLimited(t *testing.T) {
	k := testkit.Start(t, signin.Mount)
	hash, _ := signin.HashReviewPassword("a-long-test-password-only")
	k.App.Config.ReviewEmail, k.App.Config.ReviewPasswordHash = "reviewer@example.com", hash
	last := 0
	for i := 0; i < 12; i++ {
		last = testkit.Call(t, k.Browser(), "POST", "https://simple-host.app/v1/auth/reviewer",
			map[string]string{"email": "reviewer@example.com", "password": "wrong"}, "X-Real-IP", "10.9.9.9").Status
	}
	if last != 429 {
		t.Fatalf("after 12 guesses: %d", last)
	}
}

// Strangers' wrong tries do not lock the reviewer out.
func TestReviewerNotLockedOutByOthers(t *testing.T) {
	k := testkit.Start(t, signin.Mount, api.Mount)
	const at = "https://simple-host.app/v1/auth/reviewer"
	const email, password = "reviewer@example.com", "a-long-test-password-only"
	hash, _ := signin.HashReviewPassword(password)
	k.App.Config.ReviewEmail, k.App.Config.ReviewPasswordHash = email, hash
	for i := 0; i < 10; i++ {
		testkit.Call(t, k.Browser(), "POST", at, map[string]string{"email": email, "password": "wrong"}, "X-Real-IP", "10.9.9.9")
	}
	r := testkit.Call(t, k.Browser(), "POST", at, map[string]string{"email": email, "password": password}, "X-Real-IP", "10.8.8.8")
	if r.Status != 200 {
		t.Fatalf("the reviewer from another address: %d %s", r.Status, r.Body)
	}
}

func TestOfferReviewerOnApprovalPath(t *testing.T) {
	hash, err := signin.HashReviewPassword("a-long-test-password-only")
	if err != nil {
		t.Fatal(err)
	}
	cfg := app.Config{ReviewEmail: "reviewer@example.com", ReviewPasswordHash: hash}
	for next, want := range map[string]bool{"/oauth/authorize": true, "/oauth/authorize?client_id=app": true, "/oauth/authorize-unrelated": false, "/oauth/authorize/extra": false, "/oauth/authorize/": false} {
		r := httptest.NewRequest("GET", "/signin?next="+url.QueryEscape(next), nil)
		if signin.OfferReviewer(cfg, r) != want {
			t.Errorf("reviewer offered for %s: want %t", next, want)
		}
	}
}

func TestReviewerEmailUsesPasswordInsteadOfCode(t *testing.T) {
	k := testkit.Start(t, signin.Mount)
	const email = "reviewer@example.com"
	post := func(route, address, code string) testkit.Res {
		t.Helper()
		return testkit.Call(t, k.Browser(), "POST", "https://simple-host.app/v1/auth/"+route, map[string]string{"email": address, "code": code})
	}
	codeFor := func(address string) string {
		t.Helper()
		res := post("code", address, "")
		if res.Status != 200 || res.Body != "{\"sent\":true}\n" {
			t.Fatalf("ordinary code request: %d %s", res.Status, res.Body)
		}
		mail := k.Mail.To(address)
		if len(mail) != 1 {
			t.Fatalf("expected one code email, got %d", len(mail))
		}
		return regexp.MustCompile(`[0-9]{6}`).FindString(mail[0].Subject)
	}
	// A code issued before reviewer sign-in was enabled must also be refused.
	oldCode := codeFor(email)
	hash, err := signin.HashReviewPassword("a-long-test-password-only")
	if err != nil {
		t.Fatal(err)
	}
	k.App.Config.ReviewEmail, k.App.Config.ReviewPasswordHash = " Reviewer@Example.com ", hash
	if r := post("code", "  REVIEWER@Example.Com ", ""); r.Status != 200 || r.Body != "{\"method\":\"password\",\"sent\":false}\n" {
		t.Fatalf("reviewer method: %d %s", r.Status, r.Body)
	}
	var count int
	if err := k.App.DB.QueryRow("SELECT count(*) FROM sign_in_codes").Scan(&count); err != nil || count != 1 || len(k.Mail.All()) != 1 {
		t.Fatalf("reviewer request created mail or code: %d messages, %d rows (%v)", len(k.Mail.All()), count, err)
	}
	unknown := post("verify", "unknown@example.com", "123456")
	if r := post("verify", "  REVIEWER@example.com ", oldCode); unknown.Status != 401 || r.Status != unknown.Status || r.Body != unknown.Body {
		t.Fatalf("reviewer's existing code: %d %s", r.Status, r.Body)
	}
	const other = "someone@example.com"
	if r := post("verify", other, codeFor(other)); r.Status != 200 {
		t.Fatalf("ordinary verification: %d %s", r.Status, r.Body)
	}
}
