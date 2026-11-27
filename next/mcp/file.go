package mcp

import "mime"

// File is a body sent or answered as it is, not as JSON: a stored file, an
// image. A row's Route returns one as its body to send bytes with their
// type; DoFile reads a route's answer as one.
type File struct {
	Bytes []byte
	Type  string
	Name  string // the file name the route's Content-Disposition suggests ("" for none)
}

// DoFile is Do for a route that answers a file (an export, an image): its
// bytes, content type and suggested name as they are. A row answering one
// builds its own result from it (method "" in Route).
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
