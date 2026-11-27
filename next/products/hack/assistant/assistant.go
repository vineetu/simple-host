// Package assistant is Simple Hack's assistant (HK3 SPEC b1 "assistant"). It is a stub until
// its phase builds it: its tables go in schema.sql, its routes in Mount
// (r.Handle("assistant", ...)), its plugs in plugs.go's init, its tool rows in
// ../tools/rows_assistant.go.
package assistant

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
