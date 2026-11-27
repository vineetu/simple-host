package hack

import "os"

func env(n string) string { return os.Getenv(n) }
