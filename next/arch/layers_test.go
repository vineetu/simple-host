package arch

import (
	"go/ast"
	"strconv"
	"strings"
)

// The platform's one-way order (PRINCIPLES 5). A package imports only a
// lower number. Features of one module never import each other (same
// number), and Access knows nothing of Sites or Data, Sites nothing of Data.
func platformLayer(dir string) int {
	switch {
	case dir == "core/testkit" || dir == "journeys" || strings.HasPrefix(dir, "cmd/"):
		return 99 // test starters and programs: they compose
	case dir == "core/limits":
		return 5 // the one limits table: refuses with core/web
	case strings.HasPrefix(dir, "core/") || dir == "data/core/rules" || dir == "web/dist":
		return 0 // plain helpers and the built assets: import nothing of ours
	case dir == "access/core":
		return 10
	case dir == "sites/core":
		return 20
	case dir == "data/core":
		return 30
	case dir == "app":
		return 40 // the running service: the three cores together
	case strings.HasPrefix(dir, "ops/"):
		return 60 // workflows that span modules
	case dir == "api" || dir == "mcp" || dir == "web" || dir == "compat":
		return 70 // surfaces that gather several features
	}
	return 50 // a feature: access/<x>, sites/<x>, data/<x>
}

func module0(dir string) string { return strings.Split(dir, "/")[0] }

// checkLayers: platform never imports products; a product never imports
// another product; the platform and Hack import only downward.
func checkLayers(t *tree) []finding {
	var out []finding
	for _, f := range t.files {
		from := placeOf(f.dir)
		for _, s := range f.ast.Imports {
			p := strings.Trim(s.Path.Value, `"`)
			if !strings.HasPrefix(p, module) {
				continue
			}
			to := strings.TrimPrefix(p, module)
			if msg := layerProblem(f, from, to); msg != "" {
				out = append(out, finding{"layers", f.at(s.Pos()), f.dir + " -> " + to, msg})
			}
		}
	}
	return out
}

func layerProblem(f *file, from place, to string) string {
	dst := placeOf(to)
	switch from.kind {
	case "cmd":
		return ""
	case "platform":
		if dst.kind == "product" {
			return "a platform package imports a product (" + to + "); the platform never knows a product"
		}
		if f.test || dst.kind != "platform" {
			return ""
		}
		a, b := platformLayer(f.dir), platformLayer(to)
		if m, n := module0(f.dir), module0(to); (m == "access" && (n == "sites" || n == "data")) || (m == "sites" && n == "data") {
			return f.dir + " imports " + to + ": Access knows nothing of Sites or Data, Sites nothing of Data"
		}
		if b >= a && to != f.dir {
			return f.dir + " (layer " + itoa(a) + ") imports " + to + " (layer " + itoa(b) + "): import only lower layers; a feature never imports a sibling feature"
		}
	case "product":
		if dst.kind == "product" && dst.product != from.product {
			return "product " + from.product + " imports product " + dst.product + "; products never import each other"
		}
		if dst.kind != "product" || from.product != "hack" || from.slice == dst.slice || dst.slice == "core" {
			return "" // the platform, its own folders, and Hack core
		}
		if f.test && (to == "products/hack/core/hacktest" || to == "products/hack") {
			return ""
		}
		if from.slice == "" || f.dir == "products/hack/core/hacktest" {
			return "" // the root package and the test starter compose
		}
		if to == "products/hack" {
			return "only cmd/simple-hack and the test starter import the product's root package"
		}
		return "Hack " + from.slice + " imports " + to + ": a Hack package never imports another one; reach it through core's facts, settings and hooks (core/plugs.go)"
	}
	return ""
}

func itoa(n int) string {
	if n == 99 {
		return "top"
	}
	return strconv.Itoa(n)
}

// checkCompose: only programs (cmd), a product's root package and the test
// starters call another package's Mount or Work. That is composition.
func checkCompose(t *tree) []finding {
	var out []finding
	for _, f := range t.files {
		if f.test || composes(f.dir) {
			continue
		}
		imp := f.imports()
		ast.Inspect(f.ast, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := c.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			id, ok := sel.X.(*ast.Ident)
			if !ok || imp[id.Name] == "" || imp[id.Name] == f.dir {
				return true
			}
			if name := sel.Sel.Name; strings.HasPrefix(name, "Mount") || name == "Work" {
				out = append(out, finding{"compose", f.at(c.Pos()), f.dir + " -> " + imp[id.Name] + "." + name,
					f.dir + " calls " + imp[id.Name] + "." + name + ": only cmd/<program>, the product's root package and the test starters mount and start packages"})
			}
			return true
		})
	}
	return out
}

func composes(dir string) bool {
	p := placeOf(dir)
	return p.kind == "cmd" || (p.kind == "product" && p.slice == "") || platformLayer(dir) == 99 ||
		strings.HasSuffix(dir, "/core/hacktest")
}

// checkPlugs: a Hack package fills only its own plugs. Every
// core.<Plug>.Provide, .Own and .On names its owner first, and that is the
// package making the call (core/plug.go also refuses a fact or setting
// whose declared owner differs, when the program starts).
func checkPlugs(t *tree) []finding {
	var out []finding
	for _, f := range t.files {
		from := placeOf(f.dir)
		if from.kind != "product" || f.test || from.slice == "" || from.slice == "core" {
			continue
		}
		imp := f.imports()
		ast.Inspect(f.ast, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok || len(c.Args) == 0 {
				return true
			}
			sel, ok := c.Fun.(*ast.SelectorExpr)
			if !ok || (sel.Sel.Name != "Provide" && sel.Sel.Name != "Own" && sel.Sel.Name != "On") {
				return true
			}
			plug, ok := sel.X.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pkg, ok := plug.X.(*ast.Ident)
			if !ok || imp[pkg.Name] != "products/"+from.product+"/core" {
				return true
			}
			owner := ""
			if lit, ok := c.Args[0].(*ast.BasicLit); ok {
				owner, _ = strconv.Unquote(lit.Value)
			}
			if owner != from.slice {
				out = append(out, finding{"plugs", f.at(c.Pos()), f.dir + " -> core." + plug.Sel.Name,
					f.dir + " fills core." + plug.Sel.Name + " as " + strconv.Quote(owner) + ": a package fills only its own plugs, named by its folder (" + strconv.Quote(from.slice) + ")"})
			}
			return true
		})
	}
	return out
}
