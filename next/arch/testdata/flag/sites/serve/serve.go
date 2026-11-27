package serve

import "os"

var Verbose bool

var fromEnv = os.Getenv("SH_SERVE_FROM")

var limit = 10
