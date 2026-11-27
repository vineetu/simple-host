package main

import "simplehost/cmd/shared-copy"

// copiedSites are the old sites that move: live ones, and those in the bin
// still inside their 7 days. Expired preview sites and orphans stay behind.
const copiedSites = `(SELECT id FROM sites WHERE user_id IS NOT NULL AND (deleted_at IS NULL OR deleted_at > now() - interval '7 days')
	AND (expires_at IS NULL OR expires_at > now()))`

// nameCandidates are every name the old service holds, best claim first:
// handles, live short names, old handles, released short names.
const nameCandidates = `SELECT handle AS name, 'handle' AS kind, id AS person_id, NULL::uuid AS site_id, COALESCE(handle_changed_at, created_at, {never}) AS created_at, NULL::timestamptz AS retired_at, 1 AS pri FROM users WHERE handle IS NOT NULL
	UNION ALL SELECT split_part(lower(s.custom_domain), '.', 1), 'short', s.user_id, s.id, COALESCE(s.domain_bound_at, s.created_at, {never}), NULL, 2 FROM sites s
		WHERE s.id IN {copied} AND s.domain_verified_at IS NOT NULL AND ` + sharedcopy.IsShort + `
	UNION ALL SELECT handle, 'handle', user_id, NULL, created_at, created_at, 3 FROM handle_aliases
	UNION ALL SELECT split_part(lower(hostname), '.', 1), 'short', NULL, NULL, COALESCE(created_at, {never}), COALESCE(created_at, {never}), 4 FROM legacy_hostnames
		WHERE lower(hostname) = split_part(lower(hostname), '.', 1) || '.' || {app}`

// tables in the order they are written (removals run in reverse).
func (r *runner) tables() []sharedcopy.Table {
	return []sharedcopy.Table{
		sharedcopy.T("people", 1, "id email display_name is_team operator created_at suspended_at suspended_reason", `
		SELECT id, CASE WHEN is_team THEN NULL ELSE lower(username) END, COALESCE(display_name, ''), is_team, COALESCE(is_admin, false),
			COALESCE(created_at, {never}), suspended_at, COALESCE(suspended_reason, '') FROM users
		UNION ALL SELECT md5('viewer:' || e)::uuid, e, '', false, false, min(added_at), NULL, ''
			FROM (SELECT lower(email) AS e, added_at FROM site_viewers WHERE site_id IN {copied}) v
			WHERE e NOT IN (SELECT lower(username) FROM users WHERE NOT is_team) GROUP BY e`),
		sharedcopy.T("sites", 1, "id owner_id name created_at changed_at live_version listed offline deleted_at taken_down_at taken_down_reason access passcode_enc passcode_gen", `
		SELECT s.id, s.user_id, s.name, COALESCE(s.created_at, {never}), COALESCE(s.updated_at, s.created_at, {never}),
			CASE WHEN EXISTS (SELECT 1 FROM versions v WHERE v.site_id = s.id AND v.version_number = s.active_version AND v.status = 'active') THEN s.active_version ELSE 0 END,
			s.visibility = 'public', s.offline_at IS NOT NULL, s.deleted_at, s.suspended_at, COALESCE(s.suspended_reason, ''),
			CASE WHEN s.passcode_enc IS NOT NULL THEN 'passcode' WHEN s.access = 'specific' THEN 'viewers' ELSE 'open' END,
			s.passcode_enc, s.passcode_generation FROM sites s WHERE s.id IN {copied}`),
		sharedcopy.T("names", 1, "name kind person_id site_id created_at retired_at",
			`SELECT DISTINCT ON (name) name, kind, person_id, site_id, created_at, retired_at FROM (`+nameCandidates+`) c ORDER BY name, pri`),
		sharedcopy.G("owner_addresses", 1, "owner_id home_site_id app_shape", r.addresses),
		sharedcopy.T("keys", 1, "id hash person_id name last4 created_at last_used_at", `
		SELECT id, key_hash, user_id, COALESCE(name, ''), COALESCE(last4, ''), created_at, last_used_at FROM api_keys
		WHERE COALESCE(name, '') <> 'dashboard sign-in' AND (expires_at IS NULL OR expires_at > now())`),
		sharedcopy.T("team_members", 2, "team_id person_id joined_at", `SELECT team_id, user_id, added_at FROM team_members`),
		sharedcopy.T("team_invites", 1, "id team_id email invited_by created_at accepted_at", `
		SELECT id, team_id, addressed_to, invited_by, created_at, NULL::timestamptz FROM team_invitations WHERE state = 'pending' AND expires_at > now()`),
		sharedcopy.T("oauth_clients", 1, "id name redirect_uris secret_hash metadata created_at", `
		SELECT client_id, client_name, redirect_uris, client_secret_hash, jsonb_build_object('token_endpoint_auth_method', token_endpoint_auth_method,
			'pkce_required', pkce_required, 'dynamic', dynamic), created_at FROM oauth_clients`),
		sharedcopy.T("oauth_grants", 1, "id person_id client_id scope created_at", `
		SELECT DISTINCT ON (user_id, client_id) id, user_id, client_id, scope, created_at FROM oauth_grants ORDER BY user_id, client_id, last_used_at DESC, id`),
		sharedcopy.T("oauth_tokens", 1, "hash kind grant_id person_id created_at expires_at", `
		WITH kept AS (SELECT DISTINCT ON (user_id, client_id) id, user_id, client_id FROM oauth_grants ORDER BY user_id, client_id, last_used_at DESC, id)
		SELECT t.token_hash, t.kind, k.id, g.user_id, t.created_at, t.expires_at FROM oauth_tokens t
		JOIN oauth_grants g ON g.id = t.grant_id JOIN kept k ON k.user_id = g.user_id AND k.client_id = g.client_id
		WHERE t.expires_at > now() AND t.used_at IS NULL`),
		sharedcopy.T("visitor_sessions", 1, "id person_id site_id host created_at last_seen_at expires_at", `
		SELECT sha256(id), user_id, site_id, host, created_at, last_seen_at, LEAST(expires_at, idle_expires_at) FROM visitor_sessions
		WHERE site_id IN {copied} AND expires_at > now() AND idle_expires_at > now()`),
		sharedcopy.T("visitor_signins", 2, "site_id person_id first_at confirmed", `
		SELECT site_id, user_id, min(at), bool_or(confirmed) FROM (
			SELECT site_id, user_id, first_at AS at, false AS confirmed FROM site_visitor_signins
			UNION ALL SELECT site_id, user_id, created_at, true FROM sso_consents) x WHERE site_id IN {copied} GROUP BY 1, 2`),
		sharedcopy.T("viewers", 2, "site_id person_id added_at", `
		SELECT v.site_id, COALESCE(u.id, md5('viewer:' || lower(v.email))::uuid), min(v.added_at) FROM site_viewers v
		LEFT JOIN users u ON lower(u.username) = lower(v.email) AND NOT u.is_team WHERE v.site_id IN {copied} GROUP BY 1, 2`),
		sharedcopy.G("versions", 2, "site_id n author_id created_at bytes", r.Versions),
		sharedcopy.G("hostnames", 1, "host kind site_id owner_id prefix proof_token proven_at status cert_status cert_expires_at error created_at", r.Hostnames),
		sharedcopy.G("namespaces", 2, "site_id name rules spam_check created_at", r.Namespaces),
		sharedcopy.T("push_devices", 1, "id person_id endpoint p256dh auth created_at", `
		SELECT DISTINCT ON (owner_id, url) md5('push:' || owner_id || url)::uuid, owner_id, url, push_p256dh, push_auth, created_at FROM site_notifications
		WHERE kind = 'web-push' AND state = 'active' AND subscriber_role = 'owner' AND site_id IN {copied} ORDER BY owner_id, url, created_at`),
		sharedcopy.T("stats_daily", 2, "site_id day views people bots", `
		SELECT site_id, day, sum(views), sum(people), sum(bots) FROM (
			SELECT site_id, (hour AT TIME ZONE 'UTC')::date AS day, CASE WHEN class = 'person' THEN views ELSE 0 END AS views, 0 AS people,
				CASE WHEN class = 'bot' THEN views ELSE 0 END AS bots FROM site_view_hourly
			UNION ALL SELECT site_id, (hour AT TIME ZONE 'UTC')::date, 0, count(DISTINCT ip_hash), 0 FROM site_visitor_hourly WHERE class = 'person' GROUP BY 1, 2
			UNION ALL SELECT site_id, day, views, 0, 0 FROM site_view_daily d
				WHERE NOT EXISTS (SELECT 1 FROM site_view_hourly h WHERE h.site_id = d.site_id AND (h.hour AT TIME ZONE 'UTC')::date = d.day)) x
		WHERE site_id IN {copied} GROUP BY 1, 2`),
		sharedcopy.T("stats_keys", 4, "site_id day kind key n", `
		SELECT site_id, day, 'page', path, views FROM site_page_daily WHERE site_id IN {copied}
		UNION ALL SELECT site_id, day, 'referrer', domain, views FROM site_referrer_daily WHERE site_id IN {copied}
		UNION ALL SELECT site_id, day, 'country', country, views FROM site_geo_daily WHERE class = 'person' AND site_id IN {copied}`),
		sharedcopy.T("api_daily", 2, "day country calls people", `SELECT day, key, calls, 0 FROM api_growth_daily WHERE dim = 'country'`),
		sharedcopy.T("net_usage_daily", 1, "day bytes_in bytes_out", `SELECT day, sum(rx_bytes), sum(tx_bytes) FROM net_usage_daily GROUP BY day`),
	}
}
