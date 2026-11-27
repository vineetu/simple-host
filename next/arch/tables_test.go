package arch

import (
	"path"
	"regexp"
	"sort"
	"strings"
)

var (
	createTable = regexp.MustCompile(`(?is)\bcreate\s+table\s+(?:if\s+not\s+exists\s+)?([a-z_][a-z0-9_]*)`)
	looksSQL    = regexp.MustCompile(`(?is)^\s*(select|insert|update|delete|with|create|alter|drop|truncate|lock)\b|\bselect\b.+\bfrom\b|\binsert\s+into\b|\bdelete\s+from\b|\bupdate\s+[a-z_]+\s+set\b`)
	tableRef    = regexp.MustCompile(`(?i)\b(?:from|join|into|update|truncate|table(?:\s+if\s+(?:not\s+)?exists)?)\s+([a-z_][a-z0-9_]*)`)
)

// owners is every table created in a schema file, with the package that
// owns it (the folder of that schema.sql).
func owners(t *tree) (map[string]string, []finding) {
	created := map[string][]string{}
	files := make([]string, 0, len(t.sql))
	for rel := range t.sql {
		files = append(files, rel)
	}
	sort.Strings(files)
	for _, rel := range files {
		for _, m := range createTable.FindAllStringSubmatch(stripSQLComments(t.sql[rel]), -1) {
			name := strings.ToLower(m[1])
			created[name] = append(created[name], rel)
		}
	}
	own := map[string]string{}
	var out []finding
	for name, where := range created {
		own[name] = path.Dir(where[0])
		if len(where) > 1 {
			out = append(out, finding{"tables", where[1] + ":1", "created twice: " + name,
				"table " + name + " is created in " + strings.Join(where, " and ") + ": every table is created in exactly one schema.sql, its owner's"})
		}
	}
	return own, out
}

func stripSQLComments(s string) string {
	var b strings.Builder
	for _, line := range strings.Split(s, "\n") {
		if i := strings.Index(line, "--"); i >= 0 {
			line = line[:i]
		}
		b.WriteString(line + "\n")
	}
	return b.String()
}

// sameOwner: a file in dir may name a table whose schema.sql is in owner.
// Platform (PRINCIPLES 1): the owning module, <module>/core/schema.sql
// belonging to every package of <module>, and core/db's to core/db and ops.
// A product: the owning slice (its subfolders too).
func sameOwner(dir, owner string) bool {
	if dir == owner || dir == "core/db" { // core/db applies every schema and its numbered upgrades
		return true
	}
	p, q := placeOf(dir), placeOf(owner)
	if p.kind == "platform" && q.kind == "platform" {
		if owner == "core/db" {
			return module0(dir) == "ops"
		}
		return strings.HasSuffix(owner, "/core") && module0(dir) == module0(owner)
	}
	return p.kind == "product" && q.kind == "product" && p.product == q.product && p.slice == q.slice && p.slice != ""
}

// checkTables: every table is created once, in a schema file, and SQL that
// names a table appears only in the package that owns it. Tests may set up
// rows directly (a fixture is not a second owner).
func checkTables(t *tree) []finding {
	own, out := owners(t)
	for _, f := range t.files {
		if f.test || testStarter(f.dir) || strings.HasSuffix(f.dir, "-copy") && placeOf(f.dir).kind == "cmd" {
			continue // tests and their starters set up rows; the one-time copy programs move every table
		}
		for _, l := range f.literals() {
			if !looksSQL.MatchString(l.text) {
				continue
			}
			seen := map[string]bool{}
			for _, m := range createTable.FindAllStringSubmatch(l.text, -1) {
				name := strings.ToLower(m[1])
				if f.dir != "data/core" && placeOf(f.dir).kind != "cmd" && f.dir != "core/db" {
					out = append(out, finding{"tables", f.at(l.pos), f.dir + " creates " + name,
						"CREATE TABLE " + name + " in Go code: a table is created in its owner's schema.sql (a product: a new product schema step)"})
				}
				seen[name] = true
			}
			for _, m := range tableRef.FindAllStringSubmatch(l.text, -1) {
				name := strings.ToLower(m[1])
				owner, known := own[name]
				if !known || seen[name] || sameOwner(f.dir, owner) {
					continue
				}
				seen[name] = true
				msg := f.dir + " names table " + name + " in SQL, which " + owner + " owns: call a function of its owner instead"
				if placeOf(f.dir).kind == "product" && placeOf(owner).kind == "platform" {
					msg = "a product opens its own SQL to the platform table " + name + " (owner " + owner + "): call the platform function instead"
				}
				out = append(out, finding{"tables", f.at(l.pos), f.dir + " -> " + name, msg})
			}
		}
	}
	return out
}

// testStarter: the packages that start a program for tests (non-test files).
func testStarter(dir string) bool {
	return dir == "core/testkit" || strings.HasSuffix(dir, "/core/hacktest")
}
