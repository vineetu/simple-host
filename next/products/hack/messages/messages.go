// Package messages is Simple Hack's messages (HK3 SPEC b1 "messages"). It is a stub until
// its phase builds it: its tables go in schema.sql, its routes in Mount
// (r.Handle("messages", ...)), its plugs in plugs.go's init, its tool rows in
// ../tools/rows_messages.go.
package messages

import (
	"context"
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

// Work runs the package's jobs. Nothing yet.
func Work(ctx context.Context, a *app.App) {}
