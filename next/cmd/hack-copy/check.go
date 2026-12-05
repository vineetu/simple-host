package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"

	"simplehost/cmd/shared-copy"
	"simplehost/products/hack"
)

// check compares old and new: every carried table row by row through the
// kept ids, version files and saved data by hash (inside Compare), then asks
// the new program itself, as a visitor on the real host names: each carried
// event's page answers, and each live open team site answers at its new
// one-level address (<team>--<event>). With HACK_COPY_PROBE_KEY it also
// sends that carried key and expects its own account back.
func (r *runner) check(ctx context.Context) error {
	if err := r.Compare(ctx, r.tables()); err != nil {
		return err
	}
	hack.Compose(r.a)
	evs, err := sharedcopy.Query(ctx, r.Old, r.SQL(`SELECT slug FROM events WHERE id IN {events} AND taken_down_at IS NULL ORDER BY slug`))
	if err != nil {
		return err
	}
	for _, e := range evs {
		if got, _ := r.get(e[0].String+"."+r.App, "/", ""); got != http.StatusOK {
			r.Diff("event page %s.%s: the new program answers %d, want 200", e[0].String, r.App, got)
		}
	}
	live, err := sharedcopy.Query(ctx, r.Old, r.SQL(`SELECT `+slug+` || '--' || e.slug FROM sites s JOIN events e ON e.account_id = s.user_id
		JOIN event_teams t ON t.event_id = e.id AND t.slug = s.name
		WHERE s.id IN {copied} AND s.deleted_at IS NULL AND s.active_version > 0 AND s.offline_at IS NULL AND s.suspended_at IS NULL
			AND t.site_taken_down_at IS NULL AND e.taken_down_at IS NULL AND s.passcode_enc IS NULL AND COALESCE(s.access, '') <> 'specific' ORDER BY 1`))
	if err != nil {
		return err
	}
	for _, s := range live {
		if got, _ := r.get(s[0].String+"."+r.App, "/", ""); got != http.StatusOK {
			r.Diff("team site %s.%s: the new program answers %d, want 200", s[0].String, r.App, got)
		}
	}
	if key := r.cfg.ProbeKey; key != "" {
		var who string
		r.Old.QueryRowContext(ctx, `SELECT user_id::text FROM api_keys WHERE key_hash = encode(sha256(convert_to($1, 'UTF8')), 'hex')`, key).Scan(&who)
		status, body := r.get(r.App, "/v1/me", key)
		var me struct{ ID string }
		json.Unmarshal(body, &me)
		if status != http.StatusOK || me.ID != who || who == "" {
			r.Diff("probe key: the new program answers %d for another account or none", status)
		}
	}
	return nil
}

// get sends one request to the new program, as nginx hands it on.
func (r *runner) get(host, path, key string) (int, []byte) {
	req := httptest.NewRequest("GET", "https://"+host+path, nil)
	req.Host = host
	req.Header.Set("X-Forwarded-Proto", "https")
	if key != "" {
		req.Header.Set("X-API-Key", key)
	}
	w := httptest.NewRecorder()
	r.a.ServeHTTP(w, req)
	return w.Code, w.Body.Bytes()
}

// report lists every event, carried or left and why; then counts what is
// carried and what stays behind; then what someone may miss. Slugs, ids and
// numbers only: no emails or names.
func (r *runner) report(ctx context.Context, out io.Writer) (int, error) {
	n := 0
	evs, err := sharedcopy.Query(ctx, r.Old, r.SQL(`SELECT e.slug,
		CASE WHEN e.id IN {events} THEN 'carried' ELSE 'left' END,
		CASE WHEN e.slug IN ('hackherthon-demo', 'hackherthon-2026') THEN 'the owner''s event'
			WHEN EXISTS (SELECT 1 FROM team_members tm WHERE tm.team_id = e.account_id AND tm.user_id IN {real}) THEN 'has a real organiser'
			WHEN e.id IN {events} THEN 'asked for with --also'
			WHEN EXISTS (SELECT 1 FROM team_members tm WHERE tm.team_id = e.account_id) THEN 'every organiser is a test account'
			ELSE 'no organiser' END,
		e.stage FROM events e ORDER BY 2, 1`))
	if err != nil {
		return 0, err
	}
	for _, e := range evs {
		fmt.Fprintf(out, "event\t%s\t%s\t%s (stage %s)\n", e[1].String, e[0].String, e[2].String, e[3].String)
		n++
	}
	counts, err := sharedcopy.Query(ctx, r.Old, r.SQL(`
		SELECT 'carried', 'accounts', count(*) FROM users WHERE id IN {people}
		UNION ALL SELECT 'carried', 'accounts named by the events', count(*) FROM users WHERE id IN {people} AND id IN {named}
		UNION ALL SELECT 'carried', 'operators', count(*) FROM users WHERE id IN {people} AND is_admin
		UNION ALL SELECT 'carried', 'key-only test accounts', count(*) FROM users WHERE id IN {people} AND signup_method = 'issued'
		UNION ALL SELECT 'left', 'accounts', count(*) FROM users WHERE NOT is_team AND id NOT IN {people}
		UNION ALL SELECT 'carried', 'keys (as "Carried key")', count(*) FROM `+keys+`
		UNION ALL SELECT 'left', 'hidden dashboard sign-in keys', count(*) FROM api_keys WHERE name = 'dashboard sign-in'
		UNION ALL SELECT 'left', 'other keys (expired, deploy-only, or of accounts left)', count(*) FROM api_keys
			WHERE name IS DISTINCT FROM 'dashboard sign-in' AND id NOT IN (SELECT id FROM `+keys+`)
		UNION ALL SELECT 'carried', 'app connections', count(*) FROM `+grants+` g
		UNION ALL SELECT 'carried', 'app refresh tokens (unused, unexpired)', count(*) FROM oauth_tokens t JOIN oauth_grants g ON g.id = t.grant_id
			WHERE g.user_id IN {people} AND t.kind = 'refresh' AND t.expires_at > now() AND t.used_at IS NULL
		UNION ALL SELECT 'left', 'browser sessions (people sign in again)', count(*) FROM sso_passes
		UNION ALL SELECT 'left', 'password sign-ins (sign in by email code instead)', count(*) FROM account_passwords WHERE user_id IN {people}
		UNION ALL SELECT 'carried', 'teams', count(*) FROM event_teams WHERE event_id IN {events}
		UNION ALL SELECT 'left', 'teams', count(*) FROM event_teams WHERE event_id NOT IN {events}
		UNION ALL SELECT 'carried', 'team slugs renamed (a run of dashes becomes one)', count(*) FROM event_teams WHERE event_id IN {events} AND slug LIKE '%--%'
		UNION ALL SELECT 'carried', 'members (participants and judges)', count(*) FROM `+members+`
		UNION ALL SELECT 'carried', 'organisers', count(*) FROM team_members WHERE team_id IN {accounts} AND user_id IN {people}
		UNION ALL SELECT 'left', 'team admin marks (all teammates are equal)', count(*) FROM event_members WHERE event_id IN {events} AND team_admin
		UNION ALL SELECT 'left', 'demographic answers (city, country, age, gender)', count(*) FROM event_members WHERE event_id IN {events}
			AND (COALESCE(city, '') <> '' OR COALESCE(country, '') <> '' OR COALESCE(age_range, '') <> '' OR COALESCE(gender, '') <> '')
		UNION ALL SELECT 'carried', 'entries', count(*) FROM event_entries WHERE event_id IN {events}
		UNION ALL SELECT 'left', 'Submit states and receipts (an entry is what is there)', count(*) FROM event_entries WHERE event_id IN {events} AND submitted_at IS NOT NULL
		UNION ALL SELECT 'carried', 'events in "Entries closed", now Building with the deadline at the close', count(*) FROM events WHERE id IN {events} AND stage = 'closed'
		UNION ALL SELECT 'carried', 'scores (judge, team)', count(DISTINCT (judge_id, team_id)) FROM event_scores WHERE event_id IN {events}
		UNION ALL SELECT 'carried', 'former judges'' scores (they keep counting)', count(DISTINCT (s.judge_id, s.team_id)) FROM event_scores s
			WHERE s.event_id IN {events} AND NOT EXISTS (SELECT 1 FROM event_members m WHERE m.event_id = s.event_id AND m.user_id = s.judge_id AND m.role = 'judge')
		UNION ALL SELECT 'carried', 'events judged by assignment (automatic, manual, panel)', count(*) FROM events WHERE id IN {events} AND judge_assignment_mode <> 'open'
		UNION ALL SELECT 'carried', 'votes', count(*) FROM event_votes WHERE event_id IN {events} AND voter_id IN {people}
		UNION ALL SELECT 'left', 'votes by email only', count(*) FROM event_votes WHERE event_id IN {events} AND voter_id IS NULL
		UNION ALL SELECT 'left', 'voting windows or voter groups set', count(*) FROM events WHERE id IN {events}
			AND (voting_opens_at IS NOT NULL OR voting_closes_at IS NOT NULL OR COALESCE(voting_eligibility, 'all_signed_in') <> 'all_signed_in')
		UNION ALL SELECT 'left', 'gallery switches on (no such switch now)', count(*) FROM events WHERE id IN {events} AND gallery_open
		UNION ALL SELECT 'carried', 'announcements', count(*) FROM event_announcements WHERE event_id IN {events}
		UNION ALL SELECT 'carried', 'team messages', count(*) FROM event_team_messages WHERE event_id IN {events}
		UNION ALL SELECT 'left', 'custom reminder times (the fixed 24 h and 1 h apply)', count(*) FROM events WHERE id IN {events}
			AND reminder_offsets IS NOT NULL AND reminder_offsets <> '{1440,60}' AND cardinality(reminder_offsets) > 0
		UNION ALL SELECT 'carried', 'unseen notices, as news', count(*) FROM (`+news+`) x WHERE kind IS NOT NULL
		UNION ALL SELECT 'left', 'notices with no news in the new program, or seen', count(*) FROM event_notices WHERE event_id IN {events}
			AND id NOT IN (SELECT id FROM (`+news+`) x WHERE kind IS NOT NULL)
		UNION ALL SELECT 'left', 'checklist ticks', (SELECT count(*) FROM event_checklist_dismissals WHERE event_id IN {events})
			+ (SELECT count(*) FROM event_checklist_acknowledgements WHERE event_id IN {events})
		UNION ALL SELECT 'carried', 'sites', count(*) FROM sites WHERE id IN {copied}
		UNION ALL SELECT 'left', 'sites', count(*) FROM sites WHERE id NOT IN {copied}
		UNION ALL SELECT 'carried', 'webhooks', count(*) FROM `+hooks+`
		UNION ALL SELECT 'left', 'inactive webhooks', count(*) FROM site_notifications WHERE kind = 'webhook' AND COALESCE(state, 'active') <> 'active' AND site_id IN {copied}
		UNION ALL SELECT 'left', 'webhook auth headers (the new webhooks send none)', count(*) FROM `+hooks+` AND COALESCE(auth_header_value, '') <> ''
		UNION ALL SELECT 'left', 'own domains on carried sites', count(*) FROM sites WHERE id IN {copied} AND COALESCE(custom_domain, '') <> ''`))
	if err != nil {
		return n, err
	}
	for _, c := range counts {
		fmt.Fprintf(out, "%s\t%s\t%s\n", c[0].String, c[1].String, c[2].String)
		n++
	}
	invites, err := sharedcopy.Query(ctx, r.Old, r.SQL(`SELECT e.slug, count(*) FROM event_organiser_invites i JOIN events e ON e.id = i.event_id
		WHERE e.id IN {events} AND i.expires_at > now() GROUP BY 1 ORDER BY 1`))
	if err != nil {
		return n, err
	}
	for _, x := range invites {
		fmt.Fprintf(out, "left\tco-organiser invite links of %s (re-invite by email)\t%s\n", x[0].String, x[1].String)
		n++
	}
	// The Go-made tables note what they could not carry.
	for _, t := range r.tables() {
		if t.Rows != nil {
			if _, err := t.Rows(ctx, false); err != nil {
				return n, err
			}
		}
	}
	found, err := sharedcopy.Query(ctx, r.Old, r.SQL(`
		SELECT 'organiser row without the event team, not an organiser now', event_id::text, user_id::text, '' FROM event_members m
			WHERE event_id IN {events} AND role = 'organiser'
			AND NOT EXISTS (SELECT 1 FROM team_members t JOIN events e ON e.account_id = t.team_id WHERE e.id = m.event_id AND t.user_id = m.user_id)
		UNION ALL SELECT 'team slug renamed', t.event_id::text, t.id::text, t.slug || ' -> ' || `+slug+` FROM event_teams t
			WHERE t.event_id IN {events} AND t.slug LIKE '%--%'
		UNION ALL SELECT 'notification choice not carried', site_id::text, owner_id::text, kind FROM site_notifications
			WHERE kind <> 'webhook' AND state = 'active' AND site_id IN {copied}`))
	if err != nil {
		return n, err
	}
	for _, x := range found {
		r.Notes = append(r.Notes, sharedcopy.Note{What: x[0].String, SiteID: x[1].String, OwnerID: x[2].String, Detail: x[3].String})
	}
	for _, x := range r.Notes {
		fmt.Fprintf(out, "note\t%s\t%s %s\t%s\n", x.What, x.SiteID, x.OwnerID, x.Detail)
		n++
	}
	return n, nil
}
