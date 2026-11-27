package admin

import "simplehost/sites/manage"

// Mount mounts admin, and quietly mounts manage too: composition outside cmd.
func Mount(a any) { manage.Mount(a) }
