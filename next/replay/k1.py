"""K1: the fixed request list for Simple Host (replay.py record). Every platform
route with a seeded account, team, site and saved-data fixture, as the owner, a
team member, a stranger, a visitor and nobody; tools/list and a call of every
tool; old tool names and old routes through compat; the service's own pages and
files; the page helper; gate and status pages; a published site's pages.

People: ops (the operator), ana (owner), ben (member of ana's team studio), sam
(a stranger), vic (a visitor with no handle), zed (deletes his account).
Hosts: sh.test is the platform; ana's sites are <site>--ana.sh.site.
"""
import base64
import hashlib
import os

HERE = os.path.dirname(os.path.abspath(__file__))
DIST = os.path.join(HERE, "..", "web", "dist", "files")
STATIC = os.path.join(HERE, "..", "web", "static", "assets")

VERIFIER = "replay-verifier-0123456789-abcdefghijklmnopqrstuvwxyz"
CHALLENGE = base64.urlsafe_b64encode(hashlib.sha256(VERIFIER.encode()).digest()).rstrip(b"=").decode()
REDIRECT = "https://app.example.com/callback"
FORM = "application/x-www-form-urlencoded"
CSRF = {"X-SH-CSRF": "1"}


def site(name, owner="ana"):
    return name + "--" + owner + ".sh.site"


def get(path, who="anon", host="sh.test", **kw):
    return dict(m="GET", path=path, host=host, **{"as": who}, **kw)


def call(m, path, who, body=None, host="sh.test", **kw):
    d = dict(m=m, path=path, host=host, **{"as": who}, **kw)
    if body is not None:
        d["body"] = body
    return d


def every(path, host="sh.test", whos=("ana", "ben", "sam", "anon")):
    return [get(path, w, host) for w in whos]


STEPS = []
S = STEPS.append
X = STEPS.extend

# --- people, the operator, a team -------------------------------------------
S({"signup": "ops", "email": "ops@example.com", "handle": "ops"})
S({"sql": "UPDATE people SET operator = true WHERE email = 'ops@example.com'"})
S({"signup": "ana", "email": "ana@example.com", "handle": "ana"})
S({"signup": "ben", "email": "ben@example.com", "handle": "ben"})
S({"signup": "sam", "email": "sam@example.com", "handle": "sam"})
S({"signup": "vic", "email": "vic@example.com"})
S({"signup": "zed", "email": "zed@example.com", "handle": "zed"})

# signin routes
X([call("POST", "/v1/auth/code", "anon", {"email": "not-an-email"}),
   call("POST", "/v1/auth/verify", "anon", {"email": "ana@example.com", "code": "000000"}),
   call("POST", "/v1/auth/verify", "anon", {}),
   call("POST", "/v1/auth", "anon", {"email": "ana@example.com"}),
   call("POST", "/v1/auth/reviewer", "anon", {"email": "x@example.com", "password": "nope"}),
   get("/v1/auth/oauth/google?next=/dashboard", "ana@cookie"),
   get("/v1/auth/oauth/company"),
   get("/v1/auth/oauth/google/callback?state=wrong&code=x", "sam@cookie"),
   call("POST", "/v1/auth/signout", "anon"),
   call("POST", "/v1/auth/verify", "anon", {"hop": "nonsense"})])

# keys
X([call("POST", "/v1/keys", "ana", {"name": "second"}, save="ana_key2"),
   call("DELETE", "/v1/keys/{{ana_key2.id}}", "sam"),
   call("DELETE", "/v1/keys/{{ana_key2.id}}", "ana"),
   call("POST", "/v1/keys", "anon", {"name": "x"})])

# teams: ana makes studio and invites ben, who accepts
X([call("POST", "/v1/teams", "ana", {"handle": "studio", "display_name": "The Studio"}, save="studio"),
   call("POST", "/v1/teams", "ana", {"handle": "www"}),
   call("POST", "/v1/teams/studio/invites", "ana", {"email": "ben@example.com"}, save="inv_ben"),
   call("POST", "/v1/teams/studio/invites", "sam", {"email": "sam@example.com"}),
   call("POST", "/v1/invites/{{inv_ben.id}}/accept", "sam", {}),
   call("POST", "/v1/invites/{{inv_ben.id}}/accept", "ben", {}),
   call("POST", "/v1/teams", "ana", {"handle": "tmp-team"}, save="tmp"),
   call("POST", "/v1/teams/tmp-team/invites", "ana", {"email": "sam@example.com"}, save="inv_sam"),
   call("POST", "/v1/invites/{{inv_sam.id}}/accept", "sam", {}),
   call("DELETE", "/v1/teams/tmp-team/members/{{sam_me.id}}", "ben"),
   call("DELETE", "/v1/teams/tmp-team/members/{{sam_me.id}}", "ana"),
   call("DELETE", "/v1/teams/tmp-team", "sam"),
   call("DELETE", "/v1/teams/tmp-team", "ana")])

# --- sites -------------------------------------------------------------------
for name in ["recipes", "bakery", "club", "zine", "gone", "trash"]:
    S(call("PUT", "/v1/sites/" + name, "ana", {"files": {"index.html": "<h1>" + name + "</h1>", "about/index.html": "<p>about " + name + "</p>",
                                                       "style.css": "h1{color:red}"}}))
X([call("PUT", "/v1/sites/recipes?keep_other_files=true", "ana", {"files": {"soup.html": "<p>soup</p>"},
                                                                    "files_base64": {"dot.png": base64.b64encode(b"\x89PNG\r\n\x1a\nfake").decode()}}),
   call("PUT", "/v1/sites/recipes", "ana", {"files": {"_redirects": "/old /soup.html 301\n/bad"}}),
   call("PUT", "/v1/sites/recipes", "ana", {"files": {"../x": "no"}}),
   call("PUT", "/v1/sites/recipes", "ana", {"files": {}}),
   call("PUT", "/v1/sites/recipes", "ana", "not json", ctype="application/json"),
   call("PUT", "/v1/sites/recipes", "sam", {"files": {"index.html": "mine"}}),
   call("PUT", "/v1/sites/recipes", "anon", {"files": {"index.html": "mine"}}),
   call("PUT", "/v1/sites/Bad_Name", "ana", {"files": {"index.html": "x"}}),
   dict(m="PUT", path="/v1/sites/zipped", host="sh.test", zip={"index.html": "<h1>zip</h1>", "img/a.txt": "a", ".env": "SECRET=1"},
        ctype="application/zip", **{"as": "ana"}),
   call("PUT", "/v1/sites/garbage", "ana", "not an archive", ctype="application/octet-stream"),
   # the team's site, published by its member
   call("PUT", "/v1/sites/board?owner=studio", "ben", {"files": {"index.html": "<h1>board</h1>"}}),
   call("PUT", "/v1/sites/board?owner=studio", "sam", {"files": {"index.html": "x"}}),
   call("PUT", "/v1/sites/other?owner=studio", "sam", {"files": {"index.html": "x"}}),
   call("PATCH", "/v1/sites/bakery", "ana", {"access": "passcode", "passcode": "crumb42x"}),
   call("PATCH", "/v1/sites/club", "ana", {"access": "viewers", "viewers": ["ben@example.com", "vic@example.com"]}),
   call("PATCH", "/v1/sites/zine", "ana", {"offline": True}),
   call("PATCH", "/v1/sites/gone?owner=ana", "ops", {"taken_down": True, "reason": "Spam."}),
   call("PATCH", "/v1/sites/gone", "ana", {"taken_down": False}),
   get("/v1/sites/gone", "ana"),
   call("PATCH", "/v1/sites/recipes", "ana", {"listed": True}),
   call("PATCH", "/v1/sites/recipes", "ana", {"access": "bogus"}),
   call("PATCH", "/v1/sites/recipes", "ana", {"access": "passcode"}),
   call("PATCH", "/v1/sites/recipes", "sam", {"listed": False}),
   call("PATCH", "/v1/sites/recipes", "ana", {"live_version": 99}),
   call("PATCH", "/v1/sites/zipped", "ana", {"short_name": "anazip"}),
   call("PATCH", "/v1/sites/zipped", "ana", {"short_name": "www"}),
   call("PATCH", "/v1/sites/zipped", "ana", {"domain": "shop.example.com"}),
   call("PATCH", "/v1/sites/zipped", "ana", {"domain": "x.sh.test"}),
   call("PATCH", "/v1/sites/recipes", "ana", {"notifications": [{"kind": "access"}]}),
   call("PATCH", "/v1/sites/recipes", "ana", {"notifications": [{"kind": "bogus"}]}),
   get("/v1/sites/trash/files", "ana"),
   call("DELETE", "/v1/sites/trash/files/about/index.html", "ana"),
   call("DELETE", "/v1/sites/trash/versions/1", "ana"),
   call("DELETE", "/v1/sites/trash", "sam"),
   call("DELETE", "/v1/sites/trash", "ana"),
   get("/v1/sites?bin=true", "ana"),
   call("PATCH", "/v1/sites/trash", "ana", {"restore": True}),
   call("DELETE", "/v1/sites/trash", "ana")])
for path in ["/v1/sites", "/v1/sites?q=rec", "/v1/sites/recipes", "/v1/sites/recipes?owner=ana", "/v1/sites/board?owner=studio",
             "/v1/sites/club?owner=ana", "/v1/sites/nope", "/v1/sites/zipped", "/v1/sites/recipes/stats", "/v1/sites/recipes/stats?days=7",
             "/v1/sites/recipes/files/index.html?owner=ana", "/v1/sites/recipes/files/dot.png?owner=ana",
             "/v1/sites/recipes/files/missing.html?owner=ana", "/v1/sites/club/files/index.html?owner=ana",
             "/v1/sites/zine/files/index.html?owner=ana", "/v1/sites/gone?owner=ana"]:
    X(every(path))
X(every("/v1/sites/zine?owner=ana", whos=("ops",)))

# upload links
X([call("POST", "/v1/sites/recipes/upload-links", "ana", {"kind": "archive"}, save="up_arch"),
   call("POST", "/v1/sites/recipes/upload-links", "ana", {"kind": "files", "namespace": "photos", "public": True}, save="up_files"),
   call("POST", "/v1/sites/recipes/upload-links", "ana", {"kind": "bogus"}),
   call("POST", "/v1/sites/recipes/upload-links", "sam", {"kind": "archive"}),
   get("/v1/uploads/{{up_arch.url}}".replace("{{up_arch.url}}", "nonsense")),
   get("/upload/whatever"),
   dict(m="PUT", path="/v1/uploads/nonsense", host="sh.test", zip={"index.html": "up"}, ctype="application/zip", **{"as": "anon"})])

# --- saved data ---------------------------------------------------------------
NS = "/v1/sites/recipes/storage/sqlite/guest/"
X([call("POST", NS + "execute", "ana", {"sql": "CREATE TABLE entries (id INTEGER PRIMARY KEY, body TEXT, visitor_id TEXT)"}),
   call("POST", NS + "execute", "ana", {"sql": "INSERT INTO entries (body) VALUES (?)", "params": ["first"]}),
   call("POST", NS + "execute?owner=ana", "sam", {"sql": "DROP TABLE entries"}),
   call("POST", NS + "query", "ana", {"sql": "SELECT * FROM entries"}),
   call("POST", NS + "query", "ana", {"sql": "DELETE FROM entries"}),
   call("POST", NS + "schema", "ana", {}),
   call("PUT", "/v1/sites/recipes/storage/guest/rules", "ana", {"rules": {
       "entries": {"version": 1, "policies": [{"name": "read", "command": "read", "using": "true"}, {"name": "add", "command": "add", "check": "auth.id != null"},
                                              {"name": "own", "command": "edit", "using": "visitor_id = auth.id"}]},
       "_values": {"version": 1, "policies": [{"name": "read", "command": "read", "using": "true"}]},
       "_files": {"version": 1, "policies": [{"name": "read", "command": "read", "using": "true"}]}}}),
   call("PUT", "/v1/sites/recipes/storage/guest/rules", "ana", {"rules": {"entries": {"version": 1, "policies": [{"name": "r", "command": "read", "using": "nonsense((("}]}}}),
   call("PUT", "/v1/sites/recipes/storage/guest/rules?owner=ana", "sam", {"rules": {}}),
   call("POST", NS + "tables/entries/rows", "ana", {"body": "from ana"}, save="row1"),
   call("POST", NS + "tables/entries/rows?owner=ana", "vic", {"body": "from vic"}),
   call("POST", NS + "tables/entries/rows?owner=ana", "anon", {"body": "from nobody"}),
   get(NS + "tables/entries/rows?owner=ana&owner=ana", "ana"), get(NS + "tables/entries/rows?limit=1&owner=ana&owner=ana", "vic"), get(NS + "tables/entries/rows?owner=ana&owner=ana", "anon"),
   get(NS + "tables/entries/rows/1", "ana"), get(NS + "tables/entries/rows/999", "ana"),
   call("PATCH", NS + "tables/entries/rows/1", "ana", {"body": "changed"}),
   call("PATCH", NS + "tables/entries/rows/1?owner=ana", "vic", {"body": "vic changes"}),
   call("DELETE", NS + "tables/entries/rows/1?owner=ana", "vic"),
   call("PUT", "/v1/sites/recipes/storage/kv/guest/keys/today", "ana", {"value": {"soup": "leek"}}),
   call("PUT", "/v1/sites/recipes/storage/kv/guest/keys/today?owner=ana", "sam", {"value": 1}),
   get("/v1/sites/recipes/storage/kv/guest/keys?owner=ana", "ana"), get("/v1/sites/recipes/storage/kv/guest/keys/today?owner=ana", "anon"),
   get("/v1/sites/recipes/storage/kv/guest/keys/missing", "ana"),
   dict(m="PUT", path="/v1/sites/recipes/storage/files/guest/objects/menu/a.txt", host="sh.test", body="hello file", ctype="text/plain", **{"as": "ana"}),
   get("/v1/sites/recipes/storage/files/guest/objects?owner=ana", "ana"), get("/v1/sites/recipes/storage/files/guest/objects/menu/a.txt?owner=ana", "anon"),
   call("DELETE", "/v1/sites/recipes/storage/files/guest/objects/menu/a.txt?owner=ana", "sam"),
   call("DELETE", "/v1/sites/recipes/storage/kv/guest/keys/today?owner=ana", "sam"),
   # the same routes on the site's own address, as its pages call them
   get("/v1/sites/recipes/storage/sqlite/guest/tables/entries/rows", "anon", site("recipes")),
   call("POST", "/v1/sites/recipes/storage/sqlite/guest/tables/entries/rows", "vic@cookie", {"body": "page"}, site("recipes"), headers=CSRF),
   get("/v1/sites/recipes/storage/kv/guest/keys/today", "anon", site("recipes")),
   get("/v1/sites/recipes/storage/files/guest/objects", "anon", site("recipes")),
   get("/v1/sites/club/storage/kv/guest/keys", "anon", site("club")),
   get("/v1/sites/zine/storage/kv/guest/keys", "anon", site("zine")),
   get("/v1/sites/gone/storage/kv/guest/keys", "anon", site("gone"))])
X(every("/v1/sites/recipes", whos=("ana",)))
for topic in ["inbox", "public", "personal", "comments", "portal", "gallery", "nope"]:
    S(get("/v1/recipes/" + topic + "?site=recipes"))
S(get("/v1/recipes/inbox"))

# --- account routes ----------------------------------------------------------
X(every("/v1/me", whos=("ana", "ben", "vic", "ops", "anon")))
X([call("PATCH", "/v1/owners/me", "ana", {"display_name": "Ana"}),
   call("PATCH", "/v1/owners/studio", "ben", {"display_name": "Studio B"}),
   call("PATCH", "/v1/owners/studio", "sam", {"display_name": "Mine"}),
   call("PATCH", "/v1/owners/me", "ana", {"home_site": "nope"}),
   call("PATCH", "/v1/owners/me", "ana", {"handle": "Bad Handle"}),
   call("PATCH", "/v1/owners/me", "anon", {"display_name": "x"}),
   call("POST", "/v1/me/push", "ana", {"endpoint": "https://push.example.com/x", "name": "Phone"}),
   call("DELETE", "/v1/me/push/1", "ana"),
   call("POST", "/v1/me/export", "ana", {}, mail_to="ana@example.com"),
   call("POST", "/v1/me/export", "anon", {}),
   get("/v1/exports/nonsense"),
   call("DELETE", "/v1/me/apps/00000000-0000-0000-0000-000000000000", "ana"),
   call("POST", "/v1/reports", "anon", {"url": "https://recipes--ana.sh.site/", "reason": "Asks for bank details."}),
   call("POST", "/v1/reports", "anon", {"url": "", "reason": ""})])

# --- operator ----------------------------------------------------------------
for path in ["/v1/admin/overview", "/v1/admin/overview?range=7d", "/v1/admin/people", "/v1/admin/sites", "/v1/admin/compat"]:
    X(every(path, whos=("ops", "ana")))
X([call("POST", "/v1/admin/people", "ops", {"email": "new@example.com"}),
   call("PATCH", "/v1/admin/people/{{sam_me.id}}", "ana", {"suspended": True}),
   call("PATCH", "/v1/admin/people/{{zed_me.id}}", "ops", {"suspended": True, "reason": "Test."}),
   get("/v1/me", "zed"),
   call("PATCH", "/v1/admin/people/{{zed_me.id}}", "ops", {"suspended": False})])

# --- the connector (OAuth) and MCP -------------------------------------------
X([get("/.well-known/oauth-protected-resource/mcp"), get("/.well-known/oauth-authorization-server"), get("/oauth/clients/meta-muse.json"),
   call("POST", "/oauth/register", "anon", {"client_name": "Replay App", "redirect_uris": [REDIRECT], "token_endpoint_auth_method": "none"}, save="client"),
   call("POST", "/oauth/register", "anon", {"client_name": "Bad", "redirect_uris": ["javascript:alert(1)"]}),
   call("POST", "/oauth/register", "anon", {"client_name": "Secret", "redirect_uris": [REDIRECT]}),
   get("/oauth/authorize?client_id={{client.client_id}}&redirect_uri=" + REDIRECT + "&response_type=code&state=s1&code_challenge=" + CHALLENGE +
       "&code_challenge_method=S256&scope=sites", "anon"),
   get("/oauth/authorize?client_id={{client.client_id}}&redirect_uri=" + REDIRECT + "&response_type=code&state=s1&code_challenge=" + CHALLENGE +
       "&code_challenge_method=S256&scope=sites", "ana@cookie"),
   get("/oauth/authorize?client_id=unknown&redirect_uri=" + REDIRECT + "&response_type=code", "ana@cookie"),
   get("/oauth/authorize?client_id={{client.client_id}}&redirect_uri=https://evil.example.com/&response_type=code", "ana@cookie"),
   call("POST", "/oauth/authorize", "ana@cookie", "client_id={{client.client_id}}&redirect_uri=" + REDIRECT + "&state=s1&code_challenge=" + CHALLENGE +
        "&scope=sites&decision=approve", ctype=FORM, headers={"Origin": "https://evil.example.com"}),
   call("POST", "/oauth/authorize", "ana@cookie", "client_id={{client.client_id}}&redirect_uri=" + REDIRECT + "&state=s1&code_challenge=" + CHALLENGE +
        "&scope=sites&decision=approve", ctype=FORM, headers={"Origin": "https://sh.test", "X-SH-CSRF": "1"}, save="authz"),
   call("POST", "/oauth/token", "anon", "grant_type=authorization_code&client_id={{client.client_id}}&code={{authz.code}}&redirect_uri=" + REDIRECT +
        "&code_verifier=" + VERIFIER, ctype=FORM, save="ana_token"),
   call("POST", "/oauth/token", "anon", "grant_type=refresh_token&client_id={{client.client_id}}&refresh_token={{ana_token.refresh_token}}", ctype=FORM,
        save="ana_token"),
   call("POST", "/oauth/token", "anon", "grant_type=password&client_id={{client.client_id}}", ctype=FORM),
   call("POST", "/oauth/token", "anon", "grant_type=refresh_token&client_id=nobody", ctype=FORM),
   get("/v1/me", "ana@bearer"),
   call("POST", "/mcp", "anon", {"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": {}}),
   call("POST", "/mcp", "ana", "{broken", ctype="application/json"),
   call("POST", "/mcp", "ana", {"jsonrpc": "2.0", "method": "notifications/initialized"}),
   get("/mcp", "anon"),
   dict(m="GET", path="/mcp", host="sh.test", stream=2.5, headers={"Last-Event-ID": "0"}, **{"as": "ana"})])
X([{"rpc": "initialize", "params": {"protocolVersion": "2025-03-26"}, "as": "ana@bearer"},
   {"rpc": "initialize", "params": {"protocolVersion": "1999-01-01"}},
   {"rpc": "ping"}, {"rpc": "tools/list"}, {"rpc": "tools/list", "as": "ops"}, {"rpc": "resources/list"},
   {"rpc": "resources/templates/list"}, {"rpc": "nonsense/method"},
   {"rpc": "resources/read", "params": {"uri": "ui://simple-host/nope"}}])
for screen in ["my-sites", "dashboard", "photo-picker", "passcode"]:
    S({"rpc": "resources/read", "params": {"uri": "ui://simple-host/" + screen}})

# every tool, once or more
T = lambda tool, args=None, who="ana", note="", save=None: S({"tool": tool, "args": args or {}, "as": who, "note": note, "save": save})
T("who_am_i")
T("who_am_i", {"include_email": True}, note="emails")
T("who_am_i", who="ana@bearer", note="app token")
T("update_account", {"display_name": "Ana Tool"})
T("update_account", {"owner": "studio", "display_name": "Studio T"}, who="sam", note="stranger")
T("create_team", {"handle": "crew", "display_name": "Crew"})
T("invite_to_team", {"team": "crew", "email": "sam@example.com"})
T("accept_invite", {"team": "crew"}, who="sam")
T("accept_invite", {"team": "nope"}, who="sam", note="none waiting")
T("remove_from_team", {"team": "crew", "email": "sam@example.com"})
T("remove_from_team", {"team": "crew", "email": "nobody@example.com"}, note="not a member")
T("delete_team", {"team": "crew"})
T("list_sites")
T("list_sites", {"q": "rec"}, note="search")
T("list_sites", {"bin": True}, note="bin")
T("list_sites", who="ben", note="member")
T("get_site", {"site": "recipes"})
T("get_site", {"site": "club", "include_emails": True}, note="emails")
T("get_site", {"site": "https://recipes--ana.sh.site/"}, who="sam", note="by address")
T("get_site", {"site": "board", "owner": "studio"}, who="ben", note="team")
T("get_site", {}, note="no site")
T("publish_site", {"site": "notes", "files": {"index.html": "<h1>notes</h1>"}})
T("publish_site", {"site": "notes", "files": {"b.html": "b"}, "keep_other_files": True}, note="keep")
T("publish_site", {"site": "notes", "files_base64": {"c.txt": base64.b64encode(b"c").decode()}, "keep_other_files": True}, note="base64")
T("create_upload_link", {"site": "notes"})
T("create_upload_link", {"site": "notes", "namespace": "docs"}, note="namespace")
T("create_site_upload_link", {"site": "notes"})
T("read_site_file", {"site": "notes", "path": "index.html"})
T("read_site_file", {"site": "recipes", "path": "dot.png"}, note="binary")
T("read_site_file", {"site": "notes", "path": "missing.html"}, note="missing")
T("take_site_offline", {"site": "notes"})
T("put_site_online", {"site": "notes"})
T("set_site_listed", {"site": "notes", "listed": True})
T("rollback_site", {"site": "notes", "version": 1})
T("rollback_site", {"site": "notes", "version": 42}, note="not kept")
T("open_site_to_anyone", {"site": "bakery"})
T("require_passcode", {"site": "bakery"})
T("require_passcode", {"site": "bakery"}, note="again")
T("require_passcode", {"site": "recipes"}, who="sam", note="stranger")
T("allow_only_named_people", {"site": "club", "emails": ["ben@example.com", "vic@example.com"]})
T("add_site_viewers", {"site": "club", "emails": ["dee@example.com"]})
T("remove_site_viewers", {"site": "club", "emails": ["dee@example.com"]})
T("sign_out_site_visitors", {"site": "club"})
T("passcode_screen_open", {"site": "bakery"})
T("passcode_screen_open", {"site": "bakery", "client_key": "bm90LWEta2V5"}, note="bad key")
T("passcode_screen_show", {"site": "bakery", "session": "nonsense"})
T("passcode_screen_set", {"site": "bakery", "session": "nonsense", "nonce": "AAAA", "ciphertext": "AAAA"})
T("passcode_screen_generate", {"site": "bakery", "session": "nonsense"})
T("set_site_address", {"site": "notes", "short_name": "ananotes"})
T("set_site_address", {"site": "notes", "short_name": ""}, note="remove")
T("set_site_address", {"site": "notes", "domain": "notes.example.com"}, note="domain")
T("set_site_address", {"site": "notes", "domain": ""}, note="remove domain")
T("site_stats", {"site": "recipes"})
T("site_stats", {"site": "recipes", "days": 7}, note="7 days")
T("set_notifications", {"site": "recipes", "notifications": [{"kind": "data", "namespace": "guest", "target": "entries"}, {"kind": "access"}]})
T("run_sql", {"site": "notes", "namespace": "book", "sql": "CREATE TABLE b (id INTEGER PRIMARY KEY, name TEXT, visitor_id TEXT)"})
T("run_sql", {"site": "notes", "namespace": "book", "sql": "SELECT 1"}, note="a read")
T("list_tables", {"site": "notes", "namespace": "book"})
T("add_row", {"site": "notes", "namespace": "book", "table": "b", "row": {"name": "Ana"}})
T("add_row", {"site": "notes", "namespace": "book", "table": "b", "row": {"name": "Vic"}}, who="vic", note="visitor")
T("list_rows", {"site": "notes", "namespace": "book", "table": "b"})
T("list_rows", {"site": "notes", "namespace": "book", "table": "b", "where": {"name": "Ana"}, "desc": True, "limit": 1}, note="filtered")
T("read_row", {"site": "notes", "namespace": "book", "table": "b", "id": 1})
T("change_row", {"site": "notes", "namespace": "book", "table": "b", "id": 1, "row": {"name": "Ana B"}})
T("query_sql", {"site": "notes", "namespace": "book", "sql": "SELECT * FROM b WHERE name = ?", "params": ["Ana B"]})
T("query_sql", {"site": "notes", "namespace": "book", "sql": "DELETE FROM b"}, note="not a read")
T("delete_row", {"site": "notes", "namespace": "book", "table": "b", "id": 1})
T("set_value", {"site": "notes", "namespace": "book", "key": "today", "value": {"open": True}})
T("list_values", {"site": "notes", "namespace": "book"})
T("read_value", {"site": "notes", "namespace": "book", "key": "today"})
T("delete_value", {"site": "notes", "namespace": "book", "key": "today"})
T("save_file", {"site": "notes", "namespace": "book", "path": "a/b.txt", "content_base64": base64.b64encode(b"file").decode(), "content_type": "text/plain"})
T("save_file", {"site": "notes", "namespace": "book", "path": "x.txt", "content_base64": "%%%"}, note="bad base64")
T("list_files", {"site": "notes", "namespace": "book"})
T("delete_file", {"site": "notes", "namespace": "book", "path": "a/b.txt"})
T("set_data_rules", {"site": "notes", "namespace": "book", "rules": {"b": {"version": 1, "policies": [{"name": "read", "command": "read", "using": "true"}]}}, "spam_check": False})
for topic in ["inbox", "public", "personal", "comments", "portal", "gallery"]:
    T("get_recipe", {"topic": topic, "site": "notes"}, note=topic)
T("delete_site", {"site": "notes"})
T("restore_site", {"site": "notes"})
T("admin_overview", {"range": "7d"}, who="ops")
T("admin_overview", note="not operator")
T("set_hold", {"site": "gone", "owner": "ana", "taken_down": True, "reason": "Again."}, who="ops")
T("set_hold", {"person": "{{sam_me.id}}", "suspended": False}, who="ops", note="person")
S({"tool": "download_my_data", "as": "ben", "mail_to": "ben@example.com"})
T("no_such_tool", note="unknown")
# old tool names, through compat
T("create_site", {"site": "oldie", "files": {"index.html": "<h1>old</h1>"}})
T("create_site", {"site": "oldie", "files": {"index.html": "again"}}, note="exists")
T("update_site", {"site": "oldie", "files": {"a.html": "a"}})
T("list_versions", {"site": "oldie"})
T("get_site_passcode", {"site": "bakery"})
T("set_site_offline", {"site": "oldie", "offline": True})
T("storage_put_kv", {"site": "oldie", "resource": "kv1", "key": "k", "value": "v"})
T("storage_list_resources", {"site": "oldie"})
T("site_analytics", {"site": "recipes"})
T("find_tools", {"query": "passcode"})
T("run_tool", {"name": "list_sites", "arguments": {}})
T("run_tool", {"name": "list_deleted_sites", "arguments": {}}, note="old inner")
T("run_tool", {"name": "nothing_at_all", "arguments": {}}, note="unknown inner")
T("create_upload_link", {"site": "oldie", "archive": True}, note="old shape")
T("delete_account", who="zed")

# --- pages and files of the platform -----------------------------------------
for path in ["/", "/home", "/install", "/docs", "/terms", "/privacy", "/support", "/llms.txt", "/push-sw.js", "/robots.txt", "/sitemap.xml",
             "/signin", "/signin?next=/dashboard", "/admin", "/dashboard", "/dashboard/recipes", "/index.html", "/sw.js", "/manifest.webmanifest",
             "/pages.css", "/auth.js", "/skills.zip", "/upload/sometoken", "/setup", "/spam-check", "/nope", "/nope/deeper", "/healthz",
             "/v1/nothing", "/v1/sites/recipes/nothing", "/llms.md", "/index.md", "/openapi.json", "/v1/skills", "/v1/skills/simple-host",
             "/v1/push/sw.js", "/v1/sso/signed-out", "/oauth/revoke", "/favicon.ico"]:
    S(get(path))
X([get("/dashboard", "ana@cookie"), call("POST", "/setup", "anon", {"email": "x@example.com", "code": "guess"}),
   call("POST", "/v1/keys/x", "ana"), call("POST", "/oauth/revoke", "anon", "token=x", ctype=FORM),
   get("/v1/sites/recipes/versions", "ana"), get("/v1/sites/recipes?create=1", "ana"),
   dict(m="GET", path="/v1/sites", host="sh.test", headers={"X-Skill-Version": "1.0"}, **{"as": "ana"}),
   call("POST", "/v1/sites/recipes/push/subscribe", "anon", {})])
for root, _, names in sorted(os.walk(DIST)):
    for n in sorted(names):
        rel = os.path.relpath(os.path.join(root, n), DIST)
        if rel.startswith("app/"):
            S(get("/" + rel))
for root, _, names in sorted(os.walk(STATIC)):
    for n in sorted(names):
        S(get("/assets/" + os.path.relpath(os.path.join(root, n), STATIC)))
X([get("/app/missing.js"), get("/assets/missing.css")])

# --- site addresses: pages, gates, status pages, the visitor hop -------------
for host, who in [(site("recipes"), "anon"), (site("bakery"), "anon"), (site("club"), "anon"), (site("club"), "sam@cookie"),
                  (site("zine"), "anon"), (site("gone"), "anon"), (site("zipped"), "anon"), (site("board", "studio"), "anon"),
                  ("anazip.sh.test", "anon"), ("nobody--ana.sh.site", "anon"), ("ana.sh.site", "anon"), ("studio.sh.site", "anon"),
                  ("nobody.sh.site", "anon"), ("www.example.org", "anon")]:
    S(get("/", who, host))
    S(get("/", who, host, headers={"Accept": "text/html"}))
for path in ["/about/", "/about", "/style.css", "/soup.html", "/dot.png", "/missing", "/old", "/_sh/page.js", "/_sh/me", "/sitemap.xml",
             "/.well-known/acme-challenge/x", "/v1/nothing"]:
    S(get(path, "anon", site("recipes")))
X([get("/sitemap.xml", "anon", "ana.sh.site"), get("/robots.txt", "anon", "ana.sh.site")])
# passcode: wrong, then right
X([call("POST", "/_sh/passcode", "vic@cookie", "passcode=wrong&next=/about/", site("bakery"), ctype=FORM),
   call("POST", "/_sh/passcode", "vic@cookie", "passcode=crumb42x&next=/about/", site("bakery"), ctype=FORM),
   get("/about/", "vic@cookie", site("bakery")),
   call("POST", "/_sh/passcode", "vic@cookie", "passcode=x", site("recipes"), ctype=FORM)])
# a named visitor signs in on club through the platform
X([get("/_sh/signin?return=/about/", "ben@cookie", site("club"), save="hop"),
   get("/_sh/signin?return=https://evil.example.com/", "ben@cookie", site("club")),
   call("POST", "/v1/auth/verify", "ben@cookie", {"hop": "{{hop.hop}}"}, headers=CSRF, save="hop2"),
   call("POST", "/v1/auth/verify", "ben@cookie", {"hop": "{{hop.hop}}", "confirm": True}, headers=CSRF, save="hop3"),
   dict(m="GET", url="{{hop3.next}}", **{"as": "ben@cookie"}),
   get("/_sh/signin/return?ticket=forged", "ben@cookie", site("club")),
   get("/about/", "ben@cookie", site("club")), get("/_sh/me", "ben@cookie", site("club")),
   get("/_sh/signin?return=/", "sam@cookie", site("club"), save="hopsam"),
   call("POST", "/v1/auth/verify", "sam@cookie", {"hop": "{{hopsam.hop}}", "confirm": True}, headers=CSRF, save="hopsam2"),
   dict(m="GET", url="{{hopsam2.next}}", **{"as": "sam@cookie"}),
   get("/", "sam@cookie", site("club"), headers={"Accept": "text/html"}),
   call("POST", "/_sh/ask-access", "sam@cookie", "next=/", site("club"), ctype=FORM),
   call("POST", "/_sh/ask-access", "sam@cookie", "next=/", site("club"), ctype=FORM),
   call("POST", "/_sh/signout", "sam@cookie", "next=/", site("club"), ctype=FORM),
   call("POST", "/_sh/signout", "ben@cookie", None, site("club"), headers=CSRF),
   get("/_sh/me", "ben@cookie", site("club"))])
# the events the changes made, as the AI app's stream gives them
S(call("POST", NS + "tables/entries/rows", "ana", {"body": "watched"}))
S(dict(m="GET", path="/mcp", host="sh.test", stream=2.5, headers={"Last-Event-ID": "0"}, **{"as": "ana"}))
X([get("/v1/sites/recipes", "ana"), get("/v1/me", "ana"), get("/v1/sites?bin=true", "ana")])
# sign out, and erase
X([call("POST", "/v1/auth/signout", "vic@cookie", {"everywhere": True}, headers=CSRF), get("/v1/me", "vic@cookie"),
   call("DELETE", "/v1/me", "sam"), get("/v1/me", "sam")])
S({"wait": 3})
X([get("/v1/me", "ben")])

# A second app ("rx", ana's): the well-known forms, redirect rules, the token
# refusals, and reuse of a code or a refresh token, which ends its connection.
def rx_approve(save):
    return call("POST", "/oauth/authorize", "ana@cookie", "client_id={{rx_client.client_id}}&redirect_uri=" + REDIRECT + "&state=s2&code_challenge=" +
                CHALLENGE + "&scope=sites&decision=approve", ctype=FORM, headers={"Origin": "https://sh.test", "X-SH-CSRF": "1"}, save=save)


def rx_code(code, who="{{rx_client.client_id}}", verifier=VERIFIER, redirect=REDIRECT, save=None):
    return call("POST", "/oauth/token", "anon", "grant_type=authorization_code&client_id=" + who + "&code={{" + code + ".code}}&redirect_uri=" +
                redirect + "&code_verifier=" + verifier, ctype=FORM, save=save)


def rx_refresh(token):
    return call("POST", "/oauth/token", "anon", "grant_type=refresh_token&client_id={{rx_client.client_id}}&refresh_token={{" + token + ".refresh_token}}",
                ctype=FORM, save="rx_new")


X([get("/.well-known/oauth-protected-resource"), get("/.well-known/oauth-authorization-server/mcp"),
   call("POST", "/oauth/register", "anon", {"client_name": "Ftp", "redirect_uris": ["ftp://example.com/cb"]}),
   call("POST", "/oauth/register", "anon", {"client_name": "Plain", "redirect_uris": ["http://example.com/cb"]}),
   call("POST", "/oauth/register", "anon", {"client_name": "Loop", "redirect_uris": ["http://127.0.0.1:33418/cb"], "token_endpoint_auth_method": "none"}),
   call("POST", "/oauth/register", "anon", {"client_name": "Cursor", "redirect_uris": ["cursor://anysphere.cursor-mcp/oauth/callback"],
                                            "token_endpoint_auth_method": "none"}),
   call("POST", "/oauth/register", "anon", {"client_name": "Rx", "redirect_uris": [REDIRECT], "token_endpoint_auth_method": "none"}, save="rx_client"),
   rx_approve("rx_a"),
   rx_code("rx_a", who="{{client.client_id}}"),
   rx_code("rx_a", redirect="https://app.example.com/other"),
   rx_approve("rx_b"),
   rx_code("rx_b", verifier="wrong-verifier-0123456789-abcdefghijklmnopqrstuvwxyz"),
   rx_approve("rx_c"),
   rx_code("rx_c", save="rx_token"),
   rx_refresh("rx_token"),
   rx_refresh("rx_token"),
   get("/v1/me", "rx@bearer"),
   call("POST", "/mcp", "rx@bearer", {"jsonrpc": "2.0", "id": 1, "method": "tools/list"}),
   get("/mcp", "rx@bearer"),
   rx_approve("rx_d"),
   rx_code("rx_d", save="rx_token"),
   get("/v1/me", "rx@bearer"),
   rx_code("rx_d"),
   get("/v1/me", "rx@bearer"),
   call("POST", "/mcp", "anon", {"jsonrpc": "2.0", "id": 1, "method": "tools/list"}, headers={"Authorization": "Bearer nope"}),
   call("POST", "/oauth/token", "anon", "grant_type=refresh_token&client_id={{rx_client.client_id}}&refresh_token=nope", ctype=FORM),
   call("POST", "/oauth/token", "anon", "grant_type=authorization_code&client_id={{rx_client.client_id}}&code=nope&redirect_uri=" + REDIRECT, ctype=FORM)])
