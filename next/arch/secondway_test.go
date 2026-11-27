package arch

import (
	"go/ast"
	"go/token"
	"path"
	"strings"
)

// The platform's one way for each thing a product might be tempted to do
// itself. A call or import here, in a product, is a second way.
var secondWays = map[string]struct{ rule, msg string }{
	"net/smtp":            {"mail", "a product sends mail itself: use a.Mail.Send / a.Mail.Deliver (core/mail)"},
	"os.Getenv":           {"env", "a product reads the environment: settings come from app.Config (app.FromEnv) or the product's Config in program.go"},
	"os.LookupEnv":        {"env", ""},
	"os.Environ":          {"env", ""},
	"os.Setenv":           {"env", ""},
	"time.NewTicker":      {"jobs", "a ticker outside Work: a timed job is one line in the package's Work, started by the product's Jobs"},
	"time.Tick":           {"jobs", ""},
	"time.AfterFunc":      {"jobs", ""},
	"os.WriteFile":        {"files", "a product writes files: storage is the platform's (a.Sites.Stage/Commit, a.Data.PutFile)"},
	"os.Create":           {"files", ""},
	"os.CreateTemp":       {"files", ""},
	"os.OpenFile":         {"files", ""},
	"os.Mkdir":            {"files", ""},
	"os.MkdirAll":         {"files", ""},
	"os.MkdirTemp":        {"files", ""},
	"os.Remove":           {"files", ""},
	"os.RemoveAll":        {"files", ""},
	"os.Rename":           {"files", ""},
	"ioutil.WriteFile":    {"files", ""},
	"sql.Open":            {"db", "a product opens its own database: there is one, a.DB, opened by app.New"},
	"http.Get":            {"http", "a product calls out with its own client: use a.HTTP (or a.Guarded for addresses a browser gave)"},
	"http.Post":           {"http", ""},
	"http.PostForm":       {"http", ""},
	"http.Head":           {"http", ""},
	"http.DefaultClient":  {"http", ""},
	"http.ListenAndServe": {"http", "a product starts its own server: the program (cmd) serves"},
}

func secondWay(name string) (string, string) {
	w := secondWays[name]
	if w.msg == "" {
		for k, v := range secondWays {
			if v.rule == w.rule && v.msg != "" && strings.SplitN(k, ".", 2)[0] == strings.SplitN(name, ".", 2)[0] {
				return w.rule, v.msg
			}
		}
		for _, v := range secondWays {
			if v.rule == w.rule && v.msg != "" {
				return w.rule, v.msg
			}
		}
	}
	return w.rule, w.msg
}

// checkSecondWay: inside a product, no second way of doing a platform
// thing. Reading the environment is allowed only in the product's
// program.go (its Config); tickers and goroutines only in a func Work (or
// work, or the product's Jobs) or a jobs*.go / work*.go file of the slice.
func checkSecondWay(t *tree) []finding {
	var out []finding
	for _, f := range t.files {
		p := placeOf(f.dir)
		if f.test || p.kind != "product" || testStarter(f.dir) {
			continue
		}
		std := f.stdImports()
		for _, s := range f.ast.Imports {
			if strings.Trim(s.Path.Value, `"`) == "net/smtp" {
				rule, msg := secondWay("net/smtp")
				out = append(out, finding{rule, f.at(s.Pos()), f.dir + ": net/smtp", msg})
			}
		}
		for _, l := range f.literals() {
			if strings.Contains(l.text, "api.resend.com") || strings.Contains(l.text, "smtp.") {
				out = append(out, finding{"mail", f.at(l.pos), f.dir + ": mail provider", "a product talks to the mail provider: use a.Mail"})
			}
		}
		out = append(out, secondWayCalls(f, p, std)...)
	}
	return out
}

func secondWayCalls(f *file, p place, std map[string]string) []finding {
	var out []finding
	workFile := strings.HasPrefix(path.Base(f.rel), "work") || strings.HasPrefix(path.Base(f.rel), "jobs")
	program := path.Base(f.rel) == "program.go" && p.slice == ""
	var walk func(n ast.Node, inWork bool)
	walk = func(n ast.Node, inWork bool) {
		ast.Inspect(n, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.FuncDecl:
				if x.Body != nil {
					walk(x.Body, inWork || x.Name.Name == "Work" || x.Name.Name == "work" || x.Name.Name == "Jobs")
				}
				return false
			case *ast.CompositeLit:
				if exprText(x.Type) == "http.Client" {
					rule, msg := secondWay("http.Get")
					out = append(out, finding{rule, f.at(x.Pos()), f.dir + ": http.Client", msg + " (http.Client{})"})
				}
			case *ast.GoStmt:
				if !inWork && !workFile {
					out = append(out, finding{"jobs", f.at(x.Pos()), f.dir + ": go statement",
						"a goroutine outside Work: background work is a job in the package's Work (a request that streams does its work in the handler)"})
				}
			case *ast.SelectorExpr:
				id, ok := x.X.(*ast.Ident)
				if !ok || std[id.Name] == "" {
					return true
				}
				name := path.Base(std[id.Name]) + "." + x.Sel.Name
				rule, msg := secondWay(name)
				if rule == "" || (rule == "env" && program) || (rule == "jobs" && (inWork || workFile)) {
					return true
				}
				out = append(out, finding{rule, f.at(x.Pos()), f.dir + ": " + name, msg + " (" + name + ")"})
			}
			return true
		})
	}
	for _, d := range f.ast.Decls {
		walk(d, false)
	}
	return out
}

// envHomes may read the environment: the config (app.FromEnv), programs,
// a product's program.go, and the test starters.
func envHome(f *file) bool {
	p := placeOf(f.dir)
	return f.dir == "app" || p.kind == "cmd" || testStarter(f.dir) || (p.kind == "product" && p.slice == "" && path.Base(f.rel) == "program.go")
}

// checkEnv: the environment is read in one place per program.
func checkEnv(t *tree) []finding {
	var out []finding
	for _, f := range t.files {
		if f.test || envHome(f) || placeOf(f.dir).kind == "product" { // products: checkSecondWay
			continue
		}
		std := f.stdImports()
		ast.Inspect(f.ast, func(n ast.Node) bool {
			x, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if id, ok := x.X.(*ast.Ident); ok && std[id.Name] == "os" && (x.Sel.Name == "Getenv" || x.Sel.Name == "LookupEnv" || x.Sel.Name == "Environ") {
				out = append(out, finding{"env", f.at(x.Pos()), f.dir + ": os." + x.Sel.Name,
					"the environment read outside app.FromEnv: add a field to app.Config, read once there"})
			}
			return true
		})
	}
	return out
}

// Tripwires for band-aids: long files, long functions, package-level
// switches.
const (
	maxFileLines = 600
	maxFuncLines = 120
)

func checkSize(t *tree) []finding {
	var out []finding
	for _, f := range t.files {
		if f.test {
			continue
		}
		if f.n > maxFileLines {
			out = append(out, finding{"size-file", f.rel + ":1", f.rel,
				f.rel + " has " + itoa3(f.n) + " lines (over 600): split it by owner (one rule, one feature per file), not by line count"})
		}
		for _, d := range f.ast.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			if n := f.line(fd.End()) - f.line(fd.Pos()) + 1; n > maxFuncLines {
				out = append(out, finding{"size-func", f.at(fd.Pos()), f.rel + ": " + funcName(fd),
					funcName(fd) + " has " + itoa3(n) + " lines (over 120): one job per function; a table beats a branch per case"})
			}
		}
	}
	return out
}

func funcName(fd *ast.FuncDecl) string {
	if fd.Recv != nil && len(fd.Recv.List) > 0 {
		return "(" + strings.TrimPrefix(exprText(starless(fd.Recv.List[0].Type)), "?") + ")." + fd.Name.Name
	}
	return fd.Name.Name
}

func starless(e ast.Expr) ast.Expr {
	if s, ok := e.(*ast.StarExpr); ok {
		return s.X
	}
	if g, ok := e.(*ast.IndexExpr); ok {
		return g.X
	}
	return e
}

func itoa3(n int) string {
	s := ""
	for n > 0 || s == "" {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}

// checkFlags: a package-level boolean or an environment switch is a
// special case waiting to happen. Settings live in app.Config (or the
// product's Config); limits in core/limits.
func checkFlags(t *tree) []finding {
	var out []finding
	for _, f := range t.files {
		if f.test || testStarter(f.dir) {
			continue
		}
		for _, d := range f.ast.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.VAR {
				continue
			}
			for _, s := range g.Specs {
				v := s.(*ast.ValueSpec)
				if !switchVar(v) {
					continue
				}
				for _, n := range v.Names {
					out = append(out, finding{"flag", f.at(n.Pos()), f.rel + ": " + n.Name,
						"package-level switch " + n.Name + ": a setting is a field of app.Config (a product: its Config), read once at start"})
				}
			}
		}
	}
	return out
}

func switchVar(v *ast.ValueSpec) bool {
	if id, ok := v.Type.(*ast.Ident); ok && id.Name == "bool" {
		return true
	}
	for _, e := range v.Values {
		found := false
		ast.Inspect(e, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.Ident:
				found = found || ((x.Name == "true" || x.Name == "false") && e == ast.Expr(x))
			case *ast.SelectorExpr:
				t := exprText(x)
				found = found || t == "os.Getenv" || t == "os.LookupEnv" || strings.HasPrefix(t, "flag.")
			}
			return !found
		})
		if found {
			return true
		}
	}
	return false
}
