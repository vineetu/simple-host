package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"simplehost/app"
	"simplehost/cmd/shared-copy"
	"simplehost/core/testkit"
	"simplehost/products/hack"
	"simplehost/products/hack/core/hacktest"
)

// oldKey is the old server's PASSCODE_ENC_KEY in the fixture (testdata/fixture.py).
const oldKey = "BwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwc="

// fixture is testdata/fixture.json: who is who in the old fixture.
type fixture struct {
	IDs    map[string]string `json:"ids"`
	Team   string            `json:"team"`
	TeamID string            `json:"team_id"`
	Issued map[string]struct {
		ID, Key string
	} `json:"issued"`
	Refresh, Client string
}

// The old fixture (testdata/fixture.py: the old binary, seeded through its
// own routes) copies; check finds nothing; a second copy changes nothing;
// the selection rule carries city-night (a real organiser) and leaves
// smoke-night (a test account's); no demographic answer arrives; report
// lists what is carried and left. Then the new Hack program, on the copy,
// serves the demo event to its organiser, participant and judge, takes a
// carried key and a carried app connection, and serves the team site at
// its one-level address.
func TestCopyCheckAndServe(t *testing.T) {
	start := time.Now()
	ctx := context.Background()
	oldURL, newURL, oldDir, newDir := testkit.Database(t), testkit.Database(t), t.TempDir(), t.TempDir()
	load(t, oldURL, "testdata/old.sql.gz")
	untar(t, "testdata/old-data.tar.gz", oldDir)
	var fx fixture
	readJSON(t, "testdata/fixture.json", &fx)
	newConfig := func(c *app.Config) {
		c.DatabaseURL, c.DataDir, c.AppDomain, c.SiteDomain, c.PasscodeKey = newURL, newDir, "simple-hack.app", "", oldKey
	}
	nc := hack.Config()
	newConfig(&nc)
	cfg := config{New: nc, OldDB: oldURL, OldDir: filepath.Join(oldDir, "data")}
	do := func(cmd string) (int, string) {
		var out bytes.Buffer
		n, err := run(ctx, cfg, cmd, &out)
		if err != nil {
			t.Fatalf("%s: %v\n%s", cmd, err, out.String())
		}
		return n, out.String()
	}
	if n, _ := do("copy"); n == 0 {
		t.Fatal("the first copy changed nothing")
	}
	if n, out := do("check"); n != 0 {
		t.Fatalf("check found differences:\n%s", out)
	}
	if n, _ := do("copy"); n != 0 {
		t.Fatalf("the second copy made %d changes", n)
	}
	cfg.ProbeKey = fx.Issued["01"].Key
	if n, out := do("check"); n != 0 {
		t.Fatalf("check with the probe key found differences:\n%s", out)
	}
	newDB, err := sql.Open("postgres", newURL)
	if err != nil {
		t.Fatal(err)
	}
	defer newDB.Close()
	// The fixture holds a row of every carried table, and no demographic answer anywhere.
	for _, tb := range (&runner{Run: &sharedcopy.Run{}}).tables() {
		var n, demo int
		if err := newDB.QueryRow(`SELECT count(*), count(*) FILTER (WHERE x::text ILIKE '%Leeds%' OR x::text LIKE '%25\_34%') FROM `+tb.Name+` x`).Scan(&n, &demo); err != nil || n == 0 || demo > 0 {
			t.Errorf("%s: %d rows copied, %d with a demographic answer (%v)", tb.Name, n, demo, err)
		}
	}
	var events string
	newDB.QueryRow(`SELECT string_agg(slug || ':' || stage, ' ' ORDER BY slug) FROM hack_events`).Scan(&events)
	if events != "city-night:building hackherthon-2026:open hackherthon-demo:results" {
		t.Errorf("carried events: %s", events)
	}
	_, out := do("report")
	for _, line := range []string{"event\tcarried\tcity-night\thas a real organiser", "event\tleft\tsmoke-night\tevery organiser is a test account",
		"left\tdemographic answers (city, country, age, gender)\t3", "note\tteam slug renamed"} {
		if !strings.Contains(out, line) {
			t.Errorf("the report lacks %q:\n%s", line, out)
		}
	}

	// The new program on the copy. People sign in once more, by emailed code.
	k := hacktest.Start(t, newConfig)
	org, ann, jo, gia := k.Person(t, "olu"), k.Person(t, "ann"), k.Person(t, "jo"), k.Person(t, "gia")
	if org.ID != fx.IDs["org"] || ann.ID != fx.IDs["ann"] {
		t.Fatalf("signing in again did not reach the carried accounts: %s %s", org.ID, ann.ID)
	}
	const E = "/v1/hack/events/hackherthon-demo"
	saw := func(who hacktest.Person, path string, want ...string) {
		t.Helper()
		r := k.Call(t, who, "GET", path, nil)
		for _, w := range want {
			if r.Status != 200 || !strings.Contains(r.Body, w) {
				t.Errorf("GET %s as %s: %d, want %s in %.600s", path, who.Email, r.Status, w, r.Body)
			}
		}
	}
	saw(org, E, `"role":"organiser"`, `"stage":"results"`)
	saw(org, E+"/teams", `"near-s-team"`)
	saw(org, E+"/entries", "Clinic Queue")
	saw(org, E+"/results", `"team":"near-s-team"`, `"total":70`, `"published":true`)
	saw(ann, E, `"role":"participant"`, `"slug":"near-s-team"`)
	saw(ann, E+"/entry", "Clinic Queue")
	saw(ann, E+"/my-results", `"published":true`, "Lovely")
	saw(jo, E, `"role":"judge"`)
	saw(jo, E+"/judge/scores/"+fx.TeamID, "Lovely")
	saw(gia, "/v1/hack/events/city-night", `"role":"organiser"`, `"stage":"building"`)
	// A carried key-only account signs in with its key.
	b := k.Browser()
	if res := testkit.Call(t, b, "GET", "https://simple-hack.app/v1/me", nil, "X-API-Key", fx.Issued["01"].Key); res.Status != 200 ||
		!strings.Contains(res.Body, fx.Issued["01"].ID) {
		t.Errorf("a carried key: %d %s", res.Status, res.Body)
	}
	// A carried app connection: its refresh token gets a new access token,
	// which makes a Hack tool call as the organiser.
	res := testkit.Call(t, b, "POST", "https://simple-hack.app/oauth/token", url.Values{"grant_type": {"refresh_token"},
		"refresh_token": {fx.Refresh}, "client_id": {fx.Client}}.Encode(), "Content-Type", "application/x-www-form-urlencoded")
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	json.Unmarshal([]byte(res.Body), &tok)
	if res.Status != 200 || tok.AccessToken == "" {
		t.Fatalf("a carried refresh token: %d %s", res.Status, res.Body)
	}
	res = testkit.Call(t, b, "POST", "https://simple-hack.app/mcp", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"hack_list_events","arguments":{}}}`,
		"Authorization", "Bearer "+tok.AccessToken, "Content-Type", "application/json", "Accept", "application/json, text/event-stream")
	if res.Status != 200 || !strings.Contains(res.Body, "hackherthon-demo") || strings.Contains(res.Body, `"isError":true`) {
		t.Errorf("hack_list_events with the carried connection: %d %.400s", res.Status, res.Body)
	}
	// The team site serves its live version's files at <team>--<event>.
	site := "https://" + fx.Team + "--hackherthon-demo.simple-hack.app/"
	if res := testkit.Call(t, b, "GET", site, nil); res.Status != 200 || !strings.Contains(res.Body, "<p>two</p>") {
		t.Errorf("the team site: %d %.200s", res.Status, res.Body)
	}
	if res := testkit.Call(t, b, "GET", site+"css/a.css", nil); res.Status != 200 || res.Body != "p{}" {
		t.Errorf("the team site's css: %d %q", res.Status, res.Body)
	}
	// After the switch a new account exists only in the new database: a
	// copy again stops and names it, changing nothing (security M5).
	newbie := k.Person(t, "newbie")
	if _, err := run(ctx, cfg, "copy", io.Discard); err == nil || !strings.Contains(err.Error(), newbie.ID) || !strings.Contains(err.Error(), "--replace-new-data") {
		t.Errorf("a copy over new data: %v", err)
	}
	if _, err := k.App.People.Get(ctx, newbie.ID); err != nil {
		t.Errorf("the refused copy removed the new account: %v", err)
	}
	// Any table the copy deletes from is guarded, not only people and events.
	if _, err := newDB.Exec(`INSERT INTO keys (hash, person_id) VALUES ('new-program-key', $1)`, org.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := run(ctx, cfg, "copy", io.Discard); err == nil || !strings.Contains(err.Error(), " keys rows the old one does not name") {
		t.Errorf("a copy over a new key: %v", err)
	}
	t.Logf("fixture copy, check, re-copy, report and the new program's answers: %v", time.Since(start).Round(time.Millisecond))
}

// load runs a plain pg_dump in its own connection (it clears search_path).
func load(t *testing.T, dsn, path string) {
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	dump, err := io.ReadAll(z)
	if err != nil {
		t.Fatal(err)
	}
	c, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if _, err := c.Exec(string(dump)); err != nil {
		t.Fatal(err)
	}
}

func untar(t *testing.T, path, dir string) {
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(z)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(dir, filepath.Clean("/"+h.Name))
		switch h.Typeflag {
		case tar.TypeDir:
			os.MkdirAll(p, 0o755)
		case tar.TypeReg:
			os.MkdirAll(filepath.Dir(p), 0o755)
			b, _ := io.ReadAll(tr)
			if err := os.WriteFile(p, b, 0o644); err != nil {
				t.Fatal(err)
			}
		case tar.TypeSymlink:
			os.Symlink(h.Linkname, p)
		}
	}
}

func readJSON(t *testing.T, path string, v any) {
	b, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(b, v)
	}
	if err != nil {
		t.Fatal(err)
	}
}
