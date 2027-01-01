package main

import (
	"bytes"
	"io"
	"net"
	"path/filepath"
	"testing"
	"time"
)

// answerAsBell hace de timbre hasta que la sesion QUII queda abierta: SYN_ACK,
// respuesta de connect y setup. Despues se calla.
func answerAsBell(bell *net.UDPConn) {
	buf := make([]byte, 4096)
	_, addr, err := bell.ReadFromUDP(buf)
	if err != nil {
		return
	}
	bell.WriteToUDP(buildRbControl(0, 0, 0, 77, ctrlSynAck), addr)

	setup := make([]byte, 32)
	setup[0] = 0xA9
	frames := append(connectFrame(0x0A0B0C0D), buildRbData(setup, 1, rbSrcIDBase, 0)...)
	raw := make([]byte, 0x1C+len(frames))
	putU32(raw, 0x00, rbMarker)
	putU32(raw, 0x0C, 100)
	putU32(raw, 0x14, rbWrappedStatus)
	copy(raw[0x1C:], frames)
	bell.WriteToUDP(raw, addr)
}

func TestVideoSessionEndsAtItsCap(t *testing.T) {
	t.Setenv("WIBOX_VIDEO_MAX", "1")
	t.Setenv("WIBOX_VIDEO_WAIT", "4")
	t.Setenv("WIBOX_MPEGTS", "0")
	lo := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)}
	bell, err := net.ListenUDP("udp4", lo)
	if err != nil {
		t.Fatalf("timbre falso: %v", err)
	}
	defer bell.Close()
	go answerAsBell(bell)

	old := openRemoteSession
	defer func() { openRemoteSession = old }()
	openRemoteSession = func(config, string) (*remoteSession, error) {
		conn, err := net.ListenUDP("udp4", lo)
		if err != nil {
			return nil, err
		}
		return &remoteSession{conn: conn, sessionFlag: "sesion", probe: &probeResult{peer: bell.LocalAddr().(*net.UDPAddr)}}, nil
	}

	start := time.Now()
	cfg := config{videoLock: filepath.Join(t.TempDir(), "video.lock"), channel: 1, stream: 2}
	err = runVideo(cfg, "s", bytes.Repeat([]byte{7}, 32), "clave", io.Discard, nil)
	if err != nil {
		t.Fatalf("la sesion no termino por su tope: %v", err)
	}
	if took := time.Since(start); took > 3*time.Second {
		t.Fatalf("la sesion duro %s con un tope de 1 s", took)
	}
}

// El PTS de MPEG-TS tiene 33 bits, unas 26 horas: una sesion larga no puede
// volver atras.
func TestTSMuxerPTSGrowsPastNinetyNineMinutes(t *testing.T) {
	m := newTSMuxer(io.Discard)
	const epoch = int64(1793924378123)
	m.ptsFor(tsPIDVideo, epoch)
	for _, minutes := range []int64{99, 100, 800, 1500} {
		want := minutes * 60 * 1000 * 90
		if got := int64(m.ptsFor(tsPIDVideo, epoch+minutes*60*1000)); got != want {
			t.Errorf("minuto %d: pts %d, se esperaba %d", minutes, got, want)
		}
	}
}
