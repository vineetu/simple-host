package connector_test

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"simplehost/access/connector"
	credentials "simplehost/access/core"
	"simplehost/access/signin"
	"simplehost/core/testkit"
)

// approved registers a public app and has nina approve it n times: its id
// and the n codes, all for verifier.
func approved(t *testing.T, k *testkit.Kit, b, app *http.Client, name, verifier string, n int) (string, []string) {
	t.Helper()
	r := testkit.Call(t, app, "POST", base+"/oauth/register", map[string]any{"client_name": name, "redirect_uris": []string{redirect}, "token_endpoint_auth_method": "none"})
	var reg struct {
		ID string `json:"client_id"`
	}
	json.Unmarshal([]byte(r.Body), &reg)
	sum := sha256.Sum256([]byte(verifier))
	approve := url.Values{"decision": {"approve"}, "client_id": {reg.ID}, "redirect_uri": {redirect}, "code_challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}}
	var codes []string
	for range n {
		r := testkit.Call(t, b, "POST", base+"/oauth/authorize", approve.Encode(), "Content-Type", form)
		back, _ := url.Parse(r.Header.Get("Location"))
		codes = append(codes, back.Query().Get("code"))
	}
	return reg.ID, codes
}

// A code or a refresh token that comes back after it was spent ends the
// connection it made; a stolen code tried with another app's id ends
// nothing; each refusal says which case it is.
func TestReuseEndsTheConnection(t *testing.T) {
	k := testkit.Start(t, signin.Mount, connector.Mount, whoami)
	nina := k.Person(t, "nina")
	b, app := k.Browser(), k.Browser()
	testkit.Call(t, b, "POST", base+"/v1/auth/code", map[string]string{"email": nina.Email})
	testkit.Call(t, b, "POST", base+"/v1/auth/verify", map[string]string{"email": nina.Email,
		"code": regexp.MustCompile(`\d{6}`).FindString(k.Mail.To(nina.Email)[0].Text)})
	verifier := strings.Repeat("v", 50)
	id, codes := approved(t, k, b, app, "Claude", verifier, 3)
	other, _ := approved(t, k, b, app, "Other", verifier, 0)
	exchange := func(client, code string) url.Values {
		return url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {redirect}, "client_id": {client}, "code_verifier": {verifier}}
	}
	refused := func(v url.Values, desc string) {
		t.Helper()
		r := testkit.Call(t, app, "POST", base+"/oauth/token", v.Encode(), "Content-Type", form)
		if r.Status != 400 || !strings.Contains(r.Body, `"error":"invalid_grant","error_description":"`+desc+`"`) {
			t.Fatalf("want %q: %d %s", desc, r.Status, r.Body)
		}
	}
	works := func(token string, want bool) {
		t.Helper()
		if r := testkit.Call(t, app, "GET", base+"/test/me", nil, "Authorization", "Bearer "+token); (r.Status == 200) != want {
			t.Fatalf("token works %v, want %v: %d", r.Status == 200, want, r.Status)
		}
	}

	access, _ := tokens(t, app, exchange(id, codes[0]))
	refused(exchange(other, codes[0]), "unknown, used or expired code")
	works(access, true)
	refused(exchange(id, codes[0]), "unknown, used or expired code")
	works(access, false)

	bad := exchange(id, codes[1])
	bad.Set("redirect_uri", "https://claude.ai/other")
	refused(bad, "the code was issued to another app or address")
	bad = exchange(id, codes[2])
	bad.Set("code_verifier", strings.Repeat("w", 50))
	refused(bad, "PKCE verification failed")
	refused(exchange(id, "shac_nope"), "unknown, used or expired code")

	id, codes = approved(t, k, b, app, "Claude again", verifier, 1)
	access, refresh := tokens(t, app, exchange(id, codes[0]))
	again := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refresh}, "client_id": {id}}
	refused(url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refresh}, "client_id": {other}}, "unknown or expired refresh token; connect the app again")
	fresh, _ := tokens(t, app, again)
	refused(again, "unknown or expired refresh token; connect the app again")
	works(access, false)
	works(fresh, false)
}

// A later connection survives replay of a code outside either time limit.
func TestCodeReplayWindow(t *testing.T) {
	k := testkit.Start(t, signin.Mount, connector.Mount, whoami)
	nina := k.Person(t, "nina")
	b, app := k.Browser(), k.Browser()
	testkit.Call(t, b, "POST", base+"/v1/auth/code", map[string]string{"email": nina.Email})
	testkit.Call(t, b, "POST", base+"/v1/auth/verify", map[string]string{"email": nina.Email,
		"code": regexp.MustCompile(`\d{6}`).FindString(k.Mail.To(nina.Email)[0].Text)})
	verifier := strings.Repeat("v", 50)
	id, codes := approved(t, k, b, app, "Notes", verifier, 5)
	exchange := func(code string) url.Values {
		return url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {redirect}, "client_id": {id}, "code_verifier": {verifier}}
	}

	// One spent code exceeds the reuse window, another reaches its own expiry first.
	tokens(t, app, exchange(codes[0]))
	tokens(t, app, exchange(codes[1]))
	k.Exec(t, `UPDATE oauth_codes SET used_at = now() - interval '11 minutes' WHERE code_hash = $1`, credentials.Hash(codes[0]))
	k.Exec(t, `UPDATE oauth_codes SET expires_at = now() WHERE code_hash IN ($1, $2)`, credentials.Hash(codes[1]), credentials.Hash(codes[3]))
	current, _ := tokens(t, app, exchange(codes[2]))
	for _, code := range codes[:2] {
		r := testkit.Call(t, app, "POST", base+"/oauth/token", exchange(code).Encode(), "Content-Type", form)
		if r.Status != 400 || !strings.Contains(r.Body, `"error":"invalid_grant"`) {
			t.Fatalf("old code returned %d", r.Status)
		}
		if r := testkit.Call(t, app, "GET", base+"/test/me", nil, "Authorization", "Bearer "+current); r.Status != 200 {
			t.Fatalf("reconnected token returned %d", r.Status)
		}
	}

	if err := connector.Sweep(t.Context(), k.App.DB); err != nil {
		t.Fatal(err)
	}
	var remaining int
	if err := k.App.DB.QueryRow(`SELECT count(*) FROM oauth_codes WHERE client_id = $1`, id).Scan(&remaining); err != nil || remaining != 2 {
		t.Fatalf("sweep kept %d codes, want the current and unused codes: %v", remaining, err)
	}
	fresh, _ := tokens(t, app, exchange(codes[4]))
	r := testkit.Call(t, app, "POST", base+"/oauth/token", exchange(codes[2]).Encode(), "Content-Type", form)
	if r.Status != 400 || !strings.Contains(r.Body, `"error":"invalid_grant"`) {
		t.Fatalf("recently spent code returned %d", r.Status)
	}
	if r := testkit.Call(t, app, "GET", base+"/test/me", nil, "Authorization", "Bearer "+fresh); r.Status != 401 {
		t.Fatalf("token after replay inside the window returned %d", r.Status)
	}
}

// Registration takes https, http only back to this computer, or an app's
// own scheme that no browser or system tool answers; never a fragment.
func TestRedirectRule(t *testing.T) {
	k := testkit.Start(t, connector.Mount)
	app := k.Browser()
	for uri, ok := range map[string]bool{
		"https://claude.ai/api/mcp/auth_callback": true, "http://127.0.0.1:33418/cb": true, "http://[::1]:8080/cb": true,
		"http://localhost:9000/cb": true, "cursor://anysphere.cursor-mcp/oauth/callback": true, "com.example.app:/oauth2redirect": true,
		"http://example.com/cb": false, "ftp://example.com/cb": false, "javascript:alert(1)": false, "https://claude.ai/cb#x": false,
		"ms-settings://x": false, "myapp:/cb": false, "cursor://x/cb?next=1": false,
	} {
		r := testkit.Call(t, app, "POST", base+"/oauth/register", map[string]any{"client_name": "x", "redirect_uris": []string{uri}})
		if (r.Status == 201) != ok || !ok && !strings.Contains(r.Body, `"invalid_redirect_uri"`) {
			t.Errorf("%s: %d %s", uri, r.Status, r.Body)
		}
	}
}

// An app token that does not work on /mcp gets the challenge that starts
// connecting again, on POST and GET, as no token at all does.
func TestBadTokenOnMCPIsChallenged(t *testing.T) {
	k := testkit.Start(t, connector.Mount)
	app := k.Browser()
	for _, m := range []string{"POST", "GET"} {
		r := testkit.Call(t, app, m, base+"/mcp", "{}", "Authorization", "Bearer shat_nope", "Content-Type", "application/json")
		if r.Status != 401 || r.Header.Get("WWW-Authenticate") != `Bearer error="invalid_token", error_description="The access token is invalid, expired or revoked", `+
			`resource_metadata="`+base+`/.well-known/oauth-protected-resource/mcp"` {
			t.Fatalf("%s /mcp: %d %q", m, r.Status, r.Header.Get("WWW-Authenticate"))
		}
	}
	if r := testkit.Call(t, app, "GET", base+"/test/x", nil, "Authorization", "Bearer shat_nope"); r.Header.Get("WWW-Authenticate") != "" {
		t.Fatalf("challenge off /mcp: %q", r.Header.Get("WWW-Authenticate"))
	}
}
