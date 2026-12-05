package mcp

import (
	"encoding/base64"
	"mime"
)

// File is a body sent or answered as it is, not as JSON: a stored file, an
// image. A row's Route returns one as its body to send bytes with their
// type; DoFile reads a route's answer as one.
type File struct {
	Bytes []byte
	Type  string
	Name  string // the file name the route's Content-Disposition suggests ("" for none)
}

// result keeps file metadata and bytes available to structured clients. Supported
// images also go directly to the model in the protocol's image format.
func (f File) result() map[string]any {
	data := base64.StdEncoding.EncodeToString(f.Bytes)
	fields := map[string]any{"name": f.Name, "content_type": f.Type, "content_base64": data}
	switch f.Type {
	case "image/png", "image/jpeg", "image/webp":
		return map[string]any{"structuredContent": fields, "content": []any{map[string]any{"type": "image", "mimeType": f.Type, "data": data}}}
	}
	return result(fields)
}

// DoFile is Do for a route that answers a file (an export, an image): its
// bytes, content type and suggested name as they are. A row can return it directly
// (method "" in Route) to include its structured fields and content block.
func (c *Call) DoFile(method, path string, body any) (File, error) {
	rec, _, err := c.h.do(c.r, method, path, body)
	if err != nil {
		return File{}, err
	}
	f := File{Bytes: rec.Body.Bytes(), Type: rec.Header().Get("Content-Type")}
	if _, p, err := mime.ParseMediaType(rec.Header().Get("Content-Disposition")); err == nil {
		f.Name = p["filename"]
	}
	return f, nil
}
