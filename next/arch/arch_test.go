package arch

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// checks is every rule, in the order ARCHITECTURE.md lists them.
var checks = []struct {
	name string
	run  func(*tree) []finding
}{
	{"layers", checkLayers},
	{"compose", checkCompose},
	{"plugs", checkPlugs},
	{"tables", checkTables},
	{"product-words", checkWords},
	{"brand", checkBrand},
	{"routes", checkRoutes},
	{"tools", checkTools},
	{"second-way", checkSecondWay},
	{"env", checkEnv},
	{"size", checkSize},
	{"flag", checkFlags},
}

func runAll(t *tree) []finding {
	var all []finding
	for _, c := range checks {
		all = append(all, c.run(t)...)
	}
	return all
}

// TestArchitecture runs every rule over this module. Today's exceptions
// are in allow.txt; anything new fails with the rule, the place and the
// recipe to follow.
func TestArchitecture(t *testing.T) {
	tr, err := load("..")
	if err != nil {
		t.Fatal(err)
	}
	allow, bad := readAllow("allow.txt")
	problems := append(bad, judge(runAll(tr), allow)...)
	for _, p := range problems {
		t.Error(p)
	}
	if len(problems) > 0 {
		t.Logf("%d architecture problems. Read ARCHITECTURE.md at the repository root before changing allow.txt.", len(problems))
	}
}

// TestEachRuleFires runs each rule over its fixture tree in testdata/,
// which breaks it on purpose, and over testdata/good, which breaks none.
func TestEachRuleFires(t *testing.T) {
	cases := []struct {
		dir, rule, want string
	}{
		{"layers-platform", "layers", "platform package imports a product"},
		{"layers-platform", "layers", "a feature never imports a sibling feature"},
		{"layers-platform", "layers", "Access knows nothing of Sites"},
		{"layers-products", "layers", "products never import each other"},
		{"layers-hack", "layers", "a Hack package never imports another one"},
		{"layers-hack", "layers", "only cmd/simple-hack and the test starter"},
		{"compose", "compose", "only cmd/<program>"},
		{"plugs", "plugs", "a package fills only its own plugs"},
		{"tables", "tables", "created in"},
		{"tables", "tables", "which access/core owns"},
		{"tables", "tables", "products/hack/judging owns"},
		{"tables", "tables", "platform table people"},
		{"tables", "tables", "CREATE TABLE hack_extra in Go code"},
		{"words", "product-words", "\"judge\""},
		{"words", "product-words", "\"hackathon\""},
		{"words", "brand", "take the brand"},
		{"words", "brand", "a product names Simple Host"},
		{"routes", "routes", "mounts on the platform's mux directly"},
		{"routes", "routes", "under the name \"people\""},
		{"routes", "routes", "one package answers each route"},
		{"tools", "tools", "built outside"},
		{"tools", "tools", "outside tools/rows_<package>.go"},
		{"tools", "tools", "one row per tool"},
		{"second-way", "mail", "sends mail itself"},
		{"second-way", "mail", "mail provider"},
		{"second-way", "jobs", "ticker outside Work"},
		{"second-way", "jobs", "goroutine outside Work"},
		{"second-way", "env", "reads the environment"},
		{"second-way", "files", "writes files"},
		{"second-way", "db", "opens its own database"},
		{"second-way", "http", "own client"},
		{"env", "env", "outside app.FromEnv"},
		{"size", "size-file", "over 600"},
		{"size", "size-func", "over 120"},
		{"flag", "flag", "package-level switch Verbose"},
		{"flag", "flag", "package-level switch fromEnv"},
	}
	found := map[string][]finding{}
	for _, c := range cases {
		if _, ok := found[c.dir]; !ok {
			tr, err := load(filepath.Join("testdata", c.dir))
			if err != nil {
				t.Fatal(err)
			}
			found[c.dir] = runAll(tr)
		}
		if !has(found[c.dir], c.rule, c.want) {
			t.Errorf("testdata/%s: rule %s did not fire with %q; it found:\n%s", c.dir, c.rule, c.want, list(found[c.dir]))
		}
	}
	tr, err := load(filepath.Join("testdata", "good"))
	if err != nil {
		t.Fatal(err)
	}
	if got := runAll(tr); len(got) > 0 {
		t.Errorf("testdata/good breaks no rule, but the guard says:\n%s", list(got))
	}
	if _, err := os.Stat(filepath.Join("..", "..", "ARCHITECTURE.md")); err != nil {
		t.Errorf("the failure messages point to ARCHITECTURE.md at the repository root, which is missing")
	}
}

// TestAllowRatchet: an allowlisted count may only go down.
func TestAllowRatchet(t *testing.T) {
	x := []finding{{"tables", "a.go:1", "k", "m"}, {"tables", "a.go:2", "k", "m"}}
	if got := judge(x, map[string]allowed{"tables | k": {2, "r", 1}}); len(got) != 0 {
		t.Errorf("two allowed, two found: %v", got)
	}
	if got := judge(x, map[string]allowed{"tables | k": {1, "r", 1}}); len(got) != 2 {
		t.Errorf("one allowed, two found: want both shown, got %v", got)
	}
	if got := judge(x[:1], map[string]allowed{"tables | k": {2, "r", 1}}); len(got) != 1 || !strings.Contains(got[0], "lower the count") {
		t.Errorf("fewer found than allowed: want a lower-the-count failure, got %v", got)
	}
	if got := judge(nil, map[string]allowed{"tables | k": {2, "r", 1}}); len(got) != 1 || !strings.Contains(got[0], "delete the line") {
		t.Errorf("none found: want a delete-the-line failure, got %v", got)
	}
}

func has(fs []finding, rule, want string) bool {
	for _, f := range fs {
		if f.rule == rule && strings.Contains(f.String(), want) {
			return true
		}
	}
	return false
}

func list(fs []finding) string {
	var b strings.Builder
	for _, f := range fs {
		b.WriteString("  " + f.String() + "\n")
	}
	return b.String()
}
