package hack

import (
	"context"
	"os"
	"strconv"
	"strings"

	"simplehost/access/connector"
	"simplehost/access/keys"
	"simplehost/access/signin"
	"simplehost/access/visitors"
	"simplehost/api"
	"simplehost/app"
	"simplehost/data/files"
	"simplehost/data/recipes"
	"simplehost/data/rows"
	datarules "simplehost/data/rules"
	datasql "simplehost/data/sql"
	"simplehost/data/values"
	"simplehost/mcp"
	"simplehost/ops/admin"
	"simplehost/ops/export"
	"simplehost/ops/holds"
	"simplehost/ops/idle"
	"simplehost/ops/notify"
	"simplehost/products/hack/core"
	"simplehost/products/hack/tools"
	"simplehost/sites/locks"
	"simplehost/sites/manage"
	"simplehost/sites/publish"
	"simplehost/sites/serve"
	"simplehost/sites/stats"
	"simplehost/sites/uploads"
	platformweb "simplehost/web"
)

// The Simple Hack program (HK3 SPEC b0): its brand, its configuration and
// its composition, the one list cmd/simple-hack runs and core/hacktest
// starts in tests.

// Brand is Simple Hack on its domain.
func Brand(domain string) app.Brand {
	return app.Brand{Name: "Simple Hack", SupportEmail: "hello@" + domain, Support: "https://" + domain + "/get-started",
		InstallPath: "/get-started", IconPath: "/favicon.svg", TouchIconPath: "/apple-touch-icon.png",
		Mark:          `<span class="sh-mark" style="color:#a33f31"><span style="color:#216c6a">simple</span>·hack</span>`,
		ConsentPowers: "Within your event role, it can read registration answers and emails, decide admissions, manage memberships, email participants, change judging, score entries, publish results and publish, change or delete sites and their saved data.",
		Account:       "Account page", AccountPath: "/account", Home: "/events"}
}

// Domain is Simple Hack's domain unless SH_APP_DOMAIN says otherwise.
const Domain = "simple-hack.app"

// Config is the platform's configuration from the environment, as Simple
// Hack: its brand and domain, no flat address family (sites live at
// <event>.<domain> and <team>--<event>.<domain> only), its sender, its own
// data folder and port.
func Config() app.Config {
	cfg := app.FromEnv()
	if env("SH_APP_DOMAIN") == "" {
		cfg.AppDomain = Domain
	}
	cfg.Brand, cfg.SiteDomain = Brand(cfg.AppDomain), ""
	if env("MAIL_FROM") == "" {
		cfg.MailFrom = "Simple Hack <hello@" + cfg.AppDomain + ">"
	}
	if env("SH_DATA_DIR") == "" {
		cfg.DataDir = "/srv/simple-hack-next"
	}
	if env("SH_ADDR") == "" {
		cfg.Addr = "127.0.0.1:8097"
	}
	return cfg
}

// Settings is Simple Hack's own settings from the environment (core.Config),
// read once; cmd/simple-hack passes them to core.Configure.
func Settings() core.Config {
	c := core.Defaults()
	c.ReplyTo = env("SH_HACK_REPLY_TO")
	as := &c.Assistant
	as.URL, as.Model, as.Effort = env("SH_HACK_ASSISTANT_URL"), env("SH_HACK_ASSISTANT_MODEL"), env("SH_HACK_ASSISTANT_EFFORT")
	as.Key = env("SH_HACK_ASSISTANT_KEY")
	// A value that does not read (or a price of 0, which would leave the
	// budget uncapped) keeps the default.
	money := func(name string, v *float64, zero bool) {
		if n, err := strconv.ParseFloat(env(name), 64); err == nil && (n > 0 || zero && n == 0) {
			*v = n
		}
	}
	money("SH_HACK_ASSISTANT_BUDGET_USD", &as.BudgetUSD, true)
	money("SH_HACK_ASSISTANT_PRICE_IN", &as.PriceIn, false)
	money("SH_HACK_ASSISTANT_PRICE_OUT", &as.PriceOut, false)
	if n, err := strconv.Atoi(env("SH_HACK_ASSISTANT_DAILY_QUESTIONS")); err == nil && n > 0 {
		as.Daily = n
	}
	return c
}

func env(name string) string { return strings.TrimSpace(os.Getenv(name)) }

// Compose mounts the platform surfaces Simple Hack exposes, whole, under its
// brand, then Hack's own packages and its AI connection (SPEC b0).
//
// Not mounted, so not there: Simple Host's own pages, dashboard, marketing
// pages and owner app (web.Mount), its connector identity and plugin
// (they come with web.Mount and mcp.HostTable), its tool table (Hack has its
// own), platform teams (teams.Mount: nobody makes a platform team on Hack),
// own domains and short names, account erase (Hack owns DELETE /v1/me),
// push devices, public owner pages and compat.
func Compose(a *app.App) {
	// accounts
	signin.Mount(a)
	keys.Mount(a)
	connector.Mount(a)
	connector.MountDisconnect(a)
	visitors.Mount(a)
	api.Mount(a)
	export.Mount(a)
	// sites
	locks.Mount(a)
	publish.Mount(a)
	uploads.Mount(a)
	platformweb.MountUploadPage(a)
	manage.Mount(a)
	serve.Mount(a)
	stats.Mount(a)
	// saved data
	rows.Mount(a)
	values.Mount(a)
	files.Mount(a)
	datasql.Mount(a)
	datarules.Mount(a)
	recipes.MountScoped(a)
	// other
	notify.MountStream(a)
	platformweb.MountSiteHelper(a)
	holds.Mount(a)
	admin.Mount(a)
	Mount(a)
	mcp.Mount(a, tools.Table(a.Config.SupportContact()))
}

// Jobs starts the platform's workers Simple Hack uses, then its own.
func Jobs(ctx context.Context, a *app.App) {
	go connector.Work(ctx, a)
	go serve.Work(ctx, a)
	go manage.Work(ctx, a)
	go notify.Work(ctx, a)
	go export.Work(ctx, a)
	go idle.Work(ctx, a)
	go admin.Work(ctx, a)
	Work(ctx, a)
}
