package core

import "time"

// Config is Simple Hack's own settings (not the platform's, which are
// app.Config). program.go reads them from the environment once
// (hack.Settings), and cmd/simple-hack passes them to Configure before
// composing; no Hack package reads the environment. Tests run with the
// defaults, or Configure their own.
type Config struct {
	// ReplyTo is the reply-to of Hack's own emails (SH_HACK_REPLY_TO; "" for none).
	ReplyTo string
	// Assistant is the organisers' Ask helper (decision 4).
	Assistant Assistant
	// CompanyLabel names the company sign-in on its button (OIDC_LABEL),
	// shown when the platform's company sign-in is configured.
	CompanyLabel string
	// Now is the clock jobs and rules read (tests set it; nil is time.Now).
	Now func() time.Time
}

// Assistant is the Ask helper's settings (SH_HACK_ASSISTANT_*). It is on when
// URL and Model are both set; URL is a fixed endpoint from the
// configuration, the only address a.Streaming may be pointed at.
type Assistant struct {
	URL, Model, Key, Effort string  // _URL (an OpenAI-compatible API root), _MODEL, _KEY, _EFFORT
	BudgetUSD               float64 // _BUDGET_USD (5): every event's spend in a calendar month (UTC)
	Daily                   int     // _DAILY_QUESTIONS (30): one organiser's questions per UTC day
	PriceIn, PriceOut       float64 // _PRICE_IN, _PRICE_OUT (0.5, 2): US dollars per million tokens
}

// Defaults is the settings with nothing set.
func Defaults() Config {
	return Config{Assistant: Assistant{BudgetUSD: 5, Daily: 30, PriceIn: 0.5, PriceOut: 2}, CompanyLabel: "your company account"}
}

var conf = Defaults()

// Configure sets the settings (cmd/simple-hack and the test starter, once,
// before Compose).
func Configure(c Config) { conf = c }

// Conf is the settings.
func Conf() Config { return conf }

// Now is the time by the configured clock.
func Now() time.Time {
	if conf.Now != nil {
		return conf.Now()
	}
	return time.Now()
}
