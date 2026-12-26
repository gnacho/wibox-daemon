package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// The provider drops our session and answers 100100001 to everything sent
// with it (#31, seen in production). The watchdog must log in again instead of
// sending the dead session for ever.
func TestCheckCloudRenewsASessionTheProviderDropped(t *testing.T) {
	logins := 0
	g := &fakeGateway{session: "SESION"}
	g.resultFor = func(command string) int {
		switch command {
		case "login":
			logins++
		case "get-device-list":
			if logins < 2 {
				return resultInconsistentSession
			}
		}
		return 0
	}
	srv := httptest.NewServer(http.HandlerFunc(g.serveHTTP))
	t.Cleanup(srv.Close)
	d := &daemon{cfg: config{account: "cuenta", password: "clave"}, auth: NewUserAuth(srv.URL, "c")}

	d.checkCloud()

	d.statusMu.Lock()
	ok, cerr := d.cloudOK, d.cloudErr
	d.statusMu.Unlock()
	if !ok || cerr != "" {
		t.Fatalf("cloud ok=%v error=%q, se esperaba ok tras renovar la sesion; comandos %v", ok, cerr, g.commands)
	}
	if logins != 2 {
		t.Fatalf("%d logins, se esperaban 2", logins)
	}
}
