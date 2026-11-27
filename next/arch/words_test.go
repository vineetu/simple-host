package arch

import (
	"go/ast"
	"strings"
	"unicode"
)

// productWords are domain nouns of a product. None may appear in a
// platform package's identifiers or strings (comments may explain). The
// list leaves out words the platform uses for itself: "event" (data-change
// events, the events table), "team" (platform teams), "entry", "submission"
// (the ChatGPT app submission kit), "site", "member".
var productWords = map[string]bool{
	"hack": true, "hacks": true, "hackathon": true, "hackathons": true, "hackherthon": true,
	"judge": true, "judges": true, "judging": true, "judged": true,
	"organiser": true, "organisers": true, "organizer": true, "organizers": true,
	"participant": true, "participants": true, "rubric": true, "rubrics": true,
}

// words splits text into lower-case words at non-letters and camelCase.
func words(s string) []string {
	var out []string
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			out = append(out, strings.ToLower(string(cur)))
			cur = cur[:0]
		}
	}
	prev := rune(0)
	for _, r := range s {
		switch {
		case !unicode.IsLetter(r):
			flush()
		case unicode.IsUpper(r) && unicode.IsLower(prev):
			flush()
			cur = append(cur, r)
		default:
			cur = append(cur, r)
		}
		prev = r
	}
	flush()
	return out
}

// checkWords: no product words in platform code (identifiers and strings).
func checkWords(t *tree) []finding {
	var out []finding
	for _, f := range t.files {
		if f.test || placeOf(f.dir).kind != "platform" {
			continue
		}
		hit := func(pos ast.Node, text string) {
			for _, w := range words(text) {
				if productWords[w] {
					out = append(out, finding{"product-words", f.at(pos.Pos()), f.dir + ": " + w,
						"the product word \"" + w + "\" in platform code: say it generically, and let the product name it"})
				}
			}
		}
		ast.Inspect(f.ast, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.ImportSpec:
				return false
			case *ast.Ident:
				hit(x, x.Name)
			case *ast.BasicLit:
				hit(x, x.Value)
			}
			return true
		})
	}
	return out
}

// brandFiles may spell Simple Host's name and domain: the brand defaults.
var brandFiles = map[string]bool{"app/app.go": true}

// checkBrand: "Simple Host" and simple-host.app are written only in the
// brand defaults; everything else says a.Config.Brand / a.Config.AppDomain
// (or a.Branded). In a product, never.
func checkBrand(t *tree) []finding {
	var out []finding
	for _, f := range t.files {
		if f.test || brandFiles[f.rel] || testStarter(f.dir) {
			continue
		}
		for _, l := range f.literals() {
			if strings.Contains(l.text, "Simple Host") || strings.Contains(l.text, "simple-host.app") {
				msg := "\"Simple Host\" or simple-host.app written in code: take the brand (a.Config.Brand.Name, a.Config.AppDomain, a.Branded)"
				if placeOf(f.dir).kind == "product" {
					msg = "a product names Simple Host: inside a product the platform never shows as Simple Host (DECISIONS 4)"
				}
				out = append(out, finding{"brand", f.at(l.pos), f.rel, msg})
			}
		}
	}
	return out
}
