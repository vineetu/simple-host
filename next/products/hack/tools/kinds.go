package tools

import (
	"encoding/base64"
	"net/url"
	"strings"

	"simplehost/mcp"
)

// Kind is a tool's label (SPEC b1): what it does to the world. Its four
// hints follow from it, so no row sets a hint by hand.
type Kind int

const (
	Read        Kind = 1 << iota // reads only
	Change                       // changes Simple Hack's data
	Destructive                  // removes or takes something away, or sends mail that cannot be unsent
	External                     // publishes content, enables outside access or sends mail
	Repeatable                   // repeating the write has no further effect
)

// Route is the route a tool replays as the caller: method, path, body. A
// route answering a file uses file (method "" answers body as it is).
type Route = func(c *mcp.Call) (method, path string, body any, err error)

// rows is the table, in the order the rows files add them.
var rows []mcp.Tool

// handle adds one row: the name (hack_<verb>_<thing>, SPEC b1), its kind,
// a title, a one-line description, the input and output schemas (always
// declared), and the route it replays. Called once per tool, from the
// init of tools/rows_<package>.go.
func handle(name string, k Kind, title, about string, input, output map[string]any, route Route, secretFields ...string) {
	rows = append(rows, mcp.Tool{Name: name, Title: title, About: about, Input: input, Output: output, Route: route, SecretFields: secretFields,
		ReadOnly: k&Read != 0, Idempotent: k&(Read|Repeatable) != 0, Destructive: k&Destructive != 0, OpenWorld: k&External != 0})
}

// operatorOnly marks the last row added as the operator's (listed and
// answered for the operator only).
func operatorOnly() { rows[len(rows)-1].Operator = true }

// E is an event's routes: /v1/hack/events/{slug}.
const E = "/v1/hack/events/{slug}"

// at is a route to path, its {names} filled from the arguments of those
// names, with the body picked from fields (none: no body).
func at(method, path string, fields ...string) Route {
	return func(c *mcp.Call) (string, string, any, error) {
		var body any
		if len(fields) > 0 {
			body = c.Pick(fields...)
		}
		return method, fill(c, path), body, nil
	}
}

// fill puts each {name} of path from the argument of that name.
func fill(c *mcp.Call, path string) string {
	for {
		i := strings.Index(path, "{")
		j := strings.Index(path, "}")
		if i < 0 || j < i {
			return path
		}
		path = path[:i] + url.PathEscape(c.Str(path[i+1:j])) + path[j+1:]
	}
}

// file is a route answering a file: the file comes back named, as base64.
func file(path string) Route {
	return func(c *mcp.Call) (string, string, any, error) {
		f, err := c.DoFile("GET", fill(c, path), nil)
		return "", "", map[string]any{"name": f.Name, "content_type": f.Type, "content_base64": base64.StdEncoding.EncodeToString(f.Bytes)}, err
	}
}

// Schema helpers.
func str(d string) map[string]any     { return map[string]any{"type": "string", "description": d} }
func boolean(d string) map[string]any { return map[string]any{"type": "boolean", "description": d} }
func integer(d string) map[string]any { return map[string]any{"type": "integer", "description": d} }
func object(d string) map[string]any  { return map[string]any{"type": "object", "description": d} }
func list(d string, item map[string]any) map[string]any {
	return map[string]any{"type": "array", "description": d, "items": item}
}
func enum(d string, values ...string) map[string]any {
	return map[string]any{"type": "string", "description": d, "enum": values}
}

// in is an input schema: name, schema pairs; a name ending in "!" is required.
func in(pairs ...any) map[string]any { return obj(pairs) }

// out is a declared output schema, in the same form as in.
func out(pairs ...any) map[string]any { return obj(pairs) }

func obj(pairs []any) map[string]any {
	props, req := map[string]any{}, []string{}
	for i := 0; i+1 < len(pairs); i += 2 {
		name := pairs[i].(string)
		if n, ok := strings.CutSuffix(name, "!"); ok {
			name = n
			req = append(req, name)
		}
		props[name] = pairs[i+1]
	}
	s := map[string]any{"type": "object", "properties": props}
	if len(req) > 0 {
		s["required"] = req
	}
	return s
}

// slug is the event argument every event tool takes.
var slug = str("The event's name in its address, as in simple-hack.app/e/<slug>.")

func nullable(s map[string]any) map[string]any { s["type"] = []any{s["type"], "null"}; return s }
func chars(label string, min, max int) map[string]any {
	return map[string]any{"type": "string", "description": label, "minLength": min, "maxLength": max}
}
func whole(label string, min, max int) map[string]any {
	return map[string]any{"type": "integer", "description": label, "minimum": min, "maximum": max}
}
func items(label string, min, max int, item map[string]any) map[string]any {
	s := list(label, item)
	s["minItems"], s["maxItems"] = min, max
	return s
}
func fields(pairs ...any) map[string]any {
	s := in(pairs...)
	s["additionalProperties"] = false
	return s
}
