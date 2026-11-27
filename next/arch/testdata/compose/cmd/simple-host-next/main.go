package main

import (
	"simplehost/ops/admin"
	"simplehost/sites/manage"
)

func main() { manage.Mount(nil); admin.Mount(nil) }
