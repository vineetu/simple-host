// Package content is Simple Hack's content (HK3 SPEC b1 "content"). It is a stub until
// its phase builds it: its tables go in schema.sql, its routes in Mount
// (r.Handle("content", ...)), its plugs in plugs.go's init, its tool rows in
// ../tools/rows_content.go.
package content

import (
	_ "embed"

	"simplehost/app"
	"simplehost/products/hack/core"
)

// Schema is the package's tables.
//
//go:embed schema.sql
var Schema string

// Mount mounts the package's routes. Nothing yet.
func Mount(a *app.App, r *core.Router) {}
