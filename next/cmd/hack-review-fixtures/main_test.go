package main

import (
	"flag"
	"os/exec"
	"path/filepath"
	"testing"

	"simplehost/products/hack/core/hacktest"
)

var fixtureBinary = flag.String("fixture-binary", "", "test this fixture executable against the current service schema")

func TestResetAndCheckOnServiceSchema(t *testing.T) {
	k := hacktest.Start(t)
	cfg := k.App.Config
	t.Setenv("DATABASE_URL", cfg.DatabaseURL)
	t.Setenv("SH_DATA_DIR", cfg.DataDir)
	t.Setenv("PASSCODE_ENC_KEY", cfg.PasscodeKey)
	t.Setenv("SH_REVIEW_EMAIL", "reviewer@example.test")

	bin := *fixtureBinary
	if bin == "" {
		bin = filepath.Join(t.TempDir(), "hack-review-fixtures")
		if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
			t.Fatalf("build: %v\n%s", err, out)
		}
	}
	for _, action := range []string{"reset", "check"} {
		if out, err := exec.Command(bin, action).CombinedOutput(); err != nil {
			t.Fatalf("%s on current service schema: %v\n%s", action, err, out)
		}
	}
}
