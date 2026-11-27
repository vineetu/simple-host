package main

import (
	"strings"

	"github.com/lib/pq"

	"simplehost/cmd/shared-copy"
)

// frags are the old-side selections every query below is written with,
// each written out in full (the shared run fills only two levels).
//
//	{real}     real people: signed up with an email (not under .invalid), not issued as a key-only test account
//	{events}   the carried events: the owner's two, --also, and every event with a real organiser
//	{accounts} their old event accounts (users rows owning the sites; their team_members are the organisers)
//	{named}    every account the carried events' rows name
//	{people}   the carried accounts: operators, key-only test accounts, {named}
//	{copied}   the carried sites: each carried team's site (owned by the event's account, named by
//	           the team's slug) and the event's own site (named by the event id); live, or in the
//	           bin inside its 7 days
//	{owner}    a carried site's new owner: its team, or the event (both platform teams, old ids)
func frags(slugs []string) map[string]string {
	quoted := make([]string, len(slugs))
	for i, s := range slugs {
		quoted[i] = pq.QuoteLiteral(strings.TrimSpace(s))
	}
	f := map[string]string{
		"{real}": `(SELECT id FROM users WHERE NOT is_team AND signup_method IS DISTINCT FROM 'issued'
			AND username LIKE '%@%' AND lower(username) NOT LIKE '%.invalid')`,
		"{events}": `(SELECT e.id FROM events e WHERE e.slug IN (` + strings.Join(quoted, ", ") + `)
			OR EXISTS (SELECT 1 FROM team_members tm WHERE tm.team_id = e.account_id AND tm.user_id IN {real}))`,
		"{accounts}": `(SELECT account_id FROM events WHERE id IN {events})`,
		"{named}":    named,
		"{people}":   `(SELECT id FROM users WHERE NOT is_team AND (is_admin OR signup_method = 'issued' OR id IN {named}))`,
		"{copied}": `(SELECT s.id FROM sites s JOIN events e ON e.account_id = s.user_id WHERE e.id IN {events}
			AND (s.deleted_at IS NULL OR s.deleted_at > now() - interval '7 days')
			AND (s.name = e.id::text OR EXISTS (SELECT 1 FROM event_teams t WHERE t.event_id = e.id AND t.slug = s.name)))`,
		"{owner}": `(SELECT COALESCE(t.id, e.id) FROM events e LEFT JOIN event_teams t ON t.event_id = e.id AND t.slug = s.name
			WHERE e.account_id = s.user_id AND e.id IN {events} LIMIT 1)`,
	}
	for range 4 {
		pairs := []string{}
		for k, v := range f {
			pairs = append(pairs, k, v)
		}
		rep := strings.NewReplacer(pairs...)
		for k, v := range f {
			f[k] = rep.Replace(v)
		}
	}
	return f
}

// named is every account the carried events' rows name.
const named = `(SELECT user_id FROM event_members WHERE event_id IN {events}
	UNION SELECT approval_decided_by FROM event_members WHERE event_id IN {events}
	UNION SELECT user_id FROM team_members WHERE team_id IN {accounts}
	UNION SELECT voter_id FROM event_votes WHERE event_id IN {events}
	UNION SELECT judge_id FROM event_scores WHERE event_id IN {events}
	UNION SELECT judge_id FROM event_assignments WHERE event_id IN {events}
	UNION SELECT judge_id FROM event_conflicts WHERE event_id IN {events}
	UNION SELECT judge_id FROM event_track_panels WHERE event_id IN {events}
	UNION SELECT user_id FROM event_team_requests WHERE event_id IN {events}
	UNION SELECT sender_id FROM event_team_messages WHERE event_id IN {events})`

// email is a carried account's email: its sign-in address, or for an account
// without one (key-only test accounts, password sign-ups) a placeholder
// under .invalid, which mail skips, named by the old username.
const email = `CASE WHEN username LIKE '%@%' THEN lower(username)
	WHEN signup_method = 'password' THEN lower(username) || '@passwords.simple-hack.invalid'
	ELSE lower(username) || '@keys.simple-hack.invalid' END`

// slug is a team's slug in the new program: "--" separates team and event
// in a team site's address, so a run of dashes becomes one (report names them).
const slug = `regexp_replace(t.slug, '-{2,}', '-', 'g')`

// The old event e in the new program's terms. "Entries closed" is
// Building with the deadline at the close, which is past; a team's own
// deadline (extra time) never runs past the close.
const (
	stage    = `(CASE WHEN e.stage = 'closed' THEN 'building' ELSE e.stage END)`
	deadline = `(CASE WHEN e.stage = 'closed' THEN COALESCE(e.closed_at, e.updated_at, {never}) ELSE e.submission_deadline END)`
	own      = `(CASE WHEN e.stage = 'closed' THEN LEAST(t.deadline_override, COALESCE(e.closed_at, e.updated_at, {never})) ELSE t.deadline_override END)`
	// changed is when the stage last moved, which the old server did not
	// keep: the close for "Entries closed", judging's lock for results and
	// later, else the event's creation.
	changed = `(CASE WHEN e.stage = 'closed' THEN COALESCE(e.closed_at, e.updated_at, e.created_at, {never})
		WHEN e.stage IN ('results', 'archived') THEN COALESCE(e.judging_locked_at, e.updated_at, e.created_at, {never})
		ELSE COALESCE(e.created_at, {never}) END)`
	// lock is a carried team site's publish lock, as core keeps it (lockAt):
	// the team's deadline in Building; else closed, at the deadline if it
	// passed, or when the stage moved.
	lock = `(CASE WHEN ` + stage + ` = 'building' THEN COALESCE(` + own + `, ` + deadline + `)
		WHEN COALESCE(` + own + `, ` + deadline + `) < now() THEN COALESCE(` + own + `, ` + deadline + `) ELSE ` + changed + ` END)`
)

// client is an old app's client id in the new program: Meta Muse's long
// id is the short one the new program registers.
const client = `(CASE WHEN client_id LIKE '%/.well-known/muse-client.json' THEN 'meta-muse' ELSE client_id END)`

// grants: one per (person, app), the most recently used.
const grants = `(SELECT DISTINCT ON (user_id, ` + client + `) id, user_id, ` + client + ` AS client, created_at FROM oauth_grants
	WHERE user_id IN {people} ORDER BY user_id, ` + client + `, last_used_at DESC NULLS LAST, id)`

// keys: every unexpired full key of a carried account but the hidden
// "dashboard sign-in" keys the old web app kept in the browser.
const keys = `api_keys WHERE user_id IN {people} AND (expires_at IS NULL OR expires_at > now())
	AND name IS DISTINCT FROM 'dashboard sign-in' AND COALESCE(scope, 'full') = 'full'`

// tables in the order they are written (removals run in reverse): the
// platform's, then Hack's.
func (r *runner) tables() []sharedcopy.Table {
	return append([]sharedcopy.Table{
		sharedcopy.T("people", 1, "id email display_name is_team operator created_at suspended_at suspended_reason", `
			SELECT id, `+email+`, COALESCE(display_name, ''), false, COALESCE(is_admin, false), COALESCE(created_at, {never}),
				suspended_at, COALESCE(suspended_reason, '') FROM users WHERE id IN {people}
			UNION ALL SELECT id, NULL, title, true, false, COALESCE(created_at, {never}), NULL, '' FROM events WHERE id IN {events}
			UNION ALL SELECT id, NULL, name, true, false, COALESCE(created_at, {never}), NULL, '' FROM event_teams WHERE event_id IN {events}
			UNION ALL SELECT md5('viewer:' || e)::uuid, e, '', false, false, min(added_at), NULL, ''
				FROM (SELECT lower(email) AS e, added_at FROM site_viewers WHERE site_id IN {copied}) v
				WHERE e NOT IN (SELECT `+email+` FROM users WHERE id IN {people}) GROUP BY e`),
		sharedcopy.T("keys", 1, "id hash person_id name last4 created_at last_used_at", `
			SELECT id, key_hash, user_id, 'Carried key', COALESCE(last4, ''), COALESCE(created_at, {never}), last_used_at FROM `+keys),
		sharedcopy.T("team_members", 2, "team_id person_id joined_at", `
			SELECT e.id, tm.user_id, COALESCE(m.joined_at, tm.added_at, {never}) FROM team_members tm JOIN events e ON e.account_id = tm.team_id
				LEFT JOIN event_members m ON m.event_id = e.id AND m.user_id = tm.user_id WHERE e.id IN {events} AND tm.user_id IN {people}
			UNION ALL SELECT team_id, user_id, COALESCE(team_joined_at, joined_at, {never}) FROM event_members
				WHERE event_id IN {events} AND team_id IS NOT NULL AND role = 'participant' AND user_id IN {people}`),
		sharedcopy.T("oauth_clients", 1, "id name redirect_uris secret_hash metadata created_at", `
			SELECT * FROM (SELECT DISTINCT ON (1) `+client+`, client_name, redirect_uris, client_secret_hash,
				jsonb_build_object('token_endpoint_auth_method', COALESCE(token_endpoint_auth_method, 'client_secret_basic')), COALESCE(created_at, {never})
				FROM oauth_clients WHERE `+client+` IN (SELECT client FROM `+grants+` g) AND `+client+` <> 'meta-muse'
				ORDER BY 1, created_at, client_id) c
			UNION ALL SELECT 'meta-muse', 'Meta Muse', ARRAY['https://agent.meta.ai/api/hatch/oauth/callback'], NULL, '{}'::jsonb, {never}`),
		sharedcopy.T("oauth_grants", 1, "id person_id client_id scope created_at", `
			SELECT id, user_id, client, 'sites', created_at FROM `+grants+` g`),
		sharedcopy.T("oauth_tokens", 1, "hash kind grant_id person_id created_at expires_at", `
			SELECT t.token_hash, t.kind, k.id, k.user_id, t.created_at, t.expires_at FROM oauth_tokens t
			JOIN oauth_grants g ON g.id = t.grant_id JOIN `+grants+` k ON k.user_id = g.user_id AND k.client = `+strings.ReplaceAll(client, "client_id", "g.client_id")+`
			WHERE t.kind = 'refresh' AND t.expires_at > now() AND t.used_at IS NULL`),
		sharedcopy.T("sites", 1, "id owner_id name created_at changed_at live_version listed offline deleted_at taken_down_at taken_down_reason access passcode_enc passcode_gen publish_closed_at", `
			SELECT s.id, COALESCE(t.id, e.id), CASE WHEN t.id IS NULL THEN e.slug ELSE `+slug+` END, COALESCE(s.created_at, {never}),
				COALESCE(s.updated_at, s.created_at, {never}),
				CASE WHEN EXISTS (SELECT 1 FROM versions v WHERE v.site_id = s.id AND v.version_number = s.active_version AND v.status = 'active') THEN s.active_version ELSE 0 END,
				s.visibility = 'public', s.offline_at IS NOT NULL, s.deleted_at, s.suspended_at, COALESCE(s.suspended_reason, ''),
				CASE WHEN s.passcode_enc IS NOT NULL THEN 'passcode' WHEN s.access = 'specific' THEN 'viewers' ELSE 'open' END,
				s.passcode_enc, COALESCE(s.passcode_generation, 0), CASE WHEN t.id IS NULL THEN NULL ELSE `+lock+` END
			FROM sites s JOIN events e ON e.account_id = s.user_id AND e.id IN {events} LEFT JOIN event_teams t ON t.event_id = e.id AND t.slug = s.name
			WHERE s.id IN {copied}`),
		sharedcopy.T("viewers", 2, "site_id person_id added_at", `
			SELECT v.site_id, COALESCE(u.id, md5('viewer:' || lower(v.email))::uuid), min(v.added_at) FROM site_viewers v
			LEFT JOIN users u ON `+strings.ReplaceAll(email, "username", "u.username")+` = lower(v.email) AND u.id IN {people}
			WHERE v.site_id IN {copied} GROUP BY 1, 2`),
		sharedcopy.G("versions", 2, "site_id n author_id created_at bytes", r.Versions),
		sharedcopy.G("namespaces", 2, "site_id name rules spam_check created_at", r.Namespaces),
		// The platform's record of saved-data changes the active webhooks listen to (sites' watch).
		sharedcopy.T("notify_rules", 1, "id site_id kind namespace target created_at", `
			SELECT md5('hook:' || site_id || ':' || ns)::uuid, site_id, 'hook', ns, '', min(created_at) FROM (
				SELECT site_id, COALESCE(created_at, {never}) AS created_at,
					CASE WHEN bool_or(COALESCE(storage, '') = '') OVER (PARTITION BY site_id) THEN '' ELSE storage END AS ns
				FROM `+hooks+` AND state = 'active') x GROUP BY site_id, ns`),
	}, r.hackTables()...)
}
