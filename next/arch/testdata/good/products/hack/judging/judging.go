package judging

import "simplehost/products/hack/core"

func init() { core.Judging.Provide("judging", nil) }

var _ = core.TeamAdmins

func Work() {
	go func() {}()
}
