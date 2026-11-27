package access

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/lib/pq"

	"simplehost/core/db"
	"simplehost/core/limits"
	"simplehost/core/mail"
	"simplehost/core/web"
)

// Signing in, as functions: Simple Host's sign-in routes (access/signin)
// and a product's own sign-in routes call the same code, limits and tables.

const (
	codeLife  = 15 * time.Minute
	codeTries = 5
	stateLife = 10 * time.Minute
)

var (
	ErrBadCode = web.Refuse(http.StatusUnauthorized, "bad_code", "This code is wrong or has run out. Ask for a new one.")
	ErrState   = web.Refuse(http.StatusBadRequest, "sign_in_expired", "This sign-in was started in another browser or ran out. Start again.")
)

// SignIn is what the sign-in functions need beyond the tables: the mail
// sender, the brand the code mail names, the program's domain (the outside
// providers' return address) and those providers.
type SignIn struct {
	Mail      mail.Mail
	Brand     string
	Domain    string
	HTTP      *http.Client
	Providers map[string]Provider // "google", "company"; one without an ID is off
}

// Provider is one outside way to prove an email: Google, or a company's own.
type Provider struct{ ID, Secret, AuthURL, TokenURL, UserURL string }

// NormalEmail is the email as it is stored, or a refusal.
func NormalEmail(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if !strings.Contains(s, "@") || strings.ContainsAny(s, " \r\n") {
		return "", web.Refuse(http.StatusBadRequest, "bad_email", "Give a full email address, like name@example.com.")
	}
	return s, nil
}

// NewCode makes a six-digit sign-in code for the email, within the limits
// (per email, and code mails per address), and returns it to be mailed. A
// product that words its own code mail calls this; SendCode mails it.
func (p *People) NewCode(r *http.Request, email string) (string, error) {
	email, err := NormalEmail(email)
	if err != nil {
		return "", err
	}
	if err := limits.Allow(r, limits.SignInCodes, email); err != nil {
		return "", err
	}
	if err := limits.Allow(r, limits.CodeMails, "mail:"+limits.Address(r)); err != nil {
		return "", err
	}
	n, _ := rand.Int(rand.Reader, big.NewInt(1_000_000))
	code := fmt.Sprintf("%06d", n.Int64())
	if _, err := p.DB.ExecContext(r.Context(), `INSERT INTO sign_in_codes (email, code_hash, expires_at) VALUES ($1, $2, $3)`,
		email, Hash(code), time.Now().Add(codeLife)); err != nil {
		return "", err
	}
	return code, nil
}

// SendCode emails a new sign-in code, in the brand's words.
func (p *People) SendCode(r *http.Request, email string) error {
	code, err := p.NewCode(r, email)
	if err != nil {
		return err
	}
	email, _ = NormalEmail(email)
	text := "Your " + p.SignIn.Brand + " sign-in code is " + code + ". It works for 15 minutes.\n\nIf you did not ask for it, you can ignore this email."
	return p.SignIn.Mail.Send(r.Context(), email, "Your "+p.SignIn.Brand+" code: "+code, text)
}

// MatchCode checks the email's newest live code, counting the try in the
// same statement that checks the count (parallel guesses cannot pass the
// limit), and gives its id for UseCode.
func (p *People) MatchCode(ctx context.Context, email, code string) (int64, error) {
	email, err := NormalEmail(email)
	if err != nil {
		return 0, err
	}
	var id int64
	var hash string
	err = p.DB.QueryRowContext(ctx, `UPDATE sign_in_codes SET tries = tries + 1 WHERE id = (SELECT id FROM sign_in_codes
		WHERE email = $1 AND used_at IS NULL AND expires_at > now() ORDER BY id DESC LIMIT 1) AND tries < $2 RETURNING id, code_hash`,
		email, codeTries).Scan(&id, &hash)
	if err == sql.ErrNoRows {
		return 0, ErrBadCode
	}
	if err != nil {
		return 0, err
	}
	if subtle.ConstantTimeCompare([]byte(Hash(strings.TrimSpace(code))), []byte(hash)) != 1 {
		return 0, ErrBadCode
	}
	return id, nil
}

// UseCode spends a matched code; a code already spent is refused.
func (p *People) UseCode(ctx context.Context, q db.Q, id int64) error {
	res, err := q.ExecContext(ctx, `UPDATE sign_in_codes SET used_at = now() WHERE id = $1 AND used_at IS NULL`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrBadCode
	}
	return nil
}

// CheckCode proves the email with its code: the person (made if new), and
// the code spent.
func (p *People) CheckCode(ctx context.Context, email, code string) (Person, error) {
	id, err := p.MatchCode(ctx, email, code)
	if err != nil {
		return Person{}, err
	}
	email, _ = NormalEmail(email)
	who, err := p.Ensure(ctx, email)
	if err != nil {
		return Person{}, err
	}
	return who, p.UseCode(ctx, p.DB, id)
}

// ChangeEmail moves a person to a new email, proved by a code sent to it and
// one sent to the current address.
func (p *People) ChangeEmail(ctx context.Context, personID, newEmail, codeNew, codeOld string) (Person, error) {
	who, err := p.Get(ctx, personID)
	if err != nil {
		return Person{}, err
	}
	newEmail, err = NormalEmail(newEmail)
	if err != nil {
		return Person{}, err
	}
	idNew, err := p.MatchCode(ctx, newEmail, codeNew)
	if err != nil {
		return Person{}, err
	}
	idOld, err := p.MatchCode(ctx, who.Email, codeOld)
	if err != nil {
		return Person{}, err
	}
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return Person{}, err
	}
	defer tx.Rollback()
	if err := p.UseCode(ctx, tx, idNew); err != nil {
		return Person{}, err
	}
	if err := p.UseCode(ctx, tx, idOld); err != nil {
		return Person{}, err
	}
	_, err = tx.ExecContext(ctx, `UPDATE people SET email = $2 WHERE id = $1`, personID, newEmail)
	if e, ok := err.(*pq.Error); ok && e.Code == "23505" {
		return Person{}, web.Refuse(http.StatusConflict, "email_taken", "Another account uses that email. Sign in with it instead.")
	}
	if err != nil {
		return Person{}, err
	}
	if err := tx.Commit(); err != nil {
		return Person{}, err
	}
	who.Email = newEmail
	return who, nil
}

// Callback is the address a provider sends the browser back to.
func (p *People) Callback(name string) string {
	return "https://" + p.SignIn.Domain + "/v1/auth/oauth/" + name + "/callback"
}

// OAuthStart sends the browser to the provider named, with keep riding along
// in the state cookie (a sign-in hop, where to land after). False: no such
// provider here.
func (p *People) OAuthStart(w http.ResponseWriter, r *http.Request, name string, keep url.Values) bool {
	pr, ok := p.SignIn.Providers[name]
	if !ok || pr.ID == "" {
		return false
	}
	state := NewSecret("")
	if keep == nil {
		keep = url.Values{}
	}
	keep.Set("s", state)
	SetCookie(w, r, "sh_signin", keep.Encode(), stateLife)
	q := url.Values{"client_id": {pr.ID}, "redirect_uri": {p.Callback(name)}, "response_type": {"code"},
		"scope": {"openid email"}, "state": {state}}
	http.Redirect(w, r, pr.AuthURL+"?"+q.Encode(), http.StatusFound)
	return true
}

// OAuthFinish is the provider's answer: the verified email, and what rode
// along from OAuthStart. The state cookie is spent either way.
func (p *People) OAuthFinish(w http.ResponseWriter, r *http.Request, name string) (string, url.Values, error) {
	pr, ok := p.SignIn.Providers[name]
	if !ok || pr.ID == "" {
		return "", nil, web.NotFound
	}
	kept, _ := url.ParseQuery(Cookie(r, "sh_signin"))
	state := kept.Get("s")
	SetCookie(w, r, "sh_signin", "", 0)
	if state == "" || subtle.ConstantTimeCompare([]byte(state), []byte(r.URL.Query().Get("state"))) != 1 {
		return "", nil, ErrState
	}
	email, err := p.providerEmail(r, pr, name, r.URL.Query().Get("code"))
	return email, kept, err
}

// providerEmail trades the provider's code for the verified email address.
func (p *People) providerEmail(r *http.Request, pr Provider, name, code string) (string, error) {
	refused := web.Refuse(http.StatusBadGateway, "provider_failed", "The sign-in provider did not confirm your email. Try again, or use an emailed code.")
	res, err := p.SignIn.HTTP.PostForm(pr.TokenURL, url.Values{"code": {code}, "client_id": {pr.ID}, "client_secret": {pr.Secret},
		"redirect_uri": {p.Callback(name)}, "grant_type": {"authorization_code"}})
	if err != nil {
		return "", err
	}
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	err = json.NewDecoder(res.Body).Decode(&tok)
	res.Body.Close()
	if err != nil || res.StatusCode != http.StatusOK || tok.AccessToken == "" {
		return "", refused
	}
	req, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, pr.UserURL, nil)
	req.Header.Set("Authorization", "Bearer "+tok.AccessToken)
	if res, err = p.SignIn.HTTP.Do(req); err != nil {
		return "", err
	}
	defer res.Body.Close()
	var u struct {
		Email    string `json:"email"`
		Verified bool   `json:"email_verified"`
	}
	if json.NewDecoder(res.Body).Decode(&u) != nil || res.StatusCode != http.StatusOK || !u.Verified {
		return "", refused
	}
	return NormalEmail(u.Email)
}
