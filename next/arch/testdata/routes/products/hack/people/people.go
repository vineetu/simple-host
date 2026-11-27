package people

func Mount(a, r any) {
	r.Handle("people", "GET /v1/c", nil)
}
