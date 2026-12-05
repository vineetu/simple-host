// Command hack-review-fixtures prepares or checks Simple Hack's review cases.
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"simplehost/app"
	"simplehost/products/hack"
	"simplehost/products/hack/core"
	"simplehost/products/hack/reviewfixtures"
)

func main() {
	// The mounted routes may log underlying errors, including private values.
	// Only the fixture diagnostics below go to the terminal.
	log.SetOutput(io.Discard)
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 1 || (args[0] != "reset" && args[0] != "check") {
		return fmt.Errorf("usage: hack-review-fixtures reset|check")
	}
	cfg := hack.Config()
	if strings.TrimSpace(cfg.ReviewEmail) == "" {
		return fmt.Errorf("set SH_REVIEW_EMAIL")
	}
	ctx := context.Background()
	core.Configure(hack.Settings())
	a, err := app.New(ctx, cfg, hack.Schema...)
	if err != nil {
		return fmt.Errorf("could not open the Simple Hack database or data directory")
	}
	defer a.Close()
	hack.Compose(a)
	if args[0] == "reset" {
		return reviewfixtures.Reset(ctx, a, os.Stdout)
	}
	return reviewfixtures.Check(ctx, a, os.Stdout)
}
