package teams

func Mount(a, r any) {
	r.Handle("people", "GET /v1/a", nil)    // under another package's name
	a.Routes.Platform.Handle("GET /x", nil) // the platform mux directly
	r.Handle("teams", "GET /v1/c", nil)     // people mounts it too
}
