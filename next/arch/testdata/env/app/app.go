package app

import "os"

func FromEnv() string { return os.Getenv("SH_APP_DOMAIN") }
