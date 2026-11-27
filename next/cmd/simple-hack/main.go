// Command simple-hack is Simple Hack: the platform's packages plus the Hack
// product (products/hack), on its own domain (simple-hack.app unless
// SH_APP_DOMAIN says otherwise), its own database and accounts. The platform
// is its engine and never shows as Simple Host. What it exposes is
// hack.Compose (products/hack/program.go), the list the tests start too.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"simplehost/app"
	"simplehost/ops/admin"
	"simplehost/products/hack"
	"simplehost/products/hack/core"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	cfg := hack.Config()
	core.Configure(hack.Settings())
	a, err := app.New(ctx, cfg, hack.Schema...)
	if err != nil {
		log.Fatal(err)
	}
	defer a.Close()
	hack.Compose(a)
	hack.Jobs(ctx, a)
	srv := &http.Server{Addr: cfg.Addr, Handler: admin.Counted(a), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()
	log.Printf("simple-hack listening on %s as %s", cfg.Addr, cfg.AppDomain)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
