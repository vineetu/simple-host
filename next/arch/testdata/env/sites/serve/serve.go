package serve

import "os"

func on() bool { return os.Getenv("SH_SERVE_FAST") == "1" }
