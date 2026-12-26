package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const discoveryOK = `<?xml version="1.0" encoding="UTF-8"?><envelope><header><flag>tdkcloud</flag>` +
	`<command>query-hlrv2</command><seq>0</seq><result>0</result></header><content>` +
	`<server><server-type>p2papp</server-type><query-result>1</query-result><regionid>1</regionid>` +
	`<url>mqtts://broker.example:1884</url><uri>/app/ust/json</uri><param>username=u</param></server>` +
	`<server><server-type>natcheck</server-type><query-result>1</query-result><regionid>1</regionid>` +
	`<url>udp://192.0.2.1:8300</url></server></content></envelope>`

func TestDiscoveryURLsOrderWithoutRepeats(t *testing.T) {
	got := discoveryURLs(config{discoveryURL: "https://d.example/", baseURL: "https://d.example"})
	want := []string{"https://d.example", fallbackDiscoveryURL}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got %v, want %v", got, want)
	}
	got = discoveryURLs(config{baseURL: "https://r1-8.qvcloud.net"})
	if len(got) != 2 || got[0] != "https://r1-8.qvcloud.net" || got[1] != fallbackDiscoveryURL {
		t.Fatalf("got %v", got)
	}
}

// r1-8 answers 502 to /mst/query (#34): discovery must move on to the next
// host instead of failing the live view.
func TestDiscoverySkipsAHostThatAnswers502(t *testing.T) {
	broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "502 Bad Gateway", http.StatusBadGateway)
	}))
	t.Cleanup(broken.Close)
	working := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/mst/query" {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(discoveryOK))
	}))
	t.Cleanup(working.Close)

	servicesMu.Lock()
	servicesVal, servicesAt = nil, time.Time{}
	servicesMu.Unlock()
	t.Cleanup(func() {
		servicesMu.Lock()
		servicesVal, servicesAt = nil, time.Time{}
		servicesMu.Unlock()
	})

	s, err := cachedUstServices(config{discoveryURL: broken.URL, baseURL: working.URL, clientID: "c"})
	if err != nil {
		t.Fatalf("discovery: %v", err)
	}
	if s.P2PApp == nil || s.P2PApp.URL != "mqtts://broker.example:1884" {
		t.Fatalf("p2papp=%+v", s.P2PApp)
	}
}
