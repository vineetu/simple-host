package teams

import "simplehost/products/hack/core"

const q = `SELECT team_id FROM hack_team_admins`

func Mount(a any, r *core.Router) { r.Handle("teams", "GET /v1/a", nil) }
