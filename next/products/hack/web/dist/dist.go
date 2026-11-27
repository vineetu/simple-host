// Package dist is Simple Hack's web app (web/hack, built by `make hack-web`),
// committed so the Go build needs no Node: files/ holds index.html, the two
// stylesheets of the pages the server writes, and hack/app/*.
package dist

import "embed"

//go:embed files
var Files embed.FS
