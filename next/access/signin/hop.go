package signin

import (
	"html/template"
	"net/http"
	"net/url"

	access "simplehost/access/core"
	"simplehost/app"
	"simplehost/core/web"
)

// hopPath is the platform page a site's visitor sign-in comes to in a
// product that has its own sign-in page (MountHop).
const hopPath = "/_sh/hop"

// MountHop adds a site's visitor sign-in for a product with its own sign-in
// page (signInPage, a path on the program's own domain) instead of Simple
// Host's: a site's /_sh/signin comes to the hop page with its hop. A browser
// not signed in on the program's domain goes to signInPage?next=<the hop
// page>, and comes back once signed in. A signed-in browser goes on to the
// site, after one "continue as" question the first time per site.
func MountHop(a *app.App, signInPage string) {
	h := &handler{a}
	a.HopPage = hopPath
	a.Routes.Platform.Handle("GET "+hopPath, web.Func(func(w http.ResponseWriter, r *http.Request) error { return h.hop(w, r, signInPage, false) }))
	a.Routes.Platform.Handle("POST "+hopPath, web.Func(func(w http.ResponseWriter, r *http.Request) error { return h.hop(w, r, signInPage, true) }))
}

// hop is the hop page: GET asks, POST is the person's yes.
func (h *handler) hop(w http.ResponseWriter, r *http.Request, signInPage string, yes bool) error {
	sealed := r.URL.Query().Get("hop")
	if yes {
		r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
		sealed = r.PostFormValue("hop")
	}
	hop, err := access.OpenHop(sealed)
	if err != nil {
		return errHop
	}
	c := web.CallerOf(r)
	if c.Via != "session" {
		http.Redirect(w, r, signInPage+"?next="+url.QueryEscape(hopPath+"?hop="+url.QueryEscape(sealed)), http.StatusFound)
		return nil
	}
	ok := yes
	if !ok {
		if ok, err = h.a.People.SiteConfirmed(r.Context(), hop.Site, c.ID); err != nil {
			return err
		}
	}
	if ok {
		http.Redirect(w, r, ticket(hop, c.ID), http.StatusSeeOther)
		return nil
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")
	return hopPage.Execute(w, map[string]string{"Brand": h.a.Config.Brand.Name, "Host": hop.Host, "Email": c.Email, "Hop": sealed})
}

var hopPage = template.Must(template.New("hop").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="robots" content="noindex"><title>Continue to {{.Host}}</title>
<style>
body { margin: 0; padding: 48px 16px; background: #fafafa; color: #1a1a1a; font: 16px/1.5 -apple-system, system-ui, sans-serif; }
main { max-width: 420px; margin: 0 auto; background: #fff; border: 1px solid #e5e5e5; border-radius: 12px; padding: 28px; }
h1 { font-size: 20px; font-weight: 400; margin: 0 0 12px; }
p.small { color: #555; font-size: 14px; }
button { font: inherit; padding: 10px 18px; border-radius: 8px; border: 1px solid #1a1a1a; background: #1a1a1a; color: #fff; cursor: pointer; }
</style></head><body><main>
<h1>Continue to {{.Host}}?</h1>
<p>You are signed in to {{.Brand}} as {{.Email}}. The site will know your email address.</p>
<form method="post" action="/_sh/hop"><input type="hidden" name="hop" value="{{.Hop}}">
<button type="submit">Continue</button></form>
<p class="small">Not you? Close this page.</p>
</main></body></html>
`))
