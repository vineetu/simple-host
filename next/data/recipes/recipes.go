// Package recipes holds the page recipes: for each common job, the data
// setup, a working page and who can see what. Every AI app gets the same
// text, from GET /v1/recipes/{topic}.
package recipes

import (
	"embed"
	"net/http"
	"slices"
	"strings"
	"text/template"

	"simplehost/app"
	"simplehost/core/web"
)

//go:embed text/*.md
var files embed.FS

// Topics are the recipes, one per way data is shared.
var Topics = []string{"inbox", "public", "personal", "comments", "portal", "gallery"}

var texts = template.Must(template.ParseFS(files, "text/*.md"))

// Text is a recipe with the site's name filled in.
func Text(cfg app.Config, topic, site string) (string, error) {
	return render(cfg, topic, site, "", false)
}

func render(cfg app.Config, topic, site, owner string, scoped bool) (string, error) {
	if !slices.Contains(Topics, topic) {
		return "", web.Refuse(http.StatusNotFound, "no_recipe", "Ask for one of: "+strings.Join(Topics, ", ")+".")
	}
	if site == "" && !scoped {
		site = "my-site"
	}
	if scoped && (owner == "" || site == "") {
		return "", web.Refuse(http.StatusBadRequest, "missing_scope", "Give the site name and its owner.")
	}
	var b strings.Builder
	err := texts.ExecuteTemplate(&b, topic+".md", struct {
		Site, Domain, Name, Owner string
		Scoped                    bool
	}{site, cfg.AppDomain, cfg.Brand.Name, owner, scoped})
	return b.String(), err
}

// Mount adds the recipe route on the platform.
func Mount(a *app.App) { mount(a, false) }

// MountScoped serves recipes for products with fixed, owner-scoped sites.
func MountScoped(a *app.App) { mount(a, true) }

func mount(a *app.App, scoped bool) {
	a.Routes.Platform.Handle("GET /v1/recipes/{topic}", web.Func(func(w http.ResponseWriter, r *http.Request) error {
		text, err := render(a.Config, r.PathValue("topic"), r.URL.Query().Get("site"), r.URL.Query().Get("owner"), scoped)
		if err != nil {
			return err
		}
		web.JSON(w, http.StatusOK, map[string]string{"topic": r.PathValue("topic"), "text": text})
		return nil
	}))
}
