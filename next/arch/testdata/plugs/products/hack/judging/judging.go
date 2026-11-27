package judging

import "simplehost/products/hack/core"

// judging filling a fact entries owns
func init() { core.Entries.Provide("entries", nil) }
