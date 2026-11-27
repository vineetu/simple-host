package main

import "simplehost/cmd/shared-copy"

// hackTables are the new Hack's own tables, by owner package. What is not
// here is not carried (report lists it): team admins, receipts, Submit
// states, custom reminder times, checklist ticks, organiser invite links,
// the former-judges list (their scores carry and keep counting),
// demographic answers, voting windows and voter groups, mail queues.
func (r *runner) hackTables() []sharedcopy.Table {
	return []sharedcopy.Table{
		// core
		sharedcopy.T("hack_events", 1, "id slug name stage time_zone starts_at ends_at deadline stage_changed_at taken_down_at taken_down_reason created_at", `
			SELECT e.id, e.slug, e.title, `+stage+`, COALESCE(e.time_zone, 'UTC'), e.starts_at, e.ends_at, `+deadline+`, `+changed+`,
				e.taken_down_at, COALESCE(e.taken_down_reason, ''), COALESCE(e.created_at, {never}) FROM events e WHERE e.id IN {events}`),
		sharedcopy.T("hack_teams", 1, "id event_id slug name note track locked deadline link_code site_taken_down_at site_taken_down_reason created_at", `
			SELECT t.id, t.event_id, `+slug+`, t.name, COALESCE(t.looking_for, ''), COALESCE(tr.slug, ''), t.locked_at IS NOT NULL, `+own+`,
				COALESCE(t.code, substr(md5(t.id::text), 1, 10)), t.site_taken_down_at, COALESCE(t.site_taken_down_reason, ''), COALESCE(t.created_at, {never})
			FROM event_teams t JOIN events e ON e.id = t.event_id LEFT JOIN event_tracks tr ON tr.id = t.track_id WHERE t.event_id IN {events}`),
		sharedcopy.T("hack_members", 2, "event_id person_id role status joined_at", `
			SELECT event_id, user_id, role, `+status+`, COALESCE(joined_at, {never}) FROM `+members),
		sharedcopy.T("hack_news", 1, "id person_id event_id kind text created_at seen_at", `
			SELECT id, user_id, event_id, kind, text, created_at, NULL::timestamptz FROM (`+news+`) n WHERE kind IS NOT NULL`),
		sharedcopy.T("hack_used_names", 1, "slug used_at", `
			SELECT slug, min(used_at) FROM (
				SELECT event_slug AS slug, COALESCE(used_at, {never}) AS used_at FROM event_used_names
					WHERE COALESCE(team_slug, '') = '' AND event_slug IN (SELECT slug FROM events WHERE id IN {events})
				UNION ALL SELECT slug, COALESCE(created_at, {never}) FROM events WHERE id IN {events}) x GROUP BY slug`),
		// content (the event page)
		sharedcopy.T("hack_event_content", 1, "event_id tagline about rules prizes overall_prizes coc_text sponsors faq schedule accent_color theme website_mode icon_bytes icon_media_type icon_changed_at updated_at", `
			SELECT e.id, COALESCE(e.tagline, ''), COALESCE(e.about, ''), COALESCE(e.rules, ''), COALESCE(e.prizes, ''), to_jsonb(COALESCE(e.overall_prizes, '{}')),
				COALESCE(e.coc_text, ''), COALESCE(c.sponsors, '[]'), COALESCE(c.faq, '[]'), COALESCE(c.schedule, '[]'), COALESCE(e.accent_color, ''),
				COALESCE(e.theme, ''), CASE WHEN e.website_mode = 'custom' THEN 'custom' ELSE 'builtin' END, e.icon_bytes, COALESCE(e.icon_media_type, ''),
				CASE WHEN e.icon_bytes IS NOT NULL THEN COALESCE(e.updated_at, e.created_at, {never}) END, COALESCE(c.updated_at, e.updated_at, e.created_at, {never})
			FROM events e LEFT JOIN event_content c ON c.event_id = e.id WHERE e.id IN {events}`),
		sharedcopy.T("hack_tracks", 1, "id event_id slug name challenge prize position", `
			SELECT id, event_id, slug, name, COALESCE(challenge, ''), COALESCE(prize, ''), row_number() OVER (PARTITION BY event_id ORDER BY created_at, id) - 1
			FROM event_tracks WHERE event_id IN {events}`),
		// people (sign-up: the organisers' own questions and the answers to them; never the built-in city, country, age or gender)
		sharedcopy.T("hack_signup", 1, "event_id questions approval_required accept_new_people listed join_code judge_code", `
			SELECT id, COALESCE(signup_questions, '[]'), COALESCE(approval_required, false), COALESCE(applications_open, true),
				COALESCE(directory_listed, false), join_code, judge_code FROM events WHERE id IN {events}`),
		sharedcopy.T("hack_answers", 2, "event_id person_id answers accepted_at decided_by decided_at", `
			SELECT event_id, user_id, COALESCE(signup_answers, '[]'), COALESCE(coc_accepted_at, joined_at, {never}),
				CASE WHEN approval_decided_by IN {people} THEN approval_decided_by END, approval_decided_at FROM `+members),
		// teams
		sharedcopy.T("hack_team_rules", 1, "event_id team_size_max team_finding", `
			SELECT id, GREATEST(COALESCE(team_size_max, 20), 1), COALESCE(team_finding, true) FROM events WHERE id IN {events}`),
		sharedcopy.T("hack_team_requests", 1, "id event_id person_id team_id kind intro created_at", `
			SELECT * FROM (SELECT DISTINCT ON (q.team_id, q.user_id) q.id, q.event_id, q.user_id, q.team_id, q.kind, '', COALESCE(q.created_at, {never})
				FROM event_team_requests q JOIN event_members m ON m.event_id = q.event_id AND m.user_id = q.user_id
				WHERE q.event_id IN {events} AND q.user_id IN {people} AND m.role = 'participant' AND m.team_id IS NULL AND q.kind IN ('request', 'invite')
				ORDER BY q.team_id, q.user_id, q.created_at DESC) q
			UNION ALL SELECT md5('looking:' || event_id || ':' || user_id)::uuid, event_id, user_id, NULL, 'looking', COALESCE(looking_intro, ''),
				COALESCE(joined_at, {never}) FROM event_members
			WHERE event_id IN {events} AND user_id IN {people} AND role = 'participant' AND team_id IS NULL AND looking`),
		// entries: the card as it is (no Submit state: an entry is what is there)
		sharedcopy.T("hack_entries", 1, "team_id event_id title tagline problem audience tools maturity description video_url code_url screenshot screenshot_type excluded_at updated_at", `
			SELECT team_id, event_id, COALESCE(title, ''), COALESCE(tagline, ''), COALESCE(problem, ''), COALESCE(audience, ''), COALESCE(tools, '{}'),
				CASE WHEN maturity IN ('working', 'partial', 'concept') THEN maturity ELSE '' END, COALESCE(description, ''), COALESCE(video_url, ''),
				COALESCE(code_url, ''), screenshot, COALESCE(screenshot_type, ''), excluded_at, COALESCE(updated_at, {never})
			FROM event_entries WHERE event_id IN {events}`),
		sharedcopy.T("hack_entry_rules", 1, "event_id rules", `
			SELECT id, entry_rules FROM events WHERE id IN {events} AND entry_rules IS NOT NULL`),
		// judging: open becomes "every judge scores every team"; automatic, manual and panel become "assigned"
		sharedcopy.T("hack_criteria", 1, "id event_id position name description weight max_points", `
			SELECT id, event_id, position, name, COALESCE(description, ''), weight, COALESCE(max_points, 5) FROM rubric_criteria WHERE event_id IN {events}`),
		sharedcopy.T("hack_judging", 1, "event_id mode judges_per_team score_mode tie_criterion_id organiser_judges closes_at", `
			SELECT e.id, CASE WHEN COALESCE(e.judge_assignment_mode, 'open') = 'open' THEN 'every' ELSE 'assigned' END,
				LEAST(GREATEST(COALESCE(e.judges_per_team, 2), 1), 20), CASE WHEN e.score_mode LIKE 'normali%' THEN 'normalised' ELSE 'raw' END,
				(SELECT c.id FROM rubric_criteria c WHERE c.id = e.tie_criterion_id AND c.event_id = e.id), COALESCE(e.organiser_judges::text, '{}'), e.judging_ends_at
			FROM events e WHERE e.id IN {events}`),
		sharedcopy.T("hack_scores", 2, "judge_id team_id event_id points comment updated_at", `
			SELECT judge_id, team_id, event_id, jsonb_object_agg(criterion_id::text, points), COALESCE(max(NULLIF(trim(comment), '')), ''),
				max(COALESCE(updated_at, {never})) FROM event_scores
			WHERE event_id IN {events} AND judge_id IN {people} AND criterion_id IN (SELECT id FROM rubric_criteria) GROUP BY 1, 2, 3`),
		sharedcopy.T("hack_assignments", 3, "event_id judge_id team_id", `
			SELECT DISTINCT event_id, judge_id, team_id FROM event_assignments WHERE event_id IN {events} AND judge_id IN {people}`),
		sharedcopy.T("hack_panels", 3, "event_id track judge_id", `
			SELECT DISTINCT p.event_id, tr.slug, p.judge_id FROM event_track_panels p JOIN event_tracks tr ON tr.id = p.track_id
			WHERE p.event_id IN {events} AND p.judge_id IN {people}`),
		sharedcopy.T("hack_conflicts", 3, "event_id judge_id team_id declared_by created_at", `
			SELECT event_id, judge_id, team_id, CASE WHEN declared_by = 'organiser' THEN 'organiser' ELSE 'judge' END, COALESCE(created_at, {never})
			FROM event_conflicts WHERE event_id IN {events} AND judge_id IN {people}`),
		// results: people's choice on or off (its window and voter groups are not carried)
		sharedcopy.T("hack_results", 1, "event_id voting full_ranking show_totals entries_public snapshot comments published_at", `
			SELECT e.id, COALESCE(e.voting_enabled, false), COALESCE(r.full_ranking, false), COALESCE(e.public_scores, false),
				COALESCE(e.submissions_public, false), CASE WHEN r.event_id IS NOT NULL THEN `+snapshot+` END,
				CASE WHEN r.event_id IS NOT NULL THEN `+comments+` END, r.published_at
			FROM events e LEFT JOIN event_results r ON r.event_id = e.id WHERE e.id IN {events}`),
		sharedcopy.T("hack_votes", 2, "event_id person_id team_id voted_at", `
			SELECT DISTINCT ON (event_id, voter_id) event_id, voter_id, team_id, COALESCE(updated_at, created_at, {never}) FROM event_votes
			WHERE event_id IN {events} AND voter_id IN {people} ORDER BY event_id, voter_id, updated_at DESC NULLS LAST`),
		// messages
		sharedcopy.T("hack_announcements", 1, "id event_id title body pinned created_at", `
			SELECT a.id, a.event_id, COALESCE(a.title, ''), a.body, a.pinned_at IS NOT NULL AND a.id = (SELECT p.id FROM event_announcements p
				WHERE p.event_id = a.event_id AND p.pinned_at IS NOT NULL ORDER BY p.pinned_at DESC, p.id LIMIT 1), COALESCE(a.created_at, {never})
			FROM event_announcements a WHERE a.event_id IN {events}`),
		sharedcopy.T("hack_team_messages", 1, "id event_id team_id sender_id body from_team created_at", `
			SELECT id, event_id, team_id, CASE WHEN sender_id IN {people} THEN sender_id END, body, COALESCE(from_team, false), COALESCE(created_at, {never})
			FROM event_team_messages WHERE event_id IN {events}`),
		sharedcopy.T("hack_reminders_sent", 3, "event_id kind target deadline sent_at", `
			SELECT DISTINCT ON (event_id, kind, target) event_id, kind, target, deadline, sent_at FROM (
				SELECT event_id, CASE kind WHEN '1440m' THEN 'entry-24h' WHEN '60m' THEN 'entry-1h' END AS kind, team_id AS target, deadline, sent_at
					FROM event_entry_reminders WHERE event_id IN {events} AND sent_at IS NOT NULL
				UNION ALL SELECT event_id, CASE kind WHEN '1440m' THEN 'judge-24h' END, user_id, deadline, sent_at
					FROM event_judge_reminders WHERE event_id IN {events} AND sent_at IS NOT NULL) x
			WHERE kind IS NOT NULL ORDER BY event_id, kind, target, deadline DESC`),
		sharedcopy.T("hack_messaging", 1, "event_id reminders", `
			SELECT id, COALESCE(cardinality(reminder_offsets), 1) > 0 FROM events WHERE id IN {events}`),
		// account
		sharedcopy.T("hack_preferences", 1, "person_id email_updates", `
			SELECT user_id, COALESCE(email_updates, true) FROM hack_account_preferences WHERE user_id IN {people}`),
		// assistant: questions per person and day; the month's spend, which
		// the old server kept for everyone, on the nil person's first day.
		sharedcopy.T("hack_assistant_use", 2, "person_id day questions cost_micro", `
			SELECT user_id, day, questions, 0 FROM hack_assistant_usage WHERE user_id IN {people}
			UNION ALL SELECT '00000000-0000-0000-0000-000000000000', month, 0, cost_micro_usd FROM hack_assistant_spend`),
		// sites: webhooks on carried sites, their secrets sealed again (hooks.go)
		sharedcopy.G("hack_site_hooks", 1, "id site_id url events storage label secret prev_secret prev_secret_until paused cursor failures created_at last_attempt_at last_success_at last_result", r.hooks),
	}
}

// members are the carried events' participants and judges (organisers are
// the event's platform team).
const members = `event_members WHERE event_id IN {events} AND role IN ('participant', 'judge') AND user_id IN {people}`

// status is an old approval state in the new program's words.
const status = `CASE approval_status WHEN 'pending' THEN 'waiting' WHEN 'rejected' THEN 'turned_down' WHEN 'declined' THEN 'turned_down' ELSE 'in' END`

// news is the unseen old notices the new program has news for, in its words;
// the rest (kind NULL) are not carried.
const news = `SELECT n.id, n.user_id, n.event_id, COALESCE(n.created_at, {never}) AS created_at,
	CASE n.kind WHEN 'team_message' THEN 'team_message' WHEN 'team_inbound' THEN 'team_message' WHEN 'join_request' THEN 'team_request'
		WHEN 'invite' THEN 'team_invite' WHEN 'application_new' THEN 'signup_new' WHEN 'application_decided' THEN 'signup_decided'
		WHEN 'request_answered' THEN CASE WHEN m.team_id = n.team_id THEN 'team_joined' ELSE 'team_declined' END END AS kind,
	CASE n.kind WHEN 'team_message' THEN 'The organisers wrote to your team.'
		WHEN 'team_inbound' THEN COALESCE(t.name, 'A team') || ' wrote to the organisers.'
		WHEN 'join_request' THEN 'Someone asks to join ' || COALESCE(t.name, 'your team') || '.'
		WHEN 'invite' THEN COALESCE(t.name, 'A team') || ' invites you to join the team.'
		WHEN 'application_new' THEN 'Someone signed up and waits for your decision.'
		WHEN 'application_decided' THEN CASE WHEN n.detail = 'approved' THEN 'You are in ' || e.title || '.'
			ELSE 'The organisers of ' || e.title || ' turned down your sign-up.' END
		WHEN 'request_answered' THEN CASE WHEN m.team_id = n.team_id THEN COALESCE(t.name, 'The team') || ' let you in.'
			ELSE COALESCE(t.name, 'The team') || ' did not take your request.' END END AS text
	FROM event_notices n JOIN events e ON e.id = n.event_id LEFT JOIN event_teams t ON t.id = n.team_id
	LEFT JOIN event_members m ON m.event_id = n.event_id AND m.user_id = n.user_id
	WHERE n.event_id IN {events} AND n.seen_at IS NULL AND n.user_id IN {people}`

// snapshot is the old published standings (r) as the new program saves
// them: each row with the team's slug, its track as slug, name and prize,
// without the card and the judge count; and people's choice when it was on.
const snapshot = `jsonb_build_object('rows', COALESCE((SELECT jsonb_agg((x.v - 'entry' - 'judges_scored') || jsonb_build_object(
		'team', COALESCE((SELECT ` + slug + ` FROM event_teams t WHERE t.id::text = x.v->>'team_id'), ''),
		'track', CASE WHEN jsonb_typeof(x.v->'track') = 'object' THEN jsonb_build_object('slug', x.v->'track'->'slug', 'name', x.v->'track'->'name',
			'prize', x.v->'track'->'prize') ELSE 'null'::jsonb END) ORDER BY x.n)
		FROM jsonb_array_elements(CASE WHEN jsonb_typeof(r.snapshot) = 'array' THEN r.snapshot ELSE '[]' END) WITH ORDINALITY x(v, n)), '[]'),
	'peoples_choice', CASE WHEN COALESCE(e.voting_enabled, false) THEN COALESCE((SELECT jsonb_agg(jsonb_build_object('team', c.slug, 'team_name', c.name,
		'votes', c.n, 'rank', c.rank) ORDER BY c.rank, c.name) FROM (SELECT ` + slug + ` AS slug, t.name, count(*) AS n, rank() OVER (ORDER BY count(*) DESC) AS rank
		FROM event_votes v JOIN event_teams t ON t.id = v.team_id WHERE v.event_id = e.id AND v.voter_id IN {people} GROUP BY t.id) c), '[]') ELSE 'null'::jsonb END)`

// comments are each team's judges' comments (a conflicted judge's do not
// count), as publishing saves them.
const comments = `COALESCE((SELECT jsonb_object_agg(y.team_id, y.cs) FROM (SELECT s.team_id::text, jsonb_agg(s.c ORDER BY s.judge_id) AS cs
	FROM (SELECT DISTINCT ON (judge_id, team_id) judge_id, team_id, trim(comment) AS c FROM event_scores sc WHERE sc.event_id = e.id
		AND trim(COALESCE(comment, '')) <> '' AND judge_id IN {people} AND NOT EXISTS (SELECT 1 FROM event_conflicts f
			WHERE f.event_id = sc.event_id AND f.judge_id = sc.judge_id AND f.team_id = sc.team_id)
		ORDER BY judge_id, team_id, updated_at DESC) s GROUP BY s.team_id) y), '{}')`
