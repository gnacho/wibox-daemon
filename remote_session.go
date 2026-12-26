package main

import (
	"fmt"
	"log"
	"net"
	"strings"
	"sync"
	"time"
)

// El gateway publica en query-hlrv2 un re-maxtime de 240 s: dentro de esa
// ventana los servicios devueltos siguen valiendo, asi que se cachean y se
// ahorra un salto HTTP completo en cada apertura.
const servicesTTL = 240 * time.Second

var (
	servicesMu  sync.Mutex
	servicesVal *ustServices
	servicesAt  time.Time
)

func cachedUstServices(cfg config) (*ustServices, error) {
	servicesMu.Lock()
	defer servicesMu.Unlock()
	if servicesVal != nil && time.Since(servicesAt) < servicesTTL {
		return servicesVal, nil
	}
	var errs []string
	for _, u := range discoveryURLs(cfg) {
		s, err := queryUstServices(u, cfg.clientID, ustOEM, ustApp, 15*time.Second)
		if err != nil {
			log.Printf("discovery en %s: %v", u, err)
			errs = append(errs, err.Error())
			continue
		}
		log.Printf("discovery en %s: ok", u)
		servicesVal, servicesAt = s, time.Now()
		return s, nil
	}
	return nil, fmt.Errorf("%s", strings.Join(errs, "; "))
}

// fallbackDiscoveryURL answers query-hlrv2 while /mst/query on r1-8 and r1-9
// returns 502 (#34, measured 26-Dec-2026).
const fallbackDiscoveryURL = "https://matainde.qvcloud.net"

// discoveryURLs is where query-hlrv2 is tried, in order and without repeats:
// the configured discovery URL, the base URL, then the known fallback.
func discoveryURLs(cfg config) []string {
	var out []string
	seen := map[string]bool{}
	for _, u := range []string{cfg.discoveryURL, cfg.baseURL, fallbackDiscoveryURL} {
		u = strings.TrimSuffix(strings.TrimSpace(u), "/")
		if u == "" || seen[u] {
			continue
		}
		seen[u] = true
		out = append(out, u)
	}
	return out
}

// remoteSession es la cadena remota ya establecida hasta tener un peer UDP
// vivo: discovery, broker UST, p2pconnect, natcheck y sonda de handshake.
type remoteSession struct {
	conn        *net.UDPConn
	mqtt        *ustMqtt
	services    *ustServices
	info        *p2pConnectInfo
	sessionFlag string
	probe       *probeResult
	localPort   int
}

func (s *remoteSession) close() {
	if s.mqtt != nil {
		s.mqtt.close()
	}
	if s.conn != nil {
		s.conn.Close()
	}
}

// establishRemote recorre la cadena remota hasta dejar un peer listo para el
// tunel. El socket UDP es el mismo para natcheck, sonda y tunel: su puerto
// local se anuncia en update-netinfo antes de sondear, y el timbre responde
// ahi.
func establishRemote(cfg config, session string) (*remoteSession, error) {
	if cfg.deviceID == "" {
		return nil, fmt.Errorf("falta WIBOX_DEVICE_ID")
	}

	t0 := time.Now()
	mark := func(etapa string) {
		log.Printf("tiempo: %s %d ms", etapa, time.Since(t0).Milliseconds())
	}

	services, err := cachedUstServices(cfg)
	if err != nil {
		return nil, err
	}
	mark("discovery")
	broker := services.mqttURL()
	log.Printf("broker UST %s", brokerHost(broker))
	if nat := services.testAddress(); nat != "" {
		log.Printf("natcheck %s", nat)
	}

	conn, err := net.ListenUDP("udp4", &net.UDPAddr{})
	if err != nil {
		return nil, fmt.Errorf("socket UDP: %w", err)
	}
	// El tunel mueve video y audio a rafagas y el buffer por defecto se queda
	// corto: se pierden datagramas y el H264 llega con huecos. Se pide un
	// buffer grande (el sistema limita a lo que permita net.core.rmem_max).
	if rerr := conn.SetReadBuffer(8 * 1024 * 1024); rerr != nil && debugOn() {
		log.Printf("socket UDP: buffer de lectura no ampliado: %v", rerr)
	}
	_ = conn.SetWriteBuffer(2 * 1024 * 1024)
	localPort := conn.LocalAddr().(*net.UDPAddr).Port
	localIPs := localIPv4s()
	log.Printf("puerto UDP local %d, ips %v", localPort, localIPs)

	m := newUstMqtt(ustMqttConfig{
		BrokerURL: broker,
		ClientID:  cfg.clientID,
		DeviceID:  cfg.deviceID,
		Session:   session,
		Attempts:  cfg.remoteAttempts,
		AwakePoll: cfg.remotePoll,
		Budget:    cfg.remoteBudget,
		Stop:      cfg.stop,
	})
	info, sessionFlag, err := m.connectAndP2PConnect(localIPs, localPort, "")
	if err != nil {
		m.close()
		conn.Close()
		return nil, err
	}
	mark("mqtt+p2pconnect")

	s := &remoteSession{
		conn:        conn,
		mqtt:        m,
		services:    services,
		info:        info,
		sessionFlag: sessionFlag,
		localPort:   localPort,
	}

	// Nuestro mapping externo, que el timbre necesita para responder.
	if mapped := natcheckPublic(conn, services.testAddress()); mapped != nil {
		log.Printf("natcheck mapped=%s", mapped)
		if err := m.publishNetinfo(localIPs, localPort, mapped.IP.String(), mapped.Port); err != nil {
			log.Printf("update-netinfo tras natcheck: %v", err)
		}
	}

	mark("natcheck")
	probe, err := runProbeWithHandshake(conn, info, sessionFlag, info.ResponseSessionID, localPort, 1500*time.Millisecond, 3)
	if err != nil {
		s.close()
		return nil, err
	}
	s.probe = probe
	mark("sonda")

	// Si el peer no es de red local y no nos ha sondeado el, hay que abrir el
	// agujero del NAT esperando su sondeo y contestandolo.
	if probe.rank < 3 && !probe.acked {
		if peer := runActiveHandshake(conn, sessionFlag, 8*time.Second, probe.peer); peer != nil {
			log.Printf("handshake activo peer=%s", peer)
			probe.peer = peer
		}
	}
	return s, nil
}
