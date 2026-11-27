package access

import (
	"net/http"
	"strings"
)

// StillValid says whether the credential r was let in with (Caller) still
// works for personID: the key or app token, or the dashboard session, still
// exists and is live, and the person is not suspended. It only reads, so a
// long-open request (an event stream) can ask it often.
func (p *People) StillValid(r *http.Request, personID string) (bool, error) {
	var cred string
	var args []any
	if key := strings.TrimSpace(r.Header.Get("X-API-Key")); key != "" {
		cred, args = `SELECT 1 FROM keys WHERE hash = $2 AND person_id = $1`, []any{personID, Hash(key)}
	} else if tok, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
		cred, args = `SELECT 1 FROM oauth_tokens WHERE hash = $2 AND person_id = $1 AND kind = 'access' AND expires_at > now()`, []any{personID, Hash(strings.TrimSpace(tok))}
	} else {
		var session string
		if c := Cookie(r, "sh_session"); c != "" {
			session = Hash(c)
		}
		cred, args = `SELECT 1 FROM sessions WHERE id_hash = $2 AND person_id = $1 AND expires_at > now()`, []any{personID, session}
	}
	var ok bool
	err := p.DB.QueryRowContext(r.Context(), `SELECT EXISTS (`+cred+`) AND EXISTS (SELECT 1 FROM people WHERE id = $1 AND suspended_at IS NULL)`, args...).Scan(&ok)
	return ok, err
}
