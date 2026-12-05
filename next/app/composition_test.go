package app_test

// A throwaway second product, composed here only (never shipped): Bakery Box
// on bake.test. It has its own brand, domain, one table, a few routes of its
// own (open a shop, invite a helper), one tool and a screen of its own, the
// three address hooks, and the platform's surfaces mounted whole under its
// brand (sign-in, keys, sites, saved data, the AI connection), with Simple
// Host's pages, dashboard, teams routes and tool names left out. Nothing in
// it is a platform edit. The brand audit at the end fails if anything it
// served or mailed says Simple Host.

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"simplehost/access/connector"
	access "simplehost/access/core"
	"simplehost/access/keys"
	"simplehost/access/signin"
	"simplehost/access/teams"
	"simplehost/access/visitors"
	"simplehost/api"
	"simplehost/app"
	"simplehost/core/db"
	"simplehost/core/mail"
	"simplehost/core/testkit"
	"simplehost/core/web"
	datafiles "simplehost/data/files"
	"simplehost/data/recipes"
	"simplehost/data/rows"
	datarules "simplehost/data/rules"
	datasql "simplehost/data/sql"
	"simplehost/data/values"
	"simplehost/mcp"
	"simplehost/ops/notify"
	sites "simplehost/sites/core"
	"simplehost/sites/locks"
	"simplehost/sites/manage"
	"simplehost/sites/publish"
	"simplehost/sites/serve"
	"simplehost/sites/uploads"
	webpages "simplehost/web"
)

const bakeSchema = `CREATE TABLE bake_shops (slug TEXT PRIMARY KEY, team_id UUID NOT NULL REFERENCES people(id) ON DELETE CASCADE)`

var bakeBrand = app.Brand{Name: "Bakery Box", Support: "https://bake.test/help"}

// bake is the product: its routes and its three address hooks.
type bake struct{ a *app.App }

func (b *bake) team(ctx context.Context, slug string) (string, error) {
	var id string
	err := b.a.DB.QueryRowContext(ctx, `SELECT team_id FROM bake_shops WHERE slug = $1`, slug).Scan(&id)
	if err == sql.ErrNoRows {
		return "", web.NotFound
	}
	return id, err
}

// place: <shop>.bake.test is the shop's site; about.bake.test is a page of
// the product itself; nothing else (no person's address) exists.
func (b *bake) place(ctx context.Context, host string) (sites.Place, bool, error) {
	label := strings.TrimSuffix(host, ".bake.test")
	if label == "about" {
		return sites.Place{Product: true}, true, nil
	}
	team, err := b.team(ctx, label)
	if err == web.NotFound || strings.Contains(label, ".") {
		return sites.Place{}, false, nil
	}
	if err != nil {
		return sites.Place{}, false, err
	}
	s, err := b.a.Sites.Get(ctx, team, label)
	if err == web.NotFound {
		return sites.Place{}, false, nil
	}
	return sites.Place{Site: s}, err == nil, err
}

var errNotShop = web.Refuse(http.StatusForbidden, "not_a_shop", "Only a shop has a site on Bakery Box. Open a shop first.")

// resolve: {site} is a shop; its members manage it, anyone else only opens
// it; a member may make it. Any other site, a person's own included, is
// refused, on the create path too.
func (b *bake) resolve(r *http.Request, name, owner string, _ bool) (*sites.Site, error) {
	team, err := b.team(r.Context(), name)
	if err == web.NotFound || owner != "" && owner != name {
		return nil, errNotShop
	}
	if err != nil {
		return nil, err
	}
	members, err := access.Members(r.Context(), b.a.DB, team)
	if err != nil {
		return nil, err
	}
	member := false
	for _, m := range members {
		member = member || m == web.CallerOf(r).ID
	}
	s, err := b.a.Sites.Get(r.Context(), team, name)
	if err == web.NotFound && member {
		return &sites.Site{OwnerID: team, Name: name, Managed: true}, nil
	}
	if err != nil {
		return nil, err
	}
	s.Managed = member
	return s, nil
}

func (b *bake) address(s *sites.Site) string {
	if team, err := b.team(context.Background(), s.Name); err == nil && team == s.OwnerID {
		return "https://" + s.Name + ".bake.test/"
	}
	return ""
}

func (b *bake) mount(a *app.App) {
	b.a = a
	a.Sites.Places, a.Sites.Resolve, a.Sites.Address = b.place, b.resolve, b.address
	p := a.Routes.Platform
	signedIn := func(r *http.Request) (web.Caller, error) {
		c := web.CallerOf(r)
		if c.ID == "" {
			return c, web.Refuse(http.StatusUnauthorized, "sign_in", "Sign in to Bakery Box first.")
		}
		return c, nil
	}
	p.Handle("POST /v1/bake/shops", web.Func(func(w http.ResponseWriter, r *http.Request) error {
		var in struct{ Slug string }
		if err := web.Read(r, &in); err != nil {
			return err
		}
		c, err := signedIn(r)
		if err != nil {
			return err
		}
		if _, err := b.team(r.Context(), in.Slug); err == nil {
			return web.Refuse(http.StatusConflict, "shop_taken", "That shop is open already.")
		}
		tx, err := a.DB.BeginTx(r.Context(), nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		team, err := access.NewTeam(r.Context(), tx, in.Slug)
		if err == nil {
			err = access.AddMember(r.Context(), tx, team, c.ID)
		}
		if err == nil {
			_, err = tx.ExecContext(r.Context(), `INSERT INTO bake_shops (slug, team_id) VALUES ($1, $2)`, in.Slug, team)
		}
		if err == nil {
			err = tx.Commit()
		}
		if err == nil {
			web.JSON(w, http.StatusOK, map[string]string{"slug": in.Slug, "url": "https://" + in.Slug + ".bake.test/"})
		}
		return err
	}))
	// A shop's helpers come by the platform's emailed invitation, under the
	// product's brand and accept address.
	p.Handle("POST /v1/bake/shops/{slug}/helpers", web.Func(func(w http.ResponseWriter, r *http.Request) error {
		var in struct{ Email string }
		if err := web.Read(r, &in); err != nil {
			return err
		}
		c, err := signedIn(r)
		if err != nil {
			return err
		}
		team, err := b.team(r.Context(), r.PathValue("slug"))
		if err != nil {
			return err
		}
		id, err := teams.Invite(r.Context(), a, team, "to the team "+r.PathValue("slug"), c.ID, c.Email, in.Email, "https://bake.test/shops")
		if err == nil {
			web.JSON(w, http.StatusCreated, map[string]string{"id": id})
		}
		return err
	}))
	p.Handle("GET /v1/bake/helpers", web.Func(func(w http.ResponseWriter, r *http.Request) error {
		c, err := signedIn(r)
		if err != nil {
			return err
		}
		open, err := teams.Pending(r.Context(), a.DB, c.Email)
		if err == nil {
			web.JSON(w, http.StatusOK, map[string]any{"invitations": open})
		}
		return err
	}))
	p.Handle("POST /v1/bake/helpers/{id}/accept", web.Func(func(w http.ResponseWriter, r *http.Request) error {
		c, err := signedIn(r)
		if err != nil {
			return err
		}
		tx, err := a.DB.BeginTx(r.Context(), nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		team, err := teams.Accept(r.Context(), tx, r.PathValue("id"), c.ID, c.Email)
		if err == nil {
			err = tx.Commit()
		}
		if err == nil {
			web.JSON(w, http.StatusOK, map[string]string{"team_id": team})
		}
		return err
	}))
	var logo mcp.File // the shop's logo, kept in memory: a route answering bytes
	p.Handle("PUT /v1/bake/logo", web.Func(func(w http.ResponseWriter, r *http.Request) error {
		b, err := io.ReadAll(r.Body)
		logo = mcp.File{Bytes: b, Type: r.Header.Get("Content-Type")}
		if err == nil {
			web.JSON(w, http.StatusOK, map[string]int{"bytes": len(b)})
		}
		return err
	}))
	p.Handle("GET /v1/bake/logo", web.Func(func(w http.ResponseWriter, r *http.Request) error {
		w.Header().Set("Content-Type", logo.Type)
		w.Header().Set("Content-Disposition", `attachment; filename="logo.png"`)
		w.Write(logo.Bytes)
		return nil
	}))
	p.Handle("GET /signin", web.Func(func(w http.ResponseWriter, r *http.Request) error {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte("<!doctype html><title>Sign in to Bakery Box</title><p>Sign in to Bakery Box.</p>"))
		return nil
	}))
	a.Routes.Page.Handle("GET /{$}", web.Func(func(w http.ResponseWriter, r *http.Request) error {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte("<!doctype html><title>About Bakery Box</title><p>Shops on Bakery Box.</p>"))
		return nil
	}))
}

// bakeTable is the product's AI connection: its own tools, and the
// platform's site tools under its own names (two of them unlisted).
func bakeTable() mcp.Table {
	rename := map[string]string{"get_site": "bake_get_shop_site", "publish_site": "bake_publish_shop", "read_site_file": "bake_read_shop_file", "list_rows": "bake_list_orders"}
	rows := []mcp.Tool{{Name: "bake_open_shop", Title: "Open a shop", About: "Open a Bakery Box shop, with its own team and address.",
		Input:  map[string]any{"type": "object", "properties": map[string]any{"slug": map[string]any{"type": "string"}}, "required": []any{"slug"}},
		Output: map[string]any{"type": "object"}, Screen: "shop",
		Route: func(c *mcp.Call) (string, string, any, error) { return "POST", "/v1/bake/shops", c.Pick("slug"), nil }},
		{Name: "bake_set_logo", Title: "Set the logo", About: "Set the shop's logo from base64 PNG bytes.", Unlisted: true,
			Input: map[string]any{"type": "object", "properties": map[string]any{"base64": map[string]any{"type": "string"}}}, Output: map[string]any{"type": "object"},
			Route: func(c *mcp.Call) (string, string, any, error) {
				b, err := base64.StdEncoding.DecodeString(c.Str("base64"))
				return "PUT", "/v1/bake/logo", mcp.File{Bytes: b, Type: "image/png"}, err
			}},
		{Name: "bake_get_logo", Title: "Read the logo", About: "Read the shop's logo as base64.", Unlisted: true,
			Input: map[string]any{"type": "object", "properties": map[string]any{}}, Output: map[string]any{"type": "object"},
			Route: func(c *mcp.Call) (string, string, any, error) {
				f, err := c.DoFile("GET", "/v1/bake/logo", nil)
				return "", "", map[string]any{"name": f.Name, "content_type": f.Type, "content_base64": base64.StdEncoding.EncodeToString(f.Bytes)}, err
			}}}
	for _, t := range mcp.Pick(mcp.HostTools, "get_site", "publish_site", "read_site_file", "list_rows") {
		t.Name, t.Unlisted = rename[t.Name], t.Name == "read_site_file" || t.Name == "list_rows"
		rows = append(rows, t)
	}
	return mcp.Table{Rows: rows, Instructions: "Bakery Box opens shops online, each at <shop>.bake.test.",
		Screens: []mcp.Screen{{Name: "shop", Title: "Shop", Page: func(a *app.App) string { return "<!doctype html><title>Shop</title><p>A Bakery Box shop.</p>" }}}}
}

// audit keeps every answer and mail a test saw, for the brand audit.
type audit struct {
	t    *testing.T
	seen []string
}

func (au *audit) call(b *http.Client, method, address string, body any, header ...string) testkit.Res {
	au.t.Helper()
	r := testkit.Call(au.t, b, method, address, body, header...)
	text := method + " " + address + "\n" + r.Body
	for k, v := range r.Header {
		text += "\n" + k + ": " + strings.Join(v, ", ")
	}
	au.seen = append(au.seen, text)
	return r
}

func (au *audit) rpc(b *http.Client, key, method string, params any) map[string]any {
	au.t.Helper()
	r := au.call(b, "POST", "https://bake.test/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params}, "X-API-Key", key)
	var out map[string]any
	json.Unmarshal([]byte(r.Body), &out)
	return out
}

func want(t *testing.T, r testkit.Res, status int, has string) {
	t.Helper()
	if r.Status != status || !strings.Contains(r.Body, has) {
		t.Fatalf("got %d %q, want %d with %q", r.Status, r.Body[:min(len(r.Body), 400)], status, has)
	}
}

var codeIn = regexp.MustCompile(`code is (\d{6})`)

// signIn signs a person in by emailed code (the browser keeps the session)
// and makes them a key.
func signIn(t *testing.T, k *testkit.Kit, au *audit, b *http.Client, email string) string {
	t.Helper()
	want(t, au.call(b, "POST", "https://bake.test/v1/auth/code", map[string]string{"email": email}), 200, "sent")
	m := k.Mail.To(email)
	want(t, au.call(b, "POST", "https://bake.test/v1/auth/verify", map[string]string{"email": email, "code": codeIn.FindStringSubmatch(m[len(m)-1].Text)[1]}), 200, "")
	r := au.call(b, "POST", "https://bake.test/v1/keys", map[string]string{"name": "bake"}, "X-SH-CSRF", "1")
	var key struct{ Key string }
	json.Unmarshal([]byte(r.Body), &key)
	if key.Key == "" {
		t.Fatalf("no key: %s", r.Body)
	}
	return key.Key
}

func TestSecondProduct(t *testing.T) {
	b := &bake{}
	k := testkit.StartProduct(t, func(c *app.Config) {
		c.Brand, c.AppDomain, c.SiteDomain, c.MailFrom = bakeBrand, "bake.test", "", "Bakery Box <hi@bake.test>"
	}, []app.ProductStep{{SQL: bakeSchema}},
		signin.Mount, keys.Mount, visitors.Mount, connector.Mount, connector.MountRevoke, api.Mount, locks.Mount,
		uploads.Mount, webpages.MountUploadPage, publish.Mount, manage.Mount, serve.Mount, rows.Mount,
		values.Mount, datafiles.Mount, datasql.Mount, datarules.Mount, recipes.Mount, notify.MountStream,
		webpages.MountSiteHelper, func(a *app.App) { mcp.Mount(a, bakeTable()) }, b.mount)
	a, ctx := k.App, context.Background()
	au := &audit{t: t}
	ann, ben, visitor := k.Browser(), k.Browser(), k.Browser()

	// Sign-in is the platform's own routes, mailed under the product's brand.
	annKey := signIn(t, k, au, ann, "ann@example.com")
	if m := k.Mail.To("ann@example.com"); m[0].From != "Bakery Box <hi@bake.test>" || !strings.HasPrefix(m[0].Subject, "Your Bakery Box code") {
		t.Fatalf("code mail: %+v", m[0])
	}
	if err := a.Mail.Deliver(ctx, mail.Message{To: "424@keys.bake.invalid", Subject: "x", Text: "x", Unsubscribe: "https://bake.test/stop"}); !errors.Is(err, mail.ErrNotSent) {
		t.Fatal("a .invalid address was mailed")
	}
	if err := a.Mail.Deliver(ctx, mail.Message{To: "news@example.com", ReplyTo: "ann@example.com", Subject: "News", Text: "Fresh bread.",
		Unsubscribe: "https://bake.test/stop"}); err != nil {
		t.Fatal(err)
	}
	if m := k.Mail.To("news@example.com"); len(m) != 1 || m[0].ReplyTo != "ann@example.com" || m[0].Headers["List-Unsubscribe"] != "<https://bake.test/stop>" {
		t.Fatalf("a product's mail: %+v", m)
	}

	// A shop: a team without invitations, its site at the product's own
	// address (Resolve's create path and Address).
	want(t, au.call(ann, "POST", "https://bake.test/v1/bake/shops", map[string]string{"slug": "crumbs"}, "X-API-Key", annKey), 200, "crumbs")
	team, _ := b.team(ctx, "crumbs")
	if ms, _ := access.MembersJoined(ctx, a.DB, team); len(ms) != 1 || time.Since(ms[0].Joined) > time.Minute {
		t.Fatalf("members %v", ms)
	}
	want(t, au.call(ann, "PUT", "https://bake.test/v1/sites/crumbs", map[string]any{"files": map[string]string{"index.html": "<h1>Crumbs</h1>"}},
		"X-API-Key", annKey, "Content-Type", "application/json"), 200, `"url":"https://crumbs.bake.test/"`)
	want(t, au.call(k.Browser(), "PUT", "https://bake.test/v1/sites/crumbs", map[string]any{"files": map[string]string{"index.html": "x"}},
		"Content-Type", "application/json"), 401, "sign_in")
	// A person's own site does not exist on the product: refused by name or ?owner=.
	ann_, _ := a.People.Ensure(ctx, "ann@example.com")
	for _, path := range []string{"/v1/sites/mine", "/v1/sites/crumbs?owner=" + ann_.ID, "/v1/sites/mine?owner=" + ann_.ID} {
		want(t, au.call(ann, "PUT", "https://bake.test"+path, map[string]any{"files": map[string]string{"index.html": "mine"}},
			"X-API-Key", annKey, "Content-Type", "application/json"), 403, "not_a_shop")
	}
	if n, _ := a.Sites.Count(ctx, ann_.ID); n != 0 {
		t.Fatalf("ann has %d sites of her own", n)
	}
	want(t, au.call(visitor, "GET", "https://crumbs.bake.test/", nil), 200, "Crumbs")
	want(t, au.call(visitor, "GET", "https://about.bake.test/", nil), 200, "About Bakery Box")
	want(t, au.call(visitor, "GET", "https://nope.bake.test/", nil, "Accept", "text/html"), 404, "Hosted on Bakery Box")
	want(t, au.call(visitor, "GET", "https://crumbs.bake.test/_sh/page.js", nil), 200, "bake.test")
	want(t, au.call(visitor, "GET", "https://bake.test/auth.js", nil), 200, "bake.test")
	want(t, au.call(visitor, "GET", "https://bake.test/v1/recipes/inbox?site=crumbs", nil), 200, "https://bake.test/auth.js")

	// A helper, invited by email under the product's brand and address.
	want(t, au.call(ann, "POST", "https://bake.test/v1/bake/shops/crumbs/helpers", map[string]string{"email": "ben@example.com"}, "X-API-Key", annKey), 201, "id")
	invite := k.Mail.To("ben@example.com")
	if len(invite) != 1 || invite[0].Subject != "You are invited to the team crumbs on Bakery Box" ||
		invite[0].Text != "ann@example.com invited you to the team crumbs on Bakery Box.\n\nTo accept, sign in at https://bake.test/shops with this email address." {
		t.Fatalf("invite mail: %+v", invite)
	}
	benKey := signIn(t, k, au, ben, "ben@example.com")
	r := au.call(ben, "GET", "https://bake.test/v1/bake/helpers", nil, "X-API-Key", benKey)
	var open struct{ Invitations []teams.Invitation }
	json.Unmarshal([]byte(r.Body), &open)
	if len(open.Invitations) != 1 || open.Invitations[0].TeamID != team {
		t.Fatalf("pending: %s", r.Body)
	}
	want(t, au.call(ann, "POST", "https://bake.test/v1/bake/helpers/"+open.Invitations[0].ID+"/accept", nil, "X-API-Key", annKey), 403, "invite_for_another_email")
	want(t, au.call(ben, "POST", "https://bake.test/v1/bake/helpers/"+open.Invitations[0].ID+"/accept", nil, "X-API-Key", benKey), 200, team)
	if ts, _ := access.TeamsOf(ctx, a.DB, ann_.ID); len(ts) != 1 || ts[0] != team {
		t.Fatalf("teams %v", ts)
	}
	want(t, au.call(ben, "GET", "https://bake.test/v1/bake/helpers", nil, "X-API-Key", benKey), 200, `"invitations":[]`)

	// The publish lock: no new version, no rollback; saved data goes on, and
	// the product's own watch sees it (the owner is not told).
	site, _ := a.Sites.Get(ctx, team, "crumbs")
	if err := notify.Watch(ctx, a.DB, site.ID, []notify.Rule{{Kind: "hook"}}); err != nil {
		t.Fatal(err)
	}
	if err := a.Sites.ClosePublishing(ctx, a.DB, site, time.Now().Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	want(t, au.call(ben, "PUT", "https://bake.test/v1/sites/crumbs", map[string]any{"files": map[string]string{"index.html": "late"}},
		"X-API-Key", benKey, "Content-Type", "application/json"), 403, "Publishing closed at")
	want(t, au.call(ann, "PATCH", "https://bake.test/v1/sites/crumbs", map[string]any{"live_version": 1}, "X-API-Key", annKey), 403, "publishing_closed")
	want(t, au.call(ann, "POST", "https://bake.test/v1/sites/crumbs/storage/sqlite/orders/execute",
		map[string]any{"sql": "CREATE TABLE orders (id INTEGER PRIMARY KEY, cake TEXT, visitor_id TEXT)"}, "X-API-Key", annKey), 200, "changes")
	want(t, au.call(ann, "POST", "https://bake.test/v1/sites/crumbs/storage/sqlite/orders/tables/orders/rows", map[string]any{"cake": "lemon"},
		"X-API-Key", annKey), 200, "")
	if ev, err := db.EventsAfter(ctx, a.DB, 0, "hook", []string{site.ID}); err != nil || len(ev) != 1 || ev[0].Body["target"] != "orders" ||
		ev[0].Body["writer"] != "owner" || ev[0].Body["key"] != "1" || !strings.Contains(ev[0].Body["fields"], `"cake":"lemon"`) {
		t.Fatalf("hook events %v %v", ev, err)
	}
	if told, _ := notify.Feed(ctx, a, ann_.ID, 0); len(told) != 0 {
		t.Fatalf("the owner was told of a product's watch: %v", told)
	}
	if rules, _ := notify.Rules(ctx, a, site.ID); len(rules) != 0 {
		t.Fatalf("a product's watch shows as the owner's rule: %v", rules)
	}
	// A product's secret, sealed with the service key under its label.
	sealed, err := a.Sites.Seal("hook:1", "whsec_abc")
	if got, oerr := a.Sites.Open("hook:1", sealed); err != nil || oerr != nil || got != "whsec_abc" {
		t.Fatalf("seal: %q %v %v", got, err, oerr)
	}
	if _, err := a.Sites.Open("hook:2", sealed); err == nil {
		t.Fatal("a secret opened under another label")
	}

	// Gates, branded; a visitor's sign-in hop goes to the product's own
	// sign-in page, and the platform's verify route finishes it.
	want(t, au.call(ann, "PATCH", "https://bake.test/v1/sites/crumbs", map[string]any{"access": "viewers", "viewers": []string{"ann@example.com"}},
		"X-API-Key", annKey), 200, "viewers")
	want(t, au.call(visitor, "GET", "https://crumbs.bake.test/", nil, "Accept", "text/html"), 401, "Hosted on Bakery Box")
	r = au.call(ann, "GET", "https://crumbs.bake.test/_sh/signin?return=/", nil)
	hop, _ := url.Parse(r.Header.Get("Location"))
	if r.Status != 302 || hop.Host != "bake.test" || hop.Path != "/signin" {
		t.Fatalf("hop start: %d %s", r.Status, r.Header.Get("Location"))
	}
	want(t, au.call(ann, "GET", hop.String(), nil), 200, "Sign in to Bakery Box")
	r = au.call(ann, "POST", "https://bake.test/v1/auth/verify", map[string]any{"hop": hop.Query().Get("hop"), "confirm": true}, "X-SH-CSRF", "1")
	var next struct{ Next string }
	json.Unmarshal([]byte(r.Body), &next)
	au.call(ann, "GET", next.Next, nil)
	want(t, au.call(ann, "GET", "https://crumbs.bake.test/", nil), 200, "Crumbs")

	// The AI connection: the product's table only.
	init := au.rpc(ann, annKey, "initialize", map[string]any{})
	if info := init["result"].(map[string]any)["serverInfo"].(map[string]any); info["name"] != "Bakery Box" {
		t.Fatalf("serverInfo %v", info)
	}
	names := []string{}
	for _, x := range au.rpc(ann, annKey, "tools/list", nil)["result"].(map[string]any)["tools"].([]any) {
		names = append(names, x.(map[string]any)["name"].(string))
	}
	if strings.Join(names, ",") != "bake_open_shop,bake_get_shop_site,bake_publish_shop,find_tools,run_tool" {
		t.Fatalf("tools/list %v", names)
	}
	if found := au.rpc(ann, annKey, "tools/call", map[string]any{"name": "find_tools", "arguments": map[string]any{"query": "read a file"}}); !strings.Contains(mustJSON(found), "bake_read_shop_file") {
		t.Fatalf("find_tools %v", found)
	}
	if ran := au.rpc(ann, annKey, "tools/call", map[string]any{"name": "run_tool", "arguments": map[string]any{"name": "bake_read_shop_file",
		"arguments": map[string]any{"site": "crumbs", "path": "index.html"}}}); !strings.Contains(mustJSON(ran), "Crumbs") {
		t.Fatalf("run_tool %v", ran)
	}
	if got := au.rpc(ann, annKey, "tools/call", map[string]any{"name": "bake_get_shop_site", "arguments": map[string]any{"site": "crumbs"}}); !strings.Contains(mustJSON(got), "https://crumbs.bake.test/") {
		t.Fatalf("get site %v", got)
	}
	if got := au.rpc(ann, annKey, "tools/call", map[string]any{"name": "bake_open_shop", "arguments": map[string]any{"slug": "crumbs"}}); !strings.Contains(mustJSON(got), "That shop is open already.") {
		t.Fatalf("a product's refusal lost its text: %v", got)
	}
	if got := au.rpc(ann, annKey, "tools/call", map[string]any{"name": "who_am_i", "arguments": map[string]any{}}); !strings.Contains(mustJSON(got), "error") {
		t.Fatalf("a Simple Host tool name answered: %v", got)
	}
	if screens := au.rpc(ann, annKey, "resources/read", map[string]any{"uri": "ui://bakery-box/shop"}); !strings.Contains(mustJSON(screens), "A Bakery Box shop") {
		t.Fatalf("screen %v", screens)
	}
	au.rpc(ann, annKey, "resources/list", nil)
	au.rpc(ann, annKey, "nonsense", nil)
	au.call(visitor, "POST", "https://bake.test/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize"})
	au.rpc(ann, annKey, "tools/call", map[string]any{"name": "run_tool", "arguments": map[string]any{"name": "bake_set_logo",
		"arguments": map[string]any{"base64": base64.StdEncoding.EncodeToString([]byte("\x89PNG logo"))}}})
	logo := au.rpc(ann, annKey, "tools/call", map[string]any{"name": "run_tool", "arguments": map[string]any{"name": "bake_get_logo", "arguments": map[string]any{}}})
	if !strings.Contains(mustJSON(logo), `"content_base64":"`+base64.StdEncoding.EncodeToString([]byte("\x89PNG logo"))+`","content_type":"image/png","name":"logo.png"`) {
		t.Fatalf("logo %v", logo)
	}
	if orders := au.rpc(ann, annKey, "tools/call", map[string]any{"name": "run_tool", "arguments": map[string]any{"name": "bake_list_orders",
		"arguments": map[string]any{"site": "crumbs", "namespace": "orders", "table": "orders"}}}); !strings.Contains(mustJSON(orders), "lemon") {
		t.Fatalf("list orders %v", orders)
	}

	// The photo picker page, branded.
	r = au.call(ann, "POST", "https://bake.test/v1/sites/crumbs/upload-links", map[string]any{"kind": "files", "namespace": "photos"}, "X-API-Key", annKey)
	var up struct{ URL string }
	json.Unmarshal([]byte(r.Body), &up)
	want(t, au.call(visitor, "GET", up.URL, nil), 200, "<title>Bakery Box</title>")

	// A product bins a site inside its own transaction.
	tx, _ := a.DB.BeginTx(ctx, nil)
	if err := manage.Bin(ctx, tx, site); err != nil || tx.Commit() != nil {
		t.Fatalf("bin: %v", err)
	}
	a.Sites.Forget(site.OwnerID, site.ID)
	want(t, au.call(k.Browser(), "GET", "https://crumbs.bake.test/", nil), 404, "")

	// Simple Host's own surfaces are not there.
	for _, p := range []string{"/", "/dashboard", "/install", "/llms.txt", "/skills.zip", "/setup", "/admin", "/manifest.webmanifest", "/v1/admin/overview"} {
		if r := au.call(ann, "GET", "https://bake.test"+p, nil, "X-API-Key", annKey); r.Status != 404 {
			t.Errorf("GET %s: %d, want 404", p, r.Status)
		}
	}
	want(t, au.call(ann, "POST", "https://bake.test/v1/teams", map[string]string{"handle": "mine"}, "X-API-Key", annKey), 404, "not part of Bakery Box")
	want(t, au.call(ann, "DELETE", "https://bake.test/v1/me/apps/x", nil, "X-API-Key", annKey), 404, "")
	want(t, au.call(visitor, "GET", "https://ann.bake.test/", nil), 404, "")

	// The connector on the brand domain, with revoke; a bad token on /mcp
	// gets the challenge that starts connecting again.
	want(t, au.call(visitor, "GET", "https://bake.test/.well-known/oauth-authorization-server", nil), 200, `"revocation_endpoint":"https://bake.test/oauth/revoke"`)
	r = au.call(visitor, "POST", "https://bake.test/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}, "Authorization", "Bearer shat_nope")
	if r.Status != 401 || !strings.Contains(r.Header.Get("WWW-Authenticate"), `resource_metadata="https://bake.test/.well-known/oauth-protected-resource/mcp"`) {
		t.Fatalf("bad token on /mcp: %d %q", r.Status, r.Header.Get("WWW-Authenticate"))
	}

	// The brand audit: nothing this product served or mailed says Simple Host.
	for _, x := range k.Mail.All() {
		au.seen = append(au.seen, "mail to "+x.To+"\n"+x.From+"\n"+x.Subject+"\n"+x.Text+"\n"+x.HTML+"\n"+mustJSON(x.Headers))
	}
	leak := regexp.MustCompile(`(?i)simple[ -]?host|simple-host\.(app|site)|/dashboard`)
	for _, seen := range au.seen {
		line, s, _ := strings.Cut(seen, "\n") // what was asked, then what came back
		if m := leak.FindStringIndex(s); m != nil {
			t.Errorf("%s says %q: ...%s...", line, s[m[0]:m[1]], s[max(0, m[0]-80):min(len(s), m[1]+80)])
		}
	}
	if len(au.seen) < 50 {
		t.Fatalf("the audit saw only %d answers", len(au.seen))
	}
}

func mustJSON(v any) string { b, _ := json.Marshal(v); return string(b) }
