package signin_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	access "simplehost/access/core"
	"simplehost/access/signin"
	"simplehost/app"
	"simplehost/core/testkit"
	"simplehost/core/web"
)

// whoami answers with the caller's id, as any route would see them.
func whoami(a *app.App) {
	a.Routes.Platform.Handle("GET /test/me", web.Func(func(w http.ResponseWriter, r *http.Request) error {
		w.Write([]byte(web.CallerOf(r).ID))
		return nil
	}))
}

// signIn asks for a code for email and verifies it with the extra fields.
func signIn(t *testing.T, k *testkit.Kit, b *http.Client, email, query string, extra map[string]any) testkit.Res {
	t.Helper()
	if r := testkit.Call(t, b, "POST", "https://simple-host.app/v1/auth/code", map[string]string{"email": email}); r.Status != 200 {
		t.Fatalf("code: %d %s", r.Status, r.Body)
	}
	mails := k.Mail.To(strings.ToLower(email))
	in := map[string]any{"email": email, "code": regexp.MustCompile(`\d{6}`).FindString(mails[len(mails)-1].Text)}
	for key, v := range extra {
		in[key] = v
	}
	return testkit.Call(t, b, "POST", "https://simple-host.app/v1/auth/verify"+query, in)
}

// SPEC test 1 (F1): sign up with an emailed code and pick a handle. Google
// with the same email reaches the same person.
func TestSignUpWithCodeThenGoogle(t *testing.T) {
	k := testkit.Start(t, signin.Mount, whoami)
	b := k.Browser()
	if r := testkit.Call(t, b, "POST", "https://simple-host.app/v1/auth/verify", map[string]string{"email": "nina@example.com", "code": "000000"}); r.Status != 401 {
		t.Fatalf("a code never sent: %d %s", r.Status, r.Body)
	}
	r := signIn(t, k, b, "Nina@Example.com", "", map[string]any{"handle": "nina"})
	var me struct{ ID, Email, Handle string }
	json.Unmarshal([]byte(r.Body), &me)
	if r.Status != 200 || me.Handle != "nina" || me.Email != "nina@example.com" {
		t.Fatalf("verify: %d %s", r.Status, r.Body)
	}
	if got := testkit.Call(t, b, "GET", "https://simple-host.app/test/me", nil).Body; got != me.ID {
		t.Fatalf("signed-in browser is %q, want %q", got, me.ID)
	}
	if r := signIn(t, k, k.Browser(), "olga@example.com", "", map[string]any{"handle": "nina"}); r.Status != 409 || !strings.Contains(r.Body, "nina") {
		t.Fatalf("a taken handle: %d %s", r.Status, r.Body)
	}

	g := k.Browser()
	k.Google.Email = "nina@example.com"
	r = testkit.Call(t, g, "GET", "https://simple-host.app/v1/auth/oauth/google", nil)
	// The redirect address registered at Google: it must stay the live service's.
	if want := url.QueryEscape("https://simple-host.app/v1/auth/oauth/google/callback"); !strings.Contains(r.Header.Get("Location"), "redirect_uri="+want) {
		t.Fatalf("redirect_uri sent to Google: %s", r.Header.Get("Location"))
	}
	for i := 0; i < 2 && r.Status == http.StatusFound; i++ { // to Google, then back to the callback
		r = testkit.Call(t, g, "GET", r.Header.Get("Location"), nil)
	}
	if r.Status != http.StatusFound || r.Header.Get("Location") != "/dashboard" {
		t.Fatalf("google callback: %d %s %s", r.Status, r.Header.Get("Location"), r.Body)
	}
	if got := testkit.Call(t, g, "GET", "https://simple-host.app/test/me", nil).Body; got != me.ID {
		t.Fatalf("google reached %q, want the same person %q", got, me.ID)
	}
	// next, a path here, is where Google sign-in lands; anything else lands on the dashboard.
	for next, want := range map[string]string{"/oauth/authorize?client_id=app": "/oauth/authorize?client_id=app", "//evil.example/": "/dashboard"} {
		g := k.Browser()
		r = testkit.Call(t, g, "GET", "https://simple-host.app/v1/auth/oauth/google?next="+url.QueryEscape(next), nil)
		for i := 0; i < 2 && r.Status == http.StatusFound; i++ {
			r = testkit.Call(t, g, "GET", r.Header.Get("Location"), nil)
		}
		if r.Status != http.StatusFound || r.Header.Get("Location") != want {
			t.Fatalf("google with next=%s: %d %s, want %s", next, r.Status, r.Header.Get("Location"), want)
		}
	}
}

func TestAccountKeepsFirstSignupOrigin(t *testing.T) {
	k := testkit.Start(t, signin.Mount)
	for _, tc := range []struct {
		email, source, campaign string
		google                  bool
		want                    access.SignupOrigin
	}{
		{"code@example.com", "AD.Net", "Launch_1-2", false, access.SignupOrigin{Source: "ad.net", Campaign: "launch_1-2"}},
		{"google@example.com", "Other", "Winter", true, access.SignupOrigin{Source: "other", Campaign: "winter"}},
		{"partial@example.com", "<script>", "OK", true, access.SignupOrigin{Campaign: "ok"}},
		{"invalid@example.com", "two words", strings.Repeat("a", 41), false, access.SignupOrigin{}},
	} {
		t.Run(tc.email, func(t *testing.T) {
			b := k.Browser()
			query := "?" + url.Values{"utm_source": {tc.source}, "utm_campaign": {tc.campaign}, "next": {"/install"}}.Encode()
			if tc.google {
				k.Google.Email = tc.email
				r := testkit.Call(t, b, "GET", "https://simple-host.app/v1/auth/oauth/google"+query, nil)
				for i := 0; i < 2 && r.Status == http.StatusFound; i++ {
					r = testkit.Call(t, b, "GET", r.Header.Get("Location"), nil)
				}
				if r.Status != http.StatusFound || r.Header.Get("Location") != "/install" {
					t.Fatalf("Google sign-in: %d %s", r.Status, r.Body)
				}
			} else if r := signIn(t, k, b, tc.email, query, nil); r.Status != 200 {
				t.Fatalf("code sign-in: %d %s", r.Status, r.Body)
			}
			if r := signIn(t, k, b, tc.email, "?utm_source=later&utm_campaign=later", nil); r.Status != 200 {
				t.Fatalf("return sign-in: %d %s", r.Status, r.Body)
			}
			p, err := k.App.People.ByEmail(t.Context(), tc.email)
			if err != nil {
				t.Fatal(err)
			}
			origins, err := k.App.People.SignupOrigins(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			got, stored := origins[p.ID]
			if got != tc.want || stored != (tc.want != (access.SignupOrigin{})) {
				t.Errorf("stored origin = %+v (present %t), want %+v", got, stored, tc.want)
			}
		})
	}
}

// SPEC test 2 (F1): sign out everywhere ends a browser session and an app token.
func TestSignOutEverywhere(t *testing.T) {
	k := testkit.Start(t, signin.Mount, whoami)
	b := k.Browser()
	var me struct{ ID string }
	json.Unmarshal([]byte(signIn(t, k, b, "nina@example.com", "", nil).Body), &me)
	var grant string
	k.Exec(t, `INSERT INTO oauth_clients (id, name) VALUES ('app', 'An app')`)
	if err := k.App.DB.QueryRow(`INSERT INTO oauth_grants (person_id, client_id) VALUES ($1, 'app') RETURNING id`, me.ID).Scan(&grant); err != nil {
		t.Fatal(err)
	}
	token := access.NewSecret("shat_")
	k.Exec(t, `INSERT INTO oauth_tokens (hash, kind, grant_id, person_id, expires_at) VALUES ($1, 'access', $2, $3, now() + interval '1 hour')`,
		access.Hash(token), grant, me.ID)
	app := k.Browser()
	if got := testkit.Call(t, app, "GET", "https://simple-host.app/test/me", nil, "Authorization", "Bearer "+token).Body; got != me.ID {
		t.Fatalf("app token acts as %q, want %q", got, me.ID)
	}

	if r := testkit.Call(t, b, "POST", "https://simple-host.app/v1/auth/signout", map[string]bool{"everywhere": true}); r.Status != 200 {
		t.Fatalf("sign out: %d %s", r.Status, r.Body)
	}
	if got := testkit.Call(t, b, "GET", "https://simple-host.app/test/me", nil).Body; got != "" {
		t.Fatalf("browser still signed in as %q", got)
	}
	if r := testkit.Call(t, app, "GET", "https://simple-host.app/test/me", nil, "Authorization", "Bearer "+token); r.Status != 401 {
		t.Fatalf("app token after sign out everywhere: %d %s", r.Status, r.Body)
	}
}

// A dashboard session lasts while it is used: the cookie is kept for 400
// days and each use moves the session's end 180 days on (the old service's
// dashboard key lasted the same).
func TestSessionLastsWhileUsed(t *testing.T) {
	k := testkit.Start(t, signin.Mount, whoami)
	b := k.Browser()
	r := signIn(t, k, b, "nina@example.com", "", nil)
	if c := r.Header.Get("Set-Cookie"); !strings.Contains(c, "Max-Age=34560000") {
		t.Fatalf("session cookie: %s", c)
	}
	k.Exec(t, `UPDATE sessions SET expires_at = now() + interval '1 minute'`)
	if got := testkit.Call(t, b, "GET", "https://simple-host.app/test/me", nil).Body; got == "" {
		t.Fatal("signed out before the session's end")
	}
	var days float64
	if err := k.App.DB.QueryRow(`SELECT extract(epoch FROM expires_at - now()) / 86400 FROM sessions`).Scan(&days); err != nil || days < 179 {
		t.Fatalf("session end after a use: %.1f days (%v)", days, err)
	}
}
