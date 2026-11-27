package app

import "os"

var HostBrand = "Simple Host"

func FromEnv() string { return os.Getenv("SH_APP_DOMAIN") }
