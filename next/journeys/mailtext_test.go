package journeys_test

import (
	"context"
	"html"
	"regexp"
	"strings"
	"testing"

	access "simplehost/access/core"
	"simplehost/access/keys"
	"simplehost/access/signin"
	"simplehost/access/teams"
	"simplehost/app"
	"simplehost/core/testkit"
	"simplehost/ops/export"
	"simplehost/ops/idle"
)

// sendEvery has the platform send each mail it sends once: the sign-in
// code, a team invitation (through route 17 for Simple Host, or as a
// product calls teams.Invite with its accept address), the download link
// and the idle-site mail. Codes and links are written <code> and <token>.
func sendEvery(t *testing.T, k *testkit.Kit, base, acceptAt string) []testkit.Message {
	t.Helper()
	ctx, a := context.Background(), k.App
	nina := k.Person(t, "nina")
	testkit.Call(t, k.Browser(), "POST", base+"/v1/auth/code", map[string]string{"email": "nina@example.com"})
	if acceptAt == "" {
		testkit.Call(t, k.Browser(), "POST", base+"/v1/teams", map[string]string{"handle": "studio"}, "X-API-Key", nina.Key)
		testkit.Call(t, k.Browser(), "POST", base+"/v1/teams/studio/invites", map[string]string{"email": "ben@example.com"}, "X-API-Key", nina.Key)
	} else {
		team, err := access.NewTeam(ctx, a.DB, "studio")
		if err == nil {
			err = access.AddMember(ctx, a.DB, team, nina.ID)
		}
		if err == nil {
			_, err = teams.Invite(ctx, a, team, "studio", nina.ID, nina.Email, "ben@example.com", acceptAt)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	testkit.Call(t, k.Browser(), "POST", base+"/v1/me/export", map[string]any{}, "X-API-Key", nina.Key)
	if made, err := export.Next(ctx, a); !made || err != nil {
		t.Fatalf("export: %v %v", made, err)
	}
	k.Publish(t, nina, "old", map[string]string{"index.html": "old"})
	k.Exec(t, `UPDATE sites SET created_at = now() - interval '1 year', changed_at = now() - interval '4 months', last_visit_at = now() - interval '4 months'`)
	if err := idle.Sweep(ctx, a); err != nil {
		t.Fatal(err)
	}
	out := k.Mail.All()
	if len(out) != 4 {
		t.Fatalf("%d mails, want 4: %+v", len(out), out)
	}
	code, token := regexp.MustCompile(`\b\d{6}\b`), regexp.MustCompile(`/v1/exports/\S+`)
	for i := range out {
		for _, s := range []*string{&out[i].Subject, &out[i].Text} {
			*s = token.ReplaceAllString(code.ReplaceAllString(*s, "<code>"), "/v1/exports/<token>")
		}
		out[i].HTML = token.ReplaceAllString(code.ReplaceAllString(out[i].HTML, "&lt;code&gt;"), "/v1/exports/&lt;token&gt;")
	}
	return out
}

// Gate a6.7: every mail Simple Host sends is byte for byte what 416aacb7b
// sent, and under another brand none says Simple Host or links to its
// addresses or dashboard.
func TestMailText(t *testing.T) {
	host := sendEvery(t, testkit.Start(t, signin.Mount, keys.Mount, teams.Mount, export.Mount), "https://simple-host.app", "")
	want := [][3]string{
		{"nina@example.com", "Your Simple Host code: <code>",
			"Your Simple Host sign-in code is <code>. It works for 15 minutes.\n\nIf you did not ask for it, you can ignore this email."},
		{"ben@example.com", "You are invited to the team studio on Simple Host",
			"nina@example.com invited you to the team studio on Simple Host.\n\nTo accept, sign in at https://simple-host.app/dashboard with this email address."},
		{"nina@example.com", "Your Simple Host data is ready",
			"Your download is ready. It holds every site, its files and saved data, and your account details.\n\nhttps://simple-host.app/v1/exports/<token>\n\nThe link works for 7 days."},
		{"nina@example.com", "Your Simple Host site old will be removed in 30 days",
			"Your site old has had no visits and no changes for 3 months.\n\nTo keep it, visit it or publish a change in the next 30 days. " +
				"Otherwise it moves to the bin, where it stays 7 days before it is gone for good.\n\nThis is the abandoned-site rule on our privacy page."},
	}
	for i, m := range host {
		page := `<!DOCTYPE html><html><body style="font-family: -apple-system, system-ui, sans-serif; color: #1a1a1a; max-width: 520px; margin: 0 auto; padding: 24px; white-space: pre-wrap;">` +
			html.EscapeString(want[i][2]) + `</body></html>`
		if m.To != want[i][0] || m.Subject != want[i][1] || m.Text != want[i][2] || m.HTML != page || m.From != "Simple Host <hello@simple-host.app>" ||
			m.ReplyTo != "" || len(m.Headers) != 0 {
			t.Errorf("Simple Host mail %d changed:\n%+v", i, m)
		}
	}

	other := testkit.StartProduct(t, func(c *app.Config) {
		c.Brand, c.AppDomain, c.SiteDomain, c.MailFrom = app.Brand{Name: "Bakery Box"}, "bake.test", "", "Bakery Box <hi@bake.test>"
	}, nil, signin.Mount, keys.Mount, export.Mount)
	leak := regexp.MustCompile(`(?i)simple[ -]?host|simple-host\.(app|site)|/dashboard`)
	for _, m := range sendEvery(t, other, "https://bake.test", "https://bake.test/shops") {
		all := m.From + "\n" + m.Subject + "\n" + m.Text + "\n" + m.HTML
		if leak.MatchString(all) || !strings.Contains(m.From, "Bakery Box") {
			t.Errorf("a mail under another brand: %+v", m)
		}
	}
}
