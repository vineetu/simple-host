package arch

import (
	"go/ast"
	"go/token"
	"path"
	"strconv"
	"strings"
)

// Where Hack's router and tool rows live.
const (
	routerFile = "products/hack/core/router.go"
	toolsDir   = "products/hack/tools"
)

// A route registration found in code.
type mount struct {
	f       *file
	pos     token.Pos
	method  string // Handle, Page, Extra (Hack's Router) or the platform mux's Handle
	owner   string // the package name a Hack call passes
	pattern string
	mux     string // Platform, Site, Page
}

// mounts finds every route registration with literal arguments.
func mounts(f *file) []mount {
	var out []mount
	ast.Inspect(f.ast, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := c.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		lit := func(i int) string {
			if i < len(c.Args) {
				if b, ok := c.Args[i].(*ast.BasicLit); ok && b.Kind == token.STRING {
					s, _ := strconv.Unquote(b.Value)
					return s
				}
			}
			return ""
		}
		name := sel.Sel.Name
		chain := exprText(sel.X)
		switch {
		case strings.Contains(chain, "Routes.") && (name == "Handle" || name == "HandleFunc"):
			out = append(out, mount{f, c.Pos(), "mux." + name, "", lit(0), path.Ext("x." + chain)[1:]})
		case chain == "http" && (name == "Handle" || name == "HandleFunc"):
			out = append(out, mount{f, c.Pos(), "http." + name, "", lit(0), "default"})
		case (name == "Handle" || name == "Page" || name == "Extra") && lit(0) != "" && lit(1) != "":
			out = append(out, mount{f, c.Pos(), name, lit(0), lit(1), hackMux(name)})
		}
		return true
	})
	return out
}

func exprText(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return exprText(x.X) + "." + x.Sel.Name
	}
	return "?"
}

// checkRoutes: a product slice mounts only on core.Router, only under its
// own name, and no pattern is answered by two packages. There is no frozen
// route list: the router refuses a pattern registered twice when it starts.
func checkRoutes(t *tree) []finding {
	var out []finding
	by := map[string]string{} // mux + pattern -> first dir
	for _, f := range t.files {
		if f.test {
			continue
		}
		p := placeOf(f.dir)
		for _, m := range mounts(f) {
			if !strings.Contains(m.method, ".") && p.kind != "product" {
				continue // Handle(name, pattern, ...) is Hack's Router; elsewhere it is something else
			}
			if p.kind == "product" && f.rel != routerFile && strings.Contains(m.method, ".") {
				out = append(out, finding{"routes", f.at(m.pos), f.dir + ": " + m.method,
					"a product mounts on the platform's mux directly (" + m.method + "): mount on core.Router (r.Handle, r.Page) in your package's Mount"})
				continue
			}
			if p.kind == "product" && p.slice != "" && p.slice != "core" && !strings.Contains(m.method, ".") && m.owner != p.slice {
				out = append(out, finding{"routes", f.at(m.pos), f.dir + " mounts as " + m.owner,
					f.dir + " mounts " + m.pattern + " under the name \"" + m.owner + "\": a package mounts only its own routes, as " + strconv.Quote(p.slice)})
			}
			if m.pattern == "" {
				continue
			}
			k := p.kind + p.product + ":" + m.mux + " " + m.pattern // a product's routes and the platform's are separate programs' choice
			if prev, ok := by[k]; ok && prev != f.dir {
				out = append(out, finding{"routes", f.at(m.pos), "two packages: " + k,
					m.pattern + " is mounted by " + prev + " and " + f.dir + ": one package answers each route"})
			}
			by[k] = f.dir
		}
	}
	return out
}

// checkTools: a product's tools are rows of its tool table. No product
// builds an mcp.Tool outside products/hack/tools; each row is one
// handle("<name>", ...) call in tools/rows_<package>.go, and no name has two
// rows. Each row's hints and declared output schema are checked by the
// tools package's own test, on the built table.
func checkTools(t *tree) []finding {
	var out []finding
	seen := map[string]string{}
	for _, f := range t.files {
		if !f.test && placeOf(f.dir).kind == "product" {
			out = append(out, toolCode(f, seen)...)
		}
	}
	return out
}

func toolCode(f *file, seen map[string]string) []finding {
	var out []finding
	inTools := f.dir == toolsDir
	rowsFile := inTools && strings.HasPrefix(path.Base(f.rel), "rows_")
	ast.Inspect(f.ast, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CompositeLit:
			if exprText(x.Type) == "mcp.Tool" && !inTools {
				out = append(out, finding{"tools", f.at(x.Pos()), f.dir + ": mcp.Tool", "a tool row built outside " + toolsDir + ": every tool is a row of the tool table"})
			}
		case *ast.CallExpr:
			id, ok := x.Fun.(*ast.Ident)
			if !ok || id.Name != "handle" || !inTools || len(x.Args) == 0 {
				return true
			}
			b, _ := x.Args[0].(*ast.BasicLit)
			name := ""
			if b != nil {
				name, _ = strconv.Unquote(b.Value)
			}
			switch {
			case !rowsFile:
				out = append(out, finding{"tools", f.at(x.Pos()), f.rel + ": handle outside rows", "a tool row outside tools/rows_<package>.go"})
			case name == "":
				out = append(out, finding{"tools", f.at(x.Pos()), f.rel + ": unnamed row", "a tool row's name is a literal string"})
			case seen[name] != "":
				out = append(out, finding{"tools", f.at(x.Pos()), "two rows: " + name, "tool " + name + " has a row in " + seen[name] + " already: one row per tool"})
			default:
				seen[name] = f.at(x.Pos())
			}
		}
		return true
	})
	return out
}

// hackMux is the platform mux a Hack Router method mounts on.
func hackMux(method string) string {
	if method == "Page" {
		return "Page"
	}
	return "Platform"
}
