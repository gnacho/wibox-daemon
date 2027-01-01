package main

import (
	"net/http/httptest"
	"testing"
	"time"
)

func askOpen(d *daemon, url string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", "Bearer secreto")
	rec := httptest.NewRecorder()
	d.routes().ServeHTTP(rec, req)
	return rec
}

// La espera entre aperturas cuenta tambien mientras la primera sigue en curso.
func TestOpenAnswers429WhileAnotherOpenIsRunning(t *testing.T) {
	started, finish := make(chan struct{}, 2), make(chan struct{})
	d := newTestDaemon(func(string) (int, string, error) {
		started <- struct{}{}
		<-finish
		return 0, "", nil
	})
	d.cfg.openCooldown = 5 * time.Second

	first := make(chan int, 1)
	go func() { first <- askOpen(d, "/open").Code }()
	<-started

	second := make(chan int, 1)
	go func() { second <- askOpen(d, "/open").Code }()
	select {
	case code := <-second:
		if code != 429 {
			t.Errorf("segunda peticion: codigo %d, se esperaba 429", code)
		}
	case <-started:
		t.Error("la segunda peticion tambien mando una orden")
	}
	close(finish)
	if code := <-first; code != 200 {
		t.Errorf("primera peticion: codigo %d, se esperaba 200", code)
	}

	// Terminada la primera (sin registrar exito en este test), se puede abrir.
	if code := askOpen(d, "/open").Code; code != 200 {
		t.Errorf("tras terminar: codigo %d, se esperaba 200", code)
	}
}

// La sesion de video es del timbre configurado: no sirve para abrir otro.
func TestOpenOfAnotherDeviceDoesNotUseTheVideoSession(t *testing.T) {
	unlocks := 0
	sock := testSockPath(t)
	srv, err := newControlServer(sock, func() (int, error) { unlocks++; return 0, nil }, nil)
	if err != nil {
		t.Fatalf("servidor de control: %v", err)
	}
	defer srv.close()
	d := newTestDaemon(nil)
	d.auth = &UserAuth{}
	d.cfg.controlSock, d.cfg.pin = sock, "1379"

	// Sin cuenta configurada, el camino propio de ese timbre falla sin red.
	if code := askOpen(d, "/open?device=otro").Code; code != 502 || unlocks != 0 {
		t.Fatalf("otro timbre: codigo=%d ordenes=%d, se esperaban 502 y 0", code, unlocks)
	}
	if code := askOpen(d, "/open?device=dev-por-defecto").Code; code != 200 || unlocks != 1 {
		t.Fatalf("el configurado: codigo=%d ordenes=%d, se esperaban 200 y 1", code, unlocks)
	}
}

func TestRemoteOpenLooksForTheRequestedDevice(t *testing.T) {
	d := newTestDaemon(nil)
	if got := d.configFor("otro").deviceID; got != "otro" {
		t.Fatalf("la cadena remota buscaria %q", got)
	}
	if d.cfg.deviceID != "dev-por-defecto" {
		t.Fatalf("la configuracion del daemon cambio a %q", d.cfg.deviceID)
	}
}
