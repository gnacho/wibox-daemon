package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// forgetfulGateway wraps fakeGateway and forgets cookies on demand, the way the
// real one does after a while: an up POST with a forgotten cookie gets 404 and
// an empty body, and its down channel stays empty for ever.
type forgetfulGateway struct {
	fakeGateway
	cmu       sync.Mutex
	issued    int
	forgotten map[string]bool
	ups404    int
}

func (g *forgetfulGateway) serve(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie("jsessionid")
	if strings.Contains(r.URL.Path, "jus_duplex=down") && err != nil {
		g.cmu.Lock()
		g.issued++
		v := fmt.Sprintf("cookie%d", g.issued)
		g.cmu.Unlock()
		http.SetCookie(w, &http.Cookie{Name: "jsessionid", Value: v})
		return
	}
	g.cmu.Lock()
	dead := err == nil && g.forgotten[c.Value]
	if dead && !strings.Contains(r.URL.Path, "jus_duplex=down") {
		g.ups404++
	}
	g.cmu.Unlock()
	if dead {
		if !strings.Contains(r.URL.Path, "jus_duplex=down") {
			w.WriteHeader(http.StatusNotFound)
		}
		return
	}
	g.serveHTTP(w, r)
}

func (g *forgetfulGateway) forget(v string) {
	g.cmu.Lock()
	g.forgotten[v] = true
	g.cmu.Unlock()
}

func newForgetful(t *testing.T) (*forgetfulGateway, *UserAuth) {
	t.Helper()
	g := &forgetfulGateway{fakeGateway: fakeGateway{session: "SESION"}, forgotten: map[string]bool{}}
	srv := httptest.NewServer(http.HandlerFunc(g.serve))
	t.Cleanup(srv.Close)
	return g, NewUserAuth(srv.URL, "c")
}

func TestUserAuthRenewsAForgottenCookie(t *testing.T) {
	g, u := newForgetful(t)
	if _, err := u.Login("cuenta", "clave"); err != nil {
		t.Fatalf("login: %v", err)
	}
	g.forget("cookie1")

	start := time.Now()
	if _, err := u.Login("cuenta", "clave"); err != nil {
		t.Fatalf("login con la cookie olvidada: %v", err)
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Fatalf("tardo %v: espero el plazo en vez de renovar", took)
	}
	if u.jsession != "cookie2" {
		t.Fatalf("jsession=%q, se esperaba cookie2", u.jsession)
	}
	if g.ups404 != 1 {
		t.Fatalf("subidas rechazadas=%d, se esperaba 1 (un solo reintento)", g.ups404)
	}
}

func TestUserAuthGivesUpAfterOneFreshCookie(t *testing.T) {
	g, u := newForgetful(t)
	// Every cookie is forgotten as soon as it is issued.
	for i := 1; i <= 5; i++ {
		g.forget(fmt.Sprintf("cookie%d", i))
	}
	start := time.Now()
	_, err := u.Login("cuenta", "clave")
	if err == nil {
		t.Fatal("se esperaba error con todas las cookies olvidadas")
	}
	if !strings.Contains(err.Error(), "caducada") {
		t.Fatalf("error=%v", err)
	}
	if time.Since(start) > 5*time.Second {
		t.Fatal("debe fallar rapido, sin esperar el plazo")
	}
	if g.ups404 != 2 {
		t.Fatalf("subidas rechazadas=%d, se esperaban 2", g.ups404)
	}
}

func TestDropCookieForcesANewOne(t *testing.T) {
	_, u := newForgetful(t)
	if _, err := u.Login("cuenta", "clave"); err != nil {
		t.Fatalf("login: %v", err)
	}
	u.DropCookie()
	if _, err := u.Login("cuenta", "clave"); err != nil {
		t.Fatalf("login: %v", err)
	}
	if u.jsession != "cookie2" {
		t.Fatalf("jsession=%q, se esperaba cookie2", u.jsession)
	}
}
