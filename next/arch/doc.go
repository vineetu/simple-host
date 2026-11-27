// Package arch holds the architecture guards: one test package that reads
// the source of this module (go/parser and regular expressions, no build,
// no database) and fails when a change breaks a rule of ARCHITECTURE.md at
// the repository root. Run it with `make arch-check` from the repository
// root, or `go test ./arch` here.
//
// Today's known exceptions are in allow.txt, one line each with a count and
// a reason. A count may only go down: a new violation fails, and so does a
// fixed one until its count is lowered. testdata/ holds one tiny fixture
// tree per rule, proving each rule fires.
package arch
