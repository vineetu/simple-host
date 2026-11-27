#!/usr/bin/env python3
"""fixture.py: make the old Simple Hack fixture hack-copy's test copies.

    python3 fixture.py        (or: make hack-copy-fixture, in next/)

Builds the old Hack binary from the root module of this checkout, starts it
on a fresh database of the test Postgres (sh-next-test, 127.0.0.1:54329),
seeds it through the old server's own routes and tools, adds by SQL what no
route makes (email sign-ups, the operator flag, key-only test accounts, an
app connection, a few rows of each table), stops it and writes, beside this
file:

    old.sql.gz        pg_dump of the old database (schema and rows)
    old-data.tar.gz   the old data folder (sites/by-id/...: versions, saved data)
    fixture.json      who is who, the carried keys, the app token, the slugs

What it holds:
  hackherthon-demo, carried (the owner's), in results: an organiser and a
    co-organiser, two participants on Near's Team (one a team admin), with
    city, country, age and gender answers that must not be carried, an
    entry with a screenshot, tracks, content, icon, rubric, a judge with
    scores, an assignment and a panel, a former judge's score, a conflict,
    a vote, published results, an announcement, team messages both ways, a
    team site with two versions, KV, SQLite and file saved data, a webhook;
  hackherthon-2026, carried, open with approval on (a pending application,
    an organiser invite link, a team without a site, a join request);
  city-night, carried by the rule (its organiser signed up by email), in
    the old "Entries closed" stage: a team with extra time past the close,
    a team whose slug holds "--", someone looking for a team;
  smoke-night, left behind: its only organiser is a key-only test account.
Python standard library only; it never touches the live database or ports.
"""
import base64, gzip, json, os, shutil, subprocess, sys, tarfile, time

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.abspath(os.path.join(HERE, "..", "..", "..", ".."))  # the root module (the old Simple Hack)
sys.dont_write_bytecode = True
sys.path.insert(0, os.path.join(HERE, "..", "..", "..", "replay"))
import replay  # noqa: E402

DB, PORT = "hk3copy_fx", 18631
RUN = os.path.join(HERE, ".run")
BIN = os.path.join(HERE, ".hkcopy-oldbin")  # a plain name: something on the box stops processes named hk2-old/simple-hack
HOST = "simple-hack.app"
OLD_KEY = "BwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwc="


def psql(sql):
    return subprocess.run(["docker", "exec", "-i", "sh-next-test", "psql", "-U", "postgres", "-d", DB, "-v", "ON_ERROR_STOP=1", "-tAc", sql],
                          check=True, capture_output=True, text=True).stdout.strip()


def build():
    env = dict(os.environ, GOFLAGS="-p=2")
    subprocess.run(["nice", "-n", "10", "go", "build", "-o", BIN, "./cmd/simple-hack"], cwd=ROOT, env=env, check=True)


def start():
    subprocess.run(["docker", "exec", "sh-next-test", "psql", "-U", "postgres", "-qc", "DROP DATABASE IF EXISTS %s WITH (FORCE)" % DB], check=True)
    subprocess.run(["docker", "exec", "sh-next-test", "psql", "-U", "postgres", "-qc", "CREATE DATABASE %s" % DB], check=True)
    shutil.rmtree(RUN, ignore_errors=True)
    os.makedirs(RUN)
    env = {"PATH": "/usr/bin:/bin", "HOME": "/tmp", "DB_DSN": "postgres://postgres:test@127.0.0.1:54329/%s?sslmode=disable" % DB,
           "MIGRATE_ON_START": "true", "PORT": str(PORT), "BIND_ADDR": "127.0.0.1", "DATA_DIR": os.path.join(RUN, "data"),
           "PUBLIC_BASE_URL": "https://" + HOST, "SITE_DOMAIN": HOST, "PASSWORD_SIGNIN": "on",
           "ADMIN_API_KEY": "old-hack-admin-key-0123456789abcdef", "PASSCODE_ENC_KEY": OLD_KEY, "RESEND_API_KEY": "",
           "SITE_HOSTS": "serve", "PERSON_HOSTS": "serve", "MCP_APP_HACK_ORGANISER": "on", "MCP_APP_HACK_JUDGE": "on", "NOTIFY_WORKERS": "1"}
    log = open(os.path.join(RUN, "old-server.log"), "w")
    p = subprocess.Popen([BIN], env=env, stdout=log, stderr=log, start_new_session=True)
    for _ in range(90):
        try:
            res, _ = replay.Runner(PORT).send("GET", HOST, "/healthz")
            if res.status == 200:
                return p
        except OSError:
            pass
        time.sleep(1)
    raise SystemExit("the old server did not start; see .run/old-server.log")


r = replay.Runner(PORT)
problems = []


def call(method, path, who, body=None, need=True, ctype=None):
    res, data = r.send(method, HOST, path, who, body, ctype)
    try:
        v = json.loads(data)
    except ValueError:
        v = {"text": data[:200].decode("utf-8", "replace")}
    if res.status >= 300:
        msg = "%s %s as %s: %d %s" % (method, path, who, res.status, json.dumps(v)[:300])
        if need:
            raise SystemExit(msg)
        problems.append(msg)
        print("not seeded:", msg, flush=True)
    return v


def tool(who, name, args, need=True):
    v = call("POST", "/mcp", who, {"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": {"name": name, "arguments": args}})
    res = v.get("result", {})
    if res.get("isError") or "error" in v:
        msg = "tool %s as %s: %s" % (name, who, json.dumps(v)[:300])
        if need:
            raise SystemExit(msg)
        problems.append(msg)
    return res.get("structuredContent", res)


def zipped(files):
    import io, zipfile
    buf = io.BytesIO()
    with zipfile.ZipFile(buf, "w") as z:
        for name, text in files.items():
            z.writestr(zipfile.ZipInfo(name, (2020, 1, 1, 0, 0, 0)), text)
    return buf.getvalue()


PNG = base64.b64decode("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==")

# Who signs up (by password, the one way a script can), and what each becomes
# by SQL afterwards: an email sign-up (a real person), or a key-only account.
PEOPLE = (("org", "Olu", "olu@example.com"), ("co", "Cora", "cora@example.com"), ("ann", "Ann", "ann@example.com"),
          ("bob", "Bob", "bob@example.com"), ("jo", "Jo", "jo@example.com"), ("sam", "Sam", "sam@example.com"),
          ("app", "Apu", "apu@example.com"), ("gia", "Gia", "gia@example.com"), ("op", "Opal", "opal@example.com"),
          ("out", "Otto", None))


def event(slug, title, who):
    call("POST", "/v1/hack/events", who, {"slug": slug, "title": title, "organiser_name": "Olu", "contact_email": "olu@example.com",
                                          "purpose": "Testing", "time_zone": "Europe/London", "expected_participants": 30,
                                          "starts_at": "2027-01-10", "ends_at": "2027-01-11"})
    call("POST", "/v1/hack/events/%s/stage" % slug, who, {"stage": "open"})
    o = call("GET", "/v1/hack/events/" + slug, who)["organiser"]
    return o["join_url"].rstrip("/").split("/")[-1], o["judge_url"].rstrip("/").split("/")[-1]


def team_of(slug, tslug):
    return psql("SELECT t.id FROM event_teams t JOIN events e ON e.id = t.event_id WHERE e.slug = '%s' AND t.slug = '%s'" % (slug, tslug))


def seed():
    ids = {}
    for who, name, _ in PEOPLE:
        v = call("POST", "/v1/auth/password/signup", "anon", {"username": who + "-fx", "password": "correct-horse-" + who + "-fx"})
        r.keys[who], ids[who] = v["api_key"], v["id"]
        call("PATCH", "/v1/me", who, {"display_name": name}, need=False)

    # hackherthon-demo, carried, to results.
    D = "/v1/hack/events/hackherthon-demo"
    join, judge = event("hackherthon-demo", "Hackherthon Demo", "org")
    call("PATCH", D, "org", {"about": "A demo night.", "rules": "Be kind.", "prizes": "Mugs", "accent_color": "teal", "tagline": "Build a thing"}, need=False)
    call("PUT", D + "/content", "org", {"faq": [{"question": "Food?", "answer": "Yes"}], "schedule": [{"title": "Doors", "start_at": "2027-01-10T18:00:00Z", "end_at": "2027-01-10T19:00:00Z"}],
                                       "sponsors": [{"name": "Acme", "url": "https://acme.example.com"}]}, need=False)
    call("PUT", D + "/tracks", "org", {"tracks": [{"slug": "health", "name": "Health", "challenge": "Clinics", "prize": "A cup"}, {"slug": "climate", "name": "Climate"}]}, need=False)
    call("PUT", D + "/icon", "org", PNG, need=False, ctype="image/png")
    inv = call("POST", D + "/organiser-invite", "org", {})
    code = (inv.get("url") or inv.get("invite_url") or "").rstrip("/").split("/")[-1]
    call("POST", "/v1/hack/organiser/" + code, "co", {"accept_coc": True}, need=False)
    for who, name in (("ann", "Ann"), ("bob", "Bob")):
        call("POST", "/v1/hack/join/" + join, who, {"accept_coc": True, "display_name": name, "city": "Leeds", "country": "GB",
                                                     "age_range": "25_34", "gender": "woman"})
    call("POST", "/v1/hack/judge/" + judge, "jo", {"accept_coc": True, "display_name": "Jo"})
    call("POST", "/v1/hack/judge/" + judge, "sam", {"accept_coc": True, "display_name": "Sam"})
    t = call("POST", D + "/teams", "ann", {"name": "Near's Team"})
    tslug = (t.get("team") or t)["slug"]
    tid = team_of("hackherthon-demo", tslug)
    call("POST", D + "/teams/join", "bob", {"code": psql("SELECT code FROM event_teams WHERE id = '%s'" % tid)})
    call("PUT", D + "/team/members/%s/admin" % ids["bob"], "ann", {"admin": True}, need=False)
    call("PUT", D + "/team/track", "ann", {"track": "health"}, need=False)
    call("POST", D + "/team/messages", "ann", {"text": "Can we use our own API?"}, need=False)
    call("POST", D + "/team-messages", "org", {"team_ids": [tid], "text": "Yes you can."}, need=False)
    call("POST", D + "/announcements", "org", {"title": "Welcome", "body": "Doors at six.", "email_participants": False, "pinned": True}, need=False)
    call("PUT", D + "/rubric", "org", {"criteria": [{"name": "Idea", "weight": 60, "max_points": 5}, {"name": "Build", "weight": 40, "max_points": 5}]}, need=False)
    call("PATCH", D + "/judging/settings", "org", {"assignment_mode": "manual", "judges_per_team": 1, "public_scores": True}, need=False)
    call("POST", D + "/stage", "org", {"stage": "building"})
    call("PUT", D + "/entry", "ann", {"title": "Clinic Queue", "tagline": "Shorter waits.", "problem": "Queues.", "audience": "Clinics",
                                     "tools": ["Claude"], "maturity": "working", "video_url": "https://youtu.be/dQw4w9WgXcQ"})
    call("PUT", D + "/entry/screenshot", "ann", PNG, need=False, ctype="image/png")
    # The team site: two versions, then saved data of each kind, and a webhook.
    site = "/v1/sites/%s?owner=hackherthon-demo&create=1" % tslug
    call("PUT", site, "ann", zipped({"index.html": "<!doctype html><title>Near</title><p>one</p>"}), ctype="application/zip")
    call("PUT", site, "bob", zipped({"index.html": "<!doctype html><title>Near</title><p>two</p>", "css/a.css": "p{}"}), ctype="application/zip")
    own = {"site": tslug, "owner": "hackherthon-demo"}
    read = {"version": 1, "policies": [{"name": "read", "command": "read", "using": "true"}]}
    tool("ann", "storage_set_resource", dict(own, name="prefs", body={"kind": "kv", "rules": read}), need=False)
    tool("ann", "storage_put_kv", dict(own, name="prefs", key="theme", value={"dark": True}), need=False)
    tool("ann", "storage_set_resource", dict(own, name="guestbook", body={"kind": "sqlite", "rules": read}), need=False)
    tool("ann", "storage_sql_schema", dict(own, name="guestbook", sql="CREATE TABLE notes (id INTEGER PRIMARY KEY, body TEXT)"), need=False)
    tool("ann", "storage_sql_execute", dict(own, name="guestbook", sql="INSERT INTO notes (body) VALUES ('hello')"), need=False)
    tool("ann", "storage_set_resource", dict(own, name="photos", body={"kind": "files", "rules": read}), need=False)
    tool("ann", "storage_put_file", dict(own, name="photos", path="a.png", content_base64=base64.b64encode(PNG).decode(), content_type="image/png"), need=False)
    call("POST", "/v1/sites/%s/notifications?owner=hackherthon-demo" % tslug, "ann",
         {"url": "https://example.com/near-hook", "events": ["record.added"], "label": "near"}, need=False)
    call("POST", D + "/entry/submit", "ann", {}, need=False)
    call("PUT", D + "/assignments", "org", {"assignments": [{"judge_id": ids["jo"], "team_id": tid}, {"judge_id": ids["sam"], "team_id": tid}]}, need=False)
    call("PATCH", D, "org", {"gallery_open": True, "submissions_public": True}, need=False)
    call("PUT", D + "/voting", "org", {"enabled": True, "opens_at": "2020-01-01T00:00:00Z", "closes_at": "2099-01-01T00:00:00Z", "eligibility": "all_signed_in"}, need=False)
    call("PUT", D + "/vote", "app", {"team": tslug}, need=False)
    call("POST", D + "/stage", "org", {"stage": "closed"})
    call("POST", D + "/stage", "org", {"stage": "judging"})
    rub = call("GET", D + "/rubric", "jo")
    for who, pts in (("jo", 4), ("sam", 3)):
        call("PUT", D + "/judge/scores/" + tid, who, {"scores": [{"criterion_id": c["id"], "points": pts} for c in rub.get("criteria", [])],
                                                     "comment": "Lovely" if who == "jo" else "Nice"}, need=False)
    call("POST", D + "/stage", "org", {"stage": "results"})
    call("POST", D + "/results/publish", "org", {}, need=False)

    # hackherthon-2026, carried, open with approval.
    N = "/v1/hack/events/hackherthon-2026"
    join2, _ = event("hackherthon-2026", "Hackherthon 2026", "org")
    call("PUT", N + "/registration", "org", {"questions": [{"id": "why", "prompt": "Why join?", "required": True}], "approval_required": True}, need=False)
    call("PATCH", N + "/directory", "org", {"listed": True}, need=False)
    call("POST", "/v1/hack/join/" + join2, "ann", {"accept_coc": True, "display_name": "Ann", "answers": {"why": "fun"}, "city": "Leeds"}, need=False)
    call("POST", N + "/apply", "app", {"accept_coc": True, "display_name": "Apu", "answers": {"why": "learn"}, "country": "GB"}, need=False)
    call("POST", N + "/applications/%s/decision" % ids["ann"], "org", {"decision": "approved"}, need=False)
    call("POST", N + "/teams", "ann", {"name": "Geng Gurlz"}, need=False)
    call("POST", N + "/organiser-invite", "org", {}, need=False)
    call("PATCH", "/v1/hack/preferences", "org", {"theme": "dark", "email_updates": False}, need=False)

    # city-night, carried by the rule: Gia organises it; ends in "Entries closed".
    C = "/v1/hack/events/city-night"
    join3, _ = event("city-night", "City Night", "gia")
    call("POST", "/v1/hack/join/" + join3, "bob", {"accept_coc": True, "display_name": "Bob"})
    call("POST", "/v1/hack/join/" + join3, "sam", {"accept_coc": True, "display_name": "Sam"})
    call("POST", C + "/stage", "gia", {"stage": "building"})
    call("POST", C + "/teams", "bob", {"name": "Late Owls"})
    call("POST", C + "/teams", "sam", {"name": "Night Owls"})
    call("PUT", C + "/entry", "bob", {"title": "Bus Times", "tagline": "When is the bus.", "problem": "Waiting.", "audience": "Riders",
                                     "tools": ["Claude"], "maturity": "concept"}, need=False)
    call("POST", C + "/stage", "gia", {"stage": "closed"})

    # smoke-night, left behind: Otto, a key-only test account, organises it.
    S = "/v1/hack/events/smoke-night"
    event("smoke-night", "Smoke Night", "out")
    call("POST", S + "/stage", "out", {"stage": "building"}, need=False)
    return ids, tslug, tid


def sql_extras(ids):
    """What no route makes: email sign-ups, the operator, key-only accounts, an app connection, rows of each table."""
    for who, _, email in PEOPLE:
        if email:
            psql("UPDATE users SET username = '%s', signup_method = 'email' WHERE id = '%s'" % (email, ids[who]))
    psql("UPDATE users SET username = 'e2e-fx-organiser', signup_method = 'issued', event_account = true WHERE id = '%s'" % ids["out"])
    psql("UPDATE users SET is_admin = true WHERE id = '%s'" % ids["op"])
    keys = {}
    for n in ("01", "02"):
        key = "shk_fixture_issued_%s_0123456789abcdef" % n
        uid = psql("INSERT INTO users (username, display_name, signup_method, event_account) VALUES ('e2e-fx-participant-%s', 'Fixture %s', 'issued', true) RETURNING id" % (n, n)).splitlines()[0]
        psql("INSERT INTO api_keys (key_hash, user_id, name, last4, scope) VALUES (encode(sha256('%s'), 'hex'), '%s', 'event account', right('%s', 4), 'full')" % (key, uid, key))
        keys[n] = {"id": uid, "key": key}
    # Gia's agent key (carried) beside her hidden sign-in key (not carried).
    psql("INSERT INTO api_keys (key_hash, user_id, name, last4, scope) VALUES (encode(sha256('shk_fixture_agent_gia'), 'hex'), '%s', 'agent sign-in', '_gia', 'full')" % ids["gia"])
    psql("INSERT INTO oauth_clients (client_id, client_name, redirect_uris, token_endpoint_auth_method, pkce_required, dynamic) VALUES "
         "('fx-claude', 'Claude', '{https://claude.ai/api/mcp/auth_callback}', 'none', true, true), "
         "('https://simple-hack.app/.well-known/muse-client.json', 'Meta Muse', '{https://agent.meta.ai/api/hatch/oauth/callback}', 'none', true, false), "
         "('fx-unused', 'Nobody', '{https://example.com/cb}', 'none', true, true) ON CONFLICT (client_id) DO NOTHING")
    refresh = "shr_fixture_refresh_0123456789abcdef0123"
    psql("INSERT INTO oauth_grants (id, user_id, client_id, scope, resource, device, created_at, last_used_at) VALUES "
         "('e0000000-0000-0000-0000-000000000001', '%(org)s', 'fx-claude', 'sites events', 'https://simple-hack.app/mcp', 'Firefox on Linux', now() - interval '3 days', now() - interval '3 days'), "
         "('e0000000-0000-0000-0000-000000000002', '%(org)s', 'fx-claude', 'sites events', 'https://simple-hack.app/mcp', 'Chrome on Mac', now() - interval '1 day', now()), "
         "('e0000000-0000-0000-0000-000000000003', '%(org)s', 'https://simple-hack.app/.well-known/muse-client.json', 'sites events', 'https://simple-hack.app/mcp', '', now(), now()), "
         "('e0000000-0000-0000-0000-000000000004', '%(out)s', 'fx-claude', 'sites events', 'https://simple-hack.app/mcp', '', now(), now())" % ids)
    psql("INSERT INTO oauth_tokens (token_hash, grant_id, kind, expires_at, used_at) VALUES "
         "(encode(sha256('%s'), 'hex'), 'e0000000-0000-0000-0000-000000000002', 'refresh', now() + interval '60 days', NULL), "
         "(encode(sha256('shr_used'), 'hex'), 'e0000000-0000-0000-0000-000000000002', 'refresh', now() + interval '60 days', now()), "
         "(encode(sha256('sha_access'), 'hex'), 'e0000000-0000-0000-0000-000000000002', 'access', now() + interval '1 hour', NULL), "
         "(encode(sha256('shr_old'), 'hex'), 'e0000000-0000-0000-0000-000000000001', 'refresh', now() - interval '1 day', NULL)" % refresh)
    demo = "(SELECT id FROM events WHERE slug = 'hackherthon-demo')"
    team = "(SELECT t.id FROM event_teams t WHERE t.event_id = %s AND t.slug = 'near-s-team')" % demo
    city = "(SELECT id FROM events WHERE slug = 'city-night')"
    # Sam left judging: a former judge, whose score keeps counting.
    psql("DELETE FROM event_members WHERE event_id = %s AND user_id = '%s'" % (demo, ids["sam"]))
    psql("DELETE FROM event_assignments WHERE event_id = %s AND judge_id = '%s'" % (demo, ids["sam"]))
    psql("INSERT INTO event_former_judges (event_id, user_id, display_name, role, counted_team_ids, left_at) VALUES (%s, '%s', 'Sam', 'judge', ARRAY[%s], now() - interval '1 day')" % (demo, ids["sam"], team))
    psql("INSERT INTO event_announcement_deliveries (announcement_id, user_id, recipient, sent_at, attempted_at) "
         "SELECT a.id, '%s', 'ann@example.com', now() - interval '1 hour', now() - interval '1 hour' FROM event_announcements a WHERE a.event_id = %s" % (ids["ann"], demo))
    psql("INSERT INTO event_entry_reminders (event_id, team_id, kind, deadline, sent_at) VALUES (%s, %s, '1440m', now() - interval '2 days', now() - interval '3 days')" % (demo, team))
    psql("INSERT INTO event_judge_reminders (event_id, user_id, kind, deadline, sent_at) VALUES (%s, '%s', '1440m', now() - interval '1 day', now() - interval '2 days')" % (demo, ids["jo"]))
    psql("INSERT INTO event_conflicts (event_id, judge_id, team_id, declared_by) VALUES (%s, '%s', %s, 'organiser')" % (demo, ids["co"], team))
    psql("INSERT INTO event_track_panels (event_id, track_id, judge_id) SELECT %s, id, '%s' FROM event_tracks WHERE event_id = %s AND slug = 'health'" % (demo, ids["jo"], demo))
    psql("INSERT INTO hack_assistant_usage (user_id, day, questions) VALUES ('%s', current_date, 3)" % ids["org"])
    psql("INSERT INTO hack_assistant_spend (month, cost_micro_usd) VALUES (date_trunc('month', now())::date, 12345)")
    psql("INSERT INTO event_team_requests (event_id, team_id, user_id, kind, created_by) SELECT t.event_id, t.id, '%s', 'request', '%s' "
         "FROM event_teams t JOIN events e ON e.id = t.event_id WHERE e.slug = 'hackherthon-2026'" % (ids["app"], ids["app"]))
    psql("INSERT INTO site_viewers (site_id, email) SELECT s.id, x.e FROM sites s, (VALUES ('Eve@Example.com'), ('olu@example.com')) x(e) "
         "WHERE s.name = 'near-s-team'")
    psql("INSERT INTO event_notices (event_id, user_id, kind, team_id) SELECT %s, '%s', 'team_message', %s" % (demo, ids["bob"], team))
    psql("INSERT INTO event_notices (event_id, user_id, kind, team_id, seen_at) SELECT %s, '%s', 'team_message', %s, now()" % (demo, ids["ann"], team))
    # The built-in demographic answers (the join link does not take them) and an organiser question's answer.
    psql("UPDATE event_members SET city = 'Leeds', country = 'GB', age_range = '25_34', gender = 'woman' WHERE event_id = %s AND role = 'participant'" % demo)
    psql("UPDATE event_members SET signup_answers = '[{\"id\": \"why\", \"prompt\": \"Why join?\", \"answer\": \"fun\"}]' "
         "WHERE user_id = '%s' AND event_id = (SELECT id FROM events WHERE slug = 'hackherthon-2026')" % ids["ann"])
    # city-night: entries closed two days ago; Late Owls had extra time past it; Night Owls' slug holds "--".
    psql("UPDATE events SET submission_deadline = now() - interval '3 days', closed_at = now() - interval '2 days' WHERE id = %s" % city)
    psql("UPDATE event_teams SET deadline_override = now() + interval '1 day' WHERE event_id = %s AND slug = 'late-owls'" % city)
    psql("UPDATE event_teams SET slug = 'night--owls' WHERE event_id = %s AND slug = 'night-owls'" % city)
    psql("UPDATE event_members SET looking = true, looking_intro = 'I draw.' WHERE event_id = %s AND user_id = '%s'" % (city, ids["sam"]))
    return keys, refresh


def main():
    build()
    p = start()
    try:
        ids, tslug, tid = seed()
    finally:
        os.killpg(p.pid, 15)
        p.wait()
    issued, refresh = sql_extras(ids)
    fx = {"ids": ids, "team": tslug, "team_id": tid, "issued": issued, "refresh": refresh, "client": "fx-claude",
          "emails": {who: email for who, _, email in PEOPLE if email}}
    dump = subprocess.run(["docker", "exec", "sh-next-test", "pg_dump", "-U", "postgres", "--no-owner", "--no-privileges", "--inserts", DB],
                          check=True, capture_output=True).stdout
    # Plain SQL a database/sql Exec runs: no psql meta-commands.
    dump = b"\n".join(line for line in dump.split(b"\n") if not line.startswith(b"\\"))
    with open(os.path.join(HERE, "old.sql.gz"), "wb") as raw, gzip.GzipFile(fileobj=raw, mode="wb", mtime=0) as f:
        f.write(dump)
    with tarfile.open(os.path.join(HERE, "old-data.tar.gz"), "w:gz") as t:
        t.add(os.path.join(RUN, "data"), arcname="data")
    json.dump(fx, open(os.path.join(HERE, "fixture.json"), "w"), indent=1, sort_keys=True)
    subprocess.run(["docker", "exec", "sh-next-test", "psql", "-U", "postgres", "-qc", "DROP DATABASE IF EXISTS %s WITH (FORCE)" % DB], check=True)
    shutil.rmtree(RUN, ignore_errors=True)
    os.remove(BIN)
    for m in problems:
        print("not seeded:", m)
    print("fixture written (%d steps not seeded)" % len(problems))


if __name__ == "__main__":
    main()
