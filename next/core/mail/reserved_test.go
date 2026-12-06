package mail

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// The mail service refuses example and test addresses (422). That does not
// fail what asked for the mail; a refusal of any other address still does.
func TestReservedAddressesRefusedByTheMailService(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(422) }))
	defer srv.Close()
	m := Mail{Key: "k", URL: srv.URL, From: "a@b.c", Client: srv.Client()}
	for _, to := range []string{"sam@example.com", "a@mail.example.org", "r@example.test", "x@thing.example", "Sam@EXAMPLE.net"} {
		if err := m.Send(context.Background(), to, "s", "t"); err != nil {
			t.Errorf("%s: %v", to, err)
		}
	}
	for _, to := range []string{"sam@examples.com", "a@simple-host.app", "b@test.com", "c@notexample.com"} {
		if err := m.Send(context.Background(), to, "s", "t"); err == nil {
			t.Errorf("%s: a refusal should be an error", to)
		}
	}
}
