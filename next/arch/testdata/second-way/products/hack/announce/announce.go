package announce

import (
	"database/sql"
	"net/http"
	"net/smtp"
	"os"
	"time"
)

const provider = "https://api.resend.com/emails"

func send() {
	smtp.SendMail("", nil, "", nil, nil)
	t := time.NewTicker(time.Minute)
	go func() { <-t.C }()
	_ = os.Getenv("SH_HACK_THING")
	os.WriteFile("/tmp/x", nil, 0o600)
	sql.Open("postgres", "")
	http.Get("https://example.com")
}

// Work is where jobs start: no findings in here.
func Work() {
	t := time.NewTicker(time.Minute)
	go func() { <-t.C }()
}
