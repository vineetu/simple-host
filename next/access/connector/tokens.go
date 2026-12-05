package connector

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"log"
	"net/http"
	"time"

	access "simplehost/access/core"
	"simplehost/app"
	"simplehost/core/web"
)

// token is route 59: a code or a refresh token for a fresh pair of tokens.
func (h *handler) token(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := r.ParseForm(); err != nil {
		return oauthError(w, http.StatusBadRequest, "invalid_request", "send a form body")
	}
	f := r.PostForm
	id, secret, basic := r.BasicAuth()
	if !basic {
		id, secret = f.Get("client_id"), f.Get("client_secret")
	}
	c, err := h.client(r.Context(), id)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	if err != nil || c.secretHash.Valid && subtle.ConstantTimeCompare([]byte(access.Hash(secret)), []byte(c.secretHash.String)) != 1 {
		return oauthError(w, http.StatusUnauthorized, "invalid_client", "unknown client or wrong client secret")
	}
	switch f.Get("grant_type") {
	case "authorization_code":
		return h.redeem(w, r, c)
	case "refresh_token":
		return h.refresh(w, r, c)
	}
	return oauthError(w, http.StatusBadRequest, "unsupported_grant_type", "use authorization_code or refresh_token")
}

// An unspent code has only expires_at (Postgres LEAST ignores NULL).
// Spending it adds a second deadline for revoking its grant.
const codeDeadline = `LEAST(expires_at, used_at + interval '` + codeLife + `')`

// redeem spends a code once (only its own app can), whatever happens next,
// then checks it. An app without a secret must have used PKCE. A code that
// its own app presents again within the reuse window was copied: the connection
// its first use made ends (RFC 6749 section 4.1.2). Another app's id ends
// nothing.
func (h *handler) redeem(w http.ResponseWriter, r *http.Request, c client) error {
	f := r.PostForm
	ctx, hash := r.Context(), access.Hash(f.Get("code"))
	tx, err := h.a.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var personID, redirect, challenge, sc string
	err = tx.QueryRowContext(ctx, `UPDATE oauth_codes SET used_at = now() WHERE code_hash = $1 AND client_id = $2 AND used_at IS NULL AND expires_at > now()
		RETURNING person_id, redirect_uri, code_challenge, scope`, hash, c.id).Scan(&personID, &redirect, &challenge, &sc)
	if err == sql.ErrNoRows {
		if err := h.reused(tx, r, `SELECT grant_id FROM oauth_codes WHERE code_hash = $1 AND client_id = $2 AND used_at IS NOT NULL AND `+codeDeadline+` > now()`, hash, c, "authorization code"); err != nil {
			return err
		}
		return oauthError(w, http.StatusBadRequest, "invalid_grant", "unknown, used or expired code")
	}
	if err != nil {
		return err
	}
	verifier := f.Get("code_verifier")
	sum := sha256.Sum256([]byte(verifier))
	pkce := base64.RawURLEncoding.EncodeToString(sum[:])
	refuse := ""
	switch {
	case redirect != f.Get("redirect_uri"):
		refuse = "the code was issued to another app or address"
	case challenge != "" && subtle.ConstantTimeCompare([]byte(pkce), []byte(challenge)) != 1, challenge == "" && (verifier != "" || !c.secretHash.Valid):
		refuse = "PKCE verification failed"
	}
	if refuse != "" {
		if err := tx.Commit(); err != nil { // the code stays spent
			return err
		}
		return oauthError(w, http.StatusBadRequest, "invalid_grant", refuse)
	}
	var grant string
	err = tx.QueryRowContext(ctx, `INSERT INTO oauth_grants (person_id, client_id, scope) VALUES ($1, $2, $3)
		ON CONFLICT (person_id, client_id) DO UPDATE SET scope = EXCLUDED.scope RETURNING id`, personID, c.id, sc).Scan(&grant)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE oauth_codes SET grant_id = $2 WHERE code_hash = $1`, hash, grant); err != nil {
		return err
	}
	return h.issue(w, r, tx, grant, personID, sc)
}

// refresh spends a refresh token (marked used, kept until connector.Work
// sweeps it) and issues a new pair. A spent one that its own app presents
// again was copied: the connection ends (OAuth 2.1 section 4.3.1), and the
// person connects the app again.
func (h *handler) refresh(w http.ResponseWriter, r *http.Request, c client) error {
	ctx, hash := r.Context(), access.Hash(r.PostForm.Get("refresh_token"))
	tx, err := h.a.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var grant, personID, sc string
	err = tx.QueryRowContext(ctx, `UPDATE oauth_tokens t SET used_at = now() FROM oauth_grants g
		WHERE t.hash = $1 AND t.kind = 'refresh' AND t.used_at IS NULL AND t.expires_at > now() AND g.id = t.grant_id AND g.client_id = $2
		RETURNING t.grant_id, t.person_id, g.scope`, hash, c.id).Scan(&grant, &personID, &sc)
	if err == sql.ErrNoRows {
		if err := h.reused(tx, r, `SELECT t.grant_id FROM oauth_tokens t JOIN oauth_grants g ON g.id = t.grant_id
			WHERE t.hash = $1 AND t.kind = 'refresh' AND g.client_id = $2 AND t.used_at IS NOT NULL`, hash, c, "refresh token"); err != nil {
			return err
		}
		return oauthError(w, http.StatusBadRequest, "invalid_grant", "unknown or expired refresh token; connect the app again")
	}
	if err != nil {
		return err
	}
	return h.issue(w, r, tx, grant, personID, sc)
}

// reused ends the grant that query (hash, client) finds, when it finds one:
// a spent code or refresh token came back from its own app.
func (h *handler) reused(tx *sql.Tx, r *http.Request, query, hash string, c client, what string) error {
	var grant sql.NullString
	err := tx.QueryRowContext(r.Context(), query, hash, c.id).Scan(&grant)
	if err == sql.ErrNoRows || err == nil && !grant.Valid {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(r.Context(), `DELETE FROM oauth_grants WHERE id = $1 AND client_id = $2`, grant.String, c.id); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	log.Printf("connector: %s reused client_id=%s app=%q grant=%s; connection revoked", what, c.id, c.name, grant.String)
	return nil
}

// issue adds a fresh pair to the grant and commits tx.
func (h *handler) issue(w http.ResponseWriter, r *http.Request, tx *sql.Tx, grant, personID, sc string) error {
	at, rt := access.NewSecret("shat_"), access.NewSecret("shrt_")
	now := time.Now()
	if _, err := tx.ExecContext(r.Context(), `INSERT INTO oauth_tokens (hash, kind, grant_id, person_id, expires_at)
		VALUES ($1, 'access', $3, $4, $5), ($2, 'refresh', $3, $4, $6)`, access.Hash(at), access.Hash(rt), grant, personID,
		now.Add(accessLife), now.Add(refreshLife)); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	w.Header().Set("Cache-Control", "no-store")
	web.JSON(w, http.StatusOK, map[string]any{"access_token": at, "token_type": "Bearer", "expires_in": int(accessLife.Seconds()),
		"refresh_token": rt, "scope": sc})
	return nil
}

// Work sweeps connector credentials daily until ctx ends.
func Work(ctx context.Context, a *app.App) {
	for {
		if err := Sweep(ctx, a.DB); err != nil && ctx.Err() == nil {
			log.Printf("connector: sweeping credentials: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(24 * time.Hour):
		}
	}
}

// Sweep removes obsolete codes and refresh tokens spent more than refreshLife ago.
func Sweep(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, `DELETE FROM oauth_codes WHERE `+codeDeadline+` <= now()`); err != nil {
		return err
	}
	_, err := db.ExecContext(ctx, `DELETE FROM oauth_tokens WHERE used_at < $1`, time.Now().Add(-refreshLife))
	return err
}
