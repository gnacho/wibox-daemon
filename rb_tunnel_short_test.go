package main

import "testing"

// Un datagrama puede llegar cortado en cualquier punto: se descarta y el tunel
// sigue atendiendo.
func TestTunnelIgnoresTruncatedDatagrams(t *testing.T) {
	wrapped := func(innerLen uint32, size int) []byte {
		raw := make([]byte, size)
		putU32(raw, 0x1C, 0xFFFFFFFF)
		if size >= 0x24 {
			putU32(raw, 0x20, innerLen)
		}
		return raw
	}
	shortConnect := make([]byte, 0x1C+0x1C)
	putU32(shortConnect, 0x14, rbWrappedStatus)
	putU32(shortConnect, 0x1C, 0xFFFFFFFF)
	putU32(shortConnect, 0x20, 0x1C)
	putU32(shortConnect, 0x1C+0x14, rbCmdConnect)

	cases := map[string][]byte{
		"solo el marcador":            make([]byte, 4),
		"sin estado completo":         make([]byte, 0x17),
		"envoltorio sin longitud":     make([]byte, 0x20),
		"envoltorio sin cabecera KCP": wrapped(0, 0x24),
		"interior de ocho bytes":      wrapped(8, 0x24),
		"longitud interior enorme":    wrapped(0xFFFFFFF0, 0x40),
		"respuesta de connect corta":  shortConnect,
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			tr, _ := newTestTunnel(t)
			putU32(raw, 0, rbMarker)
			feedDatagram(tr, raw)
			if tr.quiiDestID != 0 {
				t.Fatalf("destino aprendido de un datagrama cortado: 0x%08x", tr.quiiDestID)
			}
		})
	}
}

// Ninguna longitud de una respuesta valida, cortada, debe romper el tunel.
func TestTunnelSurvivesEveryPrefixOfAConnectResponse(t *testing.T) {
	frame := connectFrame(0x0A0B0C0D)
	full := make([]byte, 0x1C+len(frame))
	putU32(full, 0x00, rbMarker)
	copy(full[0x1C:], frame)
	for _, status := range []uint32{0, rbStreamDataStatus, rbWrappedStatus} {
		putU32(full, 0x14, status)
		for n := 0; n < len(full); n++ {
			tr, _ := newTestTunnel(t)
			feedDatagram(tr, append([]byte(nil), full[:n]...))
			// Con la longitud del interior ajustada a lo que llego.
			if n >= 0x24 {
				cut := append([]byte(nil), full[:n]...)
				putU32(cut, 0x20, uint32(n-0x1C))
				feedDatagram(tr, cut)
			}
		}
	}
}
