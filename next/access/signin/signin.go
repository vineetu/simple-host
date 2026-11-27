// Package signin is signing up, in and out (F1): an emailed code, or Google
// (or a company's own sign-in) proving the email. The email is the person.
// It also carries a visitor's sign-in for a site (F18) through the platform:
// whichever way the email is proved, a hop from the site comes back as a
// ticket for that site.
package signin

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	access "simplehost/access/core"
	"simplehost/app"
	"simplehost/core/web"
)

const ticketLife = 2 * time.Minute

var (
	errSignIn = web.Refuse(http.StatusUnauthorized, "sign_in", "Sign in first.")
	errHop    = web.Refuse(http.StatusBadRequest, "bad_hop", "This sign-in link has run out. Go back to the site and sign in again.")
)

type handler struct{ a *app.App }

// Mount adds routes 1 to 5.
func Mount(a *app.App) {
	h := &handler{a}
	a.Routes.Platform.Handle("POST /v1/auth/code", web.Func(h.sendCode))
	a.Routes.Platform.Handle("POST /v1/auth/verify", web.Func(h.verify))
	a.Routes.Platform.Handle("GET /v1/auth/oauth/{provider}", web.Func(h.start))
	a.Routes.Platform.Handle("GET /v1/auth/oauth/{provider}/callback", web.Func(h.finish))
	a.Routes.Platform.Handle("POST /v1/auth/signout", web.Func(h.signOut))
	a.Routes.Platform.Handle("POST /v1/auth", web.Func(h.agentCode))
	a.Routes.Platform.Handle("POST /v1/auth/reviewer", web.Func(h.reviewer)) // review.go
}

// agentCode answers the old service's agent sign-in (POST /v1/auth, then a
// key from /v1/auth/verify). It is retired: an agent connects through MCP,
// or the person makes a key in the dashboard and gives it to the agent.
func (h *handler) agentCode(w http.ResponseWriter, r *http.Request) error {
	d := "https://" + h.a.Config.AppDomain
	return web.Refuse(http.StatusGone, "agent_sign_in_retired", "Sign-in by code from an agent is retired. Connect "+h.a.Config.Brand.Name+" through MCP ("+d+
		"/mcp), or create an API key at "+d+"/dashboard/account#keys and give it to your agent.")
}

// sendCode is route 1: email a six-digit sign-in code.
func (h *handler) sendCode(w http.ResponseWriter, r *http.Request) error {
	var in struct{ Email string }
	if err := web.Read(r, &in); err != nil {
		return err
	}
	if err := h.a.People.SendCode(r, in.Email); err != nil {
		return err
	}
	web.JSON(w, http.StatusOK, map[string]bool{"sent": true})
	return nil
}

// verify is route 2. With a code it proves the email, signs this browser
// in (making the person if new) and may claim a handle. With only a hop and
// a signed-in browser, it is "continue to this site as me": the first time
// per site the answer asks for confirm, sent back as confirm: true. With a
// hop, the answer's next is where to send the browser to finish on the site.
func (h *handler) verify(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	var in struct {
		Email, Code, Handle, Hop string
		Confirm                  bool
	}
	if err := web.Read(r, &in); err != nil {
		return err
	}
	var who access.Person
	var codeID int64
	fresh := in.Code != ""
	if fresh {
		var err error
		if codeID, err = h.a.People.MatchCode(ctx, in.Email, in.Code); err != nil {
			return err
		}
		email, _ := access.NormalEmail(in.Email)
		if who, err = h.a.People.Ensure(ctx, email); err != nil {
			return err
		}
	} else {
		c := web.CallerOf(r)
		if in.Hop == "" || c.Via != "session" {
			return web.Refuse(http.StatusBadRequest, "no_code", "Send your email and the code we emailed you.")
		}
		var err error
		if who, err = h.a.People.Get(ctx, c.ID); err != nil {
			return err
		}
	}
	if in.Handle != "" && who.Handle == "" {
		if err := access.ClaimName(ctx, h.a.DB, strings.ToLower(strings.TrimSpace(in.Handle)), "handle", who.ID, ""); err != nil {
			return err
		}
		who.Handle = strings.ToLower(strings.TrimSpace(in.Handle))
		h.a.Sites.Forget("") // a first handle: nothing was kept for it
	}
	if fresh {
		if err := h.a.People.UseCode(ctx, h.a.DB, codeID); err != nil {
			return err
		}
		if err := h.a.People.StartSession(w, r, who.ID); err != nil {
			return err
		}
	}
	out := map[string]string{"id": who.ID, "email": who.Email, "handle": who.Handle}
	if in.Hop != "" {
		hop, err := access.OpenHop(in.Hop)
		if err != nil {
			return errHop
		}
		ok := fresh || in.Confirm
		if !ok {
			if ok, err = h.a.People.SiteConfirmed(ctx, hop.Site, who.ID); err != nil {
				return err
			}
		}
		if !ok {
			out["confirm"] = hop.Host
		} else {
			out["next"] = ticket(hop, who.ID)
		}
	}
	web.JSON(w, http.StatusOK, out)
	return nil
}

// ticket is the address that finishes signing in on the hop's site.
func ticket(hop access.Hop, personID string) string {
	hop.Person = personID
	return "https://" + hop.Host + "/_sh/signin/return?ticket=" + access.SealHop(hop, ticketLife)
}

// start is route 3: send the browser to the provider. A hop from a site,
// and next (where to land after, a path here), ride along in the state cookie.
func (h *handler) start(w http.ResponseWriter, r *http.Request) error {
	keep := url.Values{"h": {r.URL.Query().Get("hop")}}
	if next := r.URL.Query().Get("next"); web.LocalPath(next) {
		keep.Set("n", next)
	}
	if !h.a.People.OAuthStart(w, r, r.PathValue("provider"), keep) {
		return web.NotFound
	}
	return nil
}

// finish is route 4: the provider's verified email picks the person.
func (h *handler) finish(w http.ResponseWriter, r *http.Request) error {
	email, kept, err := h.a.People.OAuthFinish(w, r, r.PathValue("provider"))
	if err != nil {
		return err
	}
	hop := kept.Get("h")
	who, err := h.a.People.Ensure(r.Context(), email)
	if err != nil {
		return err
	}
	if err := h.a.People.StartSession(w, r, who.ID); err != nil {
		return err
	}
	next := "/dashboard"
	if n := kept.Get("n"); web.LocalPath(n) {
		next = n
	}
	if hop != "" {
		t, err := access.OpenHop(hop)
		if err != nil {
			return errHop
		}
		next = ticket(t, who.ID)
	}
	http.Redirect(w, r, next, http.StatusFound)
	return nil
}

// signOut is route 5: this browser, or with everywhere, every browser, every
// site and every connected app.
func (h *handler) signOut(w http.ResponseWriter, r *http.Request) error {
	c := web.CallerOf(r)
	if c.ID == "" {
		return errSignIn
	}
	var in struct{ Everywhere bool }
	if r.ContentLength != 0 {
		if err := web.Read(r, &in); err != nil {
			return err
		}
	}
	var err error
	if in.Everywhere {
		err = h.a.People.EndSignIns(r.Context(), c.ID)
	} else {
		_, err = h.a.DB.ExecContext(r.Context(), `DELETE FROM sessions WHERE id_hash = $1`, access.Hash(access.Cookie(r, "sh_session")))
	}
	if err != nil {
		return err
	}
	access.SetCookie(w, r, "sh_session", "", 0)
	web.JSON(w, http.StatusOK, map[string]bool{"signed_out": true})
	return nil
}
