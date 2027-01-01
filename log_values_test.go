package main

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// El registro se pega en las incidencias: no lleva la cookie del gateway.
func TestDebugLogLeavesTheCookieOut(t *testing.T) {
	t.Setenv("WIBOX_DEBUG", "1")
	g := &fakeGateway{session: "SESION"}
	srv := httptest.NewServer(http.HandlerFunc(g.serveHTTP))
	defer srv.Close()
	var out bytes.Buffer
	log.SetOutput(&out)
	defer log.SetOutput(os.Stderr)

	if _, err := NewUserAuth(srv.URL, "003-2021-87dad215f30f1f7e").Login("cuenta", "clave"); err != nil {
		t.Fatalf("login: %v", err)
	}
	if !strings.Contains(out.String(), "down(cookie)") {
		t.Fatalf("sin traza de la cookie: %q", out.String())
	}
	if strings.Contains(out.String(), "abc123") {
		t.Fatal("la cookie sale en el registro")
	}
}
