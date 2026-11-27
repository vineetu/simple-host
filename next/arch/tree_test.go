package arch

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// module is this Go module's name: imports of its packages start with it.
const module = "simplehost/"

// A source file of the tree, parsed.
type file struct {
	rel  string // slash path from the module root, e.g. "sites/core/sites.go"
	dir  string // its package directory, e.g. "sites/core"
	test bool   // a _test.go file
	fset *token.FileSet
	ast  *ast.File
	n    int // lines
}

// The tree a check reads: every Go file, every .sql file, and the two
// registries Hack's packages plug into.
type tree struct {
	root  string
	files []*file
	sql   map[string]string // rel path -> text
}

// load reads the module at root. It skips testdata, built front-ends
// (dist), node_modules, hidden folders and this package itself.
func load(root string) (*tree, error) {
	t := &tree{root: root, sql: map[string]string{}}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel := filepath.ToSlash(strings.TrimPrefix(strings.TrimPrefix(p, root), string(filepath.Separator)))
		if d.IsDir() {
			name := d.Name()
			if rel != "" && (name == "testdata" || name == "dist" || name == "node_modules" || strings.HasPrefix(name, ".") || rel == "arch") {
				return filepath.SkipDir
			}
			return nil
		}
		switch {
		case strings.HasSuffix(rel, ".sql"):
			b, err := os.ReadFile(p)
			t.sql[rel] = string(b)
			return err
		case strings.HasSuffix(rel, ".go"):
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, p, nil, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			if isGenerated(f) {
				return nil
			}
			t.files = append(t.files, &file{rel: rel, dir: path.Dir(rel), test: strings.HasSuffix(rel, "_test.go"),
				fset: fset, ast: f, n: fset.File(f.Pos()).LineCount()})
		}
		return nil
	})
	return t, err
}

func isGenerated(f *ast.File) bool {
	for _, c := range f.Comments {
		if strings.HasPrefix(c.Text(), "Code generated") {
			return true
		}
	}
	return false
}

func (t *tree) read(rel string) (string, bool) {
	b, err := os.ReadFile(filepath.Join(t.root, filepath.FromSlash(rel)))
	return string(b), err == nil
}

func (f *file) at(p token.Pos) string { return fmt.Sprintf("%s:%d", f.rel, f.fset.Position(p).Line) }
func (f *file) line(p token.Pos) int  { return f.fset.Position(p).Line }

// imports maps each local name of an import of this module to its path
// inside the module ("sites/core").
func (f *file) imports() map[string]string {
	m := map[string]string{}
	for _, s := range f.ast.Imports {
		p, _ := strconv.Unquote(s.Path.Value)
		if !strings.HasPrefix(p, module) {
			continue
		}
		p = strings.TrimPrefix(p, module)
		name := path.Base(p)
		if s.Name != nil {
			name = s.Name.Name
		}
		m[name] = p
	}
	return m
}

// stdImports maps the local name of each standard-library import to its path.
func (f *file) stdImports() map[string]string {
	m := map[string]string{}
	for _, s := range f.ast.Imports {
		p, _ := strconv.Unquote(s.Path.Value)
		if strings.Contains(strings.Split(p, "/")[0], ".") || strings.HasPrefix(p, module) {
			continue
		}
		name := path.Base(p)
		if s.Name != nil {
			name = s.Name.Name
		}
		m[name] = p
	}
	return m
}

// A text literal in a file: a string, or a + of strings joined.
type literal struct {
	pos  token.Pos
	text string
}

func (f *file) literals() []literal {
	var out []literal
	ast.Inspect(f.ast, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.ImportSpec:
			return false
		case *ast.BinaryExpr:
			if x.Op != token.ADD {
				return true
			}
			var parts []string
			flatten(x, &parts)
			if len(parts) > 0 {
				out = append(out, literal{x.Pos(), strings.Join(parts, " ")})
			}
			return false
		case *ast.BasicLit:
			if x.Kind == token.STRING {
				s, _ := strconv.Unquote(x.Value)
				out = append(out, literal{x.Pos(), s})
			}
		}
		return true
	})
	return out
}

func flatten(e ast.Expr, parts *[]string) {
	switch x := e.(type) {
	case *ast.BinaryExpr:
		if x.Op == token.ADD {
			flatten(x.X, parts)
			flatten(x.Y, parts)
		}
	case *ast.ParenExpr:
		flatten(x.X, parts)
	case *ast.BasicLit:
		if x.Kind == token.STRING {
			s, _ := strconv.Unquote(x.Value)
			*parts = append(*parts, s)
		}
	}
}

// Where a directory sits: "cmd", "platform", or a product, with the
// product's top folder (its slice: "teams", "core", or "" for the root).
type place struct {
	kind    string // "cmd", "platform", "product"
	product string
	slice   string
}

func placeOf(dir string) place {
	parts := strings.Split(dir, "/")
	switch {
	case parts[0] == "cmd":
		return place{kind: "cmd"}
	case parts[0] == "products" && len(parts) >= 2:
		p := place{kind: "product", product: parts[1]}
		if len(parts) >= 3 {
			p.slice = parts[2]
		}
		return p
	}
	return place{kind: "platform"}
}

// A finding: which rule, where, the allowlist key, and what is wrong.
type finding struct {
	rule string
	pos  string
	key  string
	msg  string
}

// recipes names the ARCHITECTURE.md recipe a rule's failure sends you to.
var recipes = map[string]string{
	"layers":        "Add a platform capability / Add a product feature (the layer tables)",
	"compose":       "Add a NEW product",
	"plugs":         "One Hack package needs something from another",
	"tables":        "Add a table",
	"product-words": "Add a platform capability",
	"brand":         "Add a platform capability (step 4: the brand)",
	"routes":        "Add a route",
	"tools":         "Add a tool for AI apps",
	"mail":          "Add an email",
	"jobs":          "Add a scheduled job",
	"env":           "Add a setting",
	"files":         "Add a platform capability (storage is the platform's)",
	"http":          "Add a platform capability (outside calls go through a.HTTP)",
	"db":            "Add a table (one database, opened by app.New)",
	"size-file":     "Fix a bug / When a change does not fit (split by owner, not by line count)",
	"size-func":     "Fix a bug / When a change does not fit",
	"flag":          "Add a setting",
}

func (x finding) String() string {
	return fmt.Sprintf("[%s] %s: %s\n    follow ARCHITECTURE.md, recipe %q.\n    an exception needs the owner's rule and a line in next/arch/allow.txt: %s | %s | <count> | <reason>",
		x.rule, x.pos, x.msg, recipes[x.rule], x.rule, x.key)
}

// An allowlist entry: today's known violations of one rule at one place.
type allowed struct {
	count  int
	reason string
	line   int
}

// readAllow parses allow.txt: "rule | key | count | reason" per line.
func readAllow(p string) (map[string]allowed, []string) {
	m := map[string]allowed{}
	var bad []string
	fh, err := os.Open(p)
	if err != nil {
		return m, nil
	}
	defer fh.Close()
	s := bufio.NewScanner(fh)
	for n := 1; s.Scan(); n++ {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, " | ")
		c, err := strconv.Atoi(strings.TrimSpace(get(f, 2)))
		if len(f) != 4 || err != nil || c < 1 || strings.TrimSpace(f[3]) == "" {
			bad = append(bad, fmt.Sprintf("allow.txt:%d: want \"rule | key | count | reason\", with a count of 1 or more and a reason", n))
			continue
		}
		m[f[0]+" | "+f[1]] = allowed{c, f[3], n}
	}
	return m, bad
}

func get(f []string, i int) string {
	if i < len(f) {
		return f[i]
	}
	return ""
}

// judge compares findings with the allowlist: a key with more findings
// than allowed fails (all its findings are shown), and so does an entry
// whose count is now higher than what is found (lower it: the ratchet).
func judge(found []finding, allow map[string]allowed) []string {
	byKey := map[string][]finding{}
	for _, x := range found {
		k := x.rule + " | " + x.key
		byKey[k] = append(byKey[k], x)
	}
	var out []string
	for k, xs := range byKey {
		if a, ok := allow[k]; ok && len(xs) <= a.count {
			if len(xs) < a.count {
				out = append(out, fmt.Sprintf("allow.txt:%d: %q is down to %d (allowed %d). Good: lower the count to %d.", a.line, k, len(xs), a.count, len(xs)))
			}
			continue
		}
		for _, x := range xs {
			out = append(out, x.String())
		}
	}
	for k, a := range allow {
		if _, ok := byKey[k]; !ok {
			out = append(out, fmt.Sprintf("allow.txt:%d: %q no longer happens. Good: delete the line.", a.line, k))
		}
	}
	sort.Strings(out)
	return out
}
