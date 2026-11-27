package hack

import (
	"simplehost/products/hack/judging"
	"simplehost/products/hack/teams"
)

func Mount(a any) { teams.Mount(a, nil) }

func Jobs() { go judging.Work() }
