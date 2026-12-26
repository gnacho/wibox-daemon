#!/bin/sh
# Reads the add-on options and hands them to the daemon as environment. The
# add-on configures the vendor cloud chain only; the daemon itself also speaks
# LAN (see issue #43).
set -e

OPTIONS=/data/options.json

if [ ! -f "$OPTIONS" ]; then
    echo "wibox: falta $OPTIONS" >&2
    exit 1
fi

value() {
    jq -r --arg key "$1" '.[$key] // ""' "$OPTIONS"
}

WIBOX_ACCOUNT="$(value account)"
WIBOX_PASSWORD="$(value password)"
WIBOX_CLIENT_ID="$(value client_id)"
WIBOX_DEVICE_ID="$(value device_id)"
WIBOX_UNLOCK_PASSWORD="$(value unlock_password)"
WIBOX_API_TOKEN="$(value api_token)"
WIBOX_REMOTE_ATTEMPTS="$(value attempts)"
WIBOX_AWAKE_POLL="$(value awake_poll)"
WIBOX_VIDEO_WAIT="$(value video_wait)"
WIBOX_OPEN_COOLDOWN="$(value open_cooldown)"
WIBOX_VIDEO_RETRY="$(value video_retry)"
WIBOX_VIDEO_RETRY_MAX="$(value video_retry_max)"
WIBOX_REMOTE_BUDGET="$(value remote_budget)"
WIBOX_VIDEO_START_TIMEOUT="$(value video_start_timeout)"
WIBOX_HA_URL="$(value ha_url)"
WIBOX_HA_TOKEN="$(value ha_token)"
WIBOX_HA_STREAM="$(value ha_stream)"
WIBOX_CLOUD_CHECK="$(value cloud_check)"
WIBOX_VIDEO_MAX="$(value video_max)"
WIBOX_PLAY_RESENDS="$(value play_resends)"
WIBOX_VIDEO_ALL_FRAMES="$(value video_all_frames)"
WIBOX_OPEN_SETTLE="$(value open_settle)"
WIBOX_TRICKLE_MS="$(value trickle_ms)"
WIBOX_LOCK_WAIT="$(value lock_wait)"
WIBOX_WARM_SECONDS="$(value warm_seconds)"
WIBOX_FILLER_FILE=/data/filler.h264
RTSP_USERNAME="$(value rtsp_username)"
RTSP_PASSWORD="$(value rtsp_password)"

# El modo de alta va ANTES de exigir las credenciales: existe precisamente para
# crearlas, y hasta ahora el add-on se negaba a arrancar sin ellas, asi que el
# binario que las genera quedaba dentro de un contenedor que nunca encendia.
ACCEPT_INVITE="$(value accept_invite)"
if [ -n "$ACCEPT_INVITE" ]; then
    STAMP=/data/accept-invite.used
    OUT=/data/accept-invite.out
    # La invitacion se gasta al usarla. Si el supervisor reinicia el contenedor
    # (watchdog, boot: auto) el enlace NO se vuelve a enviar: se reimprime lo que
    # dio la primera vez. Sin esta marca, un bucle de reinicios se come la
    # invitacion y deja al usuario con 100151007 y sin credenciales.
    LINK_ID="$(printf '%s' "$ACCEPT_INVITE" | sha256sum | cut -d' ' -f1)"
    if [ -f "$STAMP" ] && grep -qx "$LINK_ID" "$STAMP"; then
        echo "wibox: esta invitacion ya se envio una vez; no se repite." >&2
        if [ -f "$OUT" ]; then
            echo "wibox: resultado de aquel intento:" >&2
            cat "$OUT" >&2
        fi
        echo "wibox: copia las lineas WIBOX_* a las opciones y vacia accept_invite." >&2
        exit 0
    fi

    RC=0
    wibox-daemon -accept-invite "$ACCEPT_INVITE" > "$OUT" 2>&1 || RC=$?
    chmod 600 "$OUT" 2>/dev/null || true
    # Solo se marca como gastada cuando el intercambio LLEGO al servidor (0 = alta
    # hecha, 1 = veredicto del servidor). Un 2 es un enlace mal formado o un fallo
    # de red: la invitacion sigue intacta y reintentar es legitimo.
    if [ "$RC" -le 1 ]; then
        printf '%s\n' "$LINK_ID" >> "$STAMP"
    fi
    cat "$OUT" >&2
    if [ "$RC" -eq 0 ]; then
        echo "wibox: copia las cuatro lineas WIBOX_* a las opciones del add-on y vacia accept_invite." >&2
        echo "wibox: la contrasena no se vuelve a emitir; queda tambien en $OUT." >&2
    else
        echo "wibox: la aceptacion no prospero (codigo $RC); arriba esta el motivo." >&2
    fi
    exit 0
fi

for required in WIBOX_ACCOUNT WIBOX_PASSWORD WIBOX_DEVICE_ID WIBOX_UNLOCK_PASSWORD WIBOX_API_TOKEN; do
    eval "current=\$$required"
    if [ -z "$current" ]; then
        echo "wibox: falta la opcion ${required}" >&2
        exit 1
    fi
done

WIBOX_REMOTE=1
WIBOX_REMOTE_ONLY=1
WIBOX_API_PORT=8087
# Un solo pipe para go2rtc: video y audio G711A en el mismo MPEG-TS.
WIBOX_MPEGTS=1

export WIBOX_ACCOUNT WIBOX_PASSWORD WIBOX_CLIENT_ID WIBOX_DEVICE_ID
export WIBOX_UNLOCK_PASSWORD WIBOX_API_TOKEN WIBOX_REMOTE WIBOX_REMOTE_ONLY
export WIBOX_API_PORT WIBOX_REMOTE_ATTEMPTS WIBOX_AWAKE_POLL WIBOX_VIDEO_WAIT
export WIBOX_VIDEO_MAX WIBOX_PLAY_RESENDS WIBOX_VIDEO_ALL_FRAMES WIBOX_OPEN_SETTLE
export WIBOX_TRICKLE_MS WIBOX_LOCK_WAIT WIBOX_FILLER_FILE
# Ventana caliente del directo: el daemon mantiene un consumo del RTSP para que
# go2rtc no pare el productor (y con el el tunel) nada mas irse el espectador.
export WIBOX_WARM_SECONDS
export WIBOX_HA_URL WIBOX_HA_TOKEN WIBOX_HA_STREAM
export WIBOX_MPEGTS

# go2rtc no reenvia el stderr de sus hijos, asi que el log del proceso de video
# solo se puede ver si el daemon escribe a un fichero propio.
WIBOX_LOG_FILE=/data/video.log
# El add-on puede estar semanas en marcha: si el log pasa de 2 MB se guarda
# una copia y se empieza de cero para no llenar /data.
if [ -f "$WIBOX_LOG_FILE" ] && [ "$(wc -c < "$WIBOX_LOG_FILE" 2>/dev/null || echo 0)" -gt 2097152 ]; then
  mv -f "$WIBOX_LOG_FILE" "${WIBOX_LOG_FILE}.1" 2>/dev/null || true
fi
if ! touch "$WIBOX_LOG_FILE" 2>/dev/null; then
  WIBOX_LOG_FILE=/tmp/video.log
  echo "wibox: /data no es escribible, log de video en ${WIBOX_LOG_FILE}"
fi
export WIBOX_LOG_FILE

echo "wibox: cuenta ${WIBOX_ACCOUNT}, dispositivo ${WIBOX_DEVICE_ID}, API en el puerto ${WIBOX_API_PORT}"

# go2rtc arranca el daemon bajo demanda cuando un cliente pide el stream, asi
# que el video solo se pide al timbre cuando alguien mira. starttimeout es largo
# a proposito: el timbre duerme y puede tardar minutos en despertar.
# /data es escribible en el add-on; si el supervisor lo monta de solo lectura
# se usa /tmp para no morir en el arranque.
G2R_CONFIG=/data/go2rtc.yaml
if ! touch "$G2R_CONFIG" 2>/dev/null; then
  G2R_CONFIG=/tmp/go2rtc.yaml
  echo "wibox: /data no es escribible, configuracion de go2rtc en ${G2R_CONFIG}"
fi

cat > "$G2R_CONFIG" <<'YAML'
streams:
  wibox: exec:/usr/bin/wibox-daemon -video -video-audio#killsignal=2#killtimeout=15#starttimeout=300
api:
  listen: "127.0.0.1:1985"
rtsp:
  listen: "0.0.0.0:8556"
YAML
# go2rtc no pide la clave a las conexiones locales, asi que la ventana caliente
# del daemon sigue entrando por 127.0.0.1. jq deja los valores entrecomillados.
if [ -n "$RTSP_PASSWORD" ]; then
    {
        printf '  username: %s\n' "$(jq -n --arg v "${RTSP_USERNAME:-wibox}" '$v')"
        printf '  password: %s\n' "$(jq -n --arg v "$RTSP_PASSWORD" '$v')"
    } >> "$G2R_CONFIG"
    chmod 600 "$G2R_CONFIG"
else
    echo "wibox: AVISO: rtsp_password vacio, cualquiera en la red puede ver la camara en el puerto 8556" >&2
fi

# La API HTTP (apertura y estado) va en segundo plano; el proceso principal es
# go2rtc.
/usr/bin/wibox-daemon &
sed -i "s/#starttimeout=[0-9]*/#starttimeout=${WIBOX_VIDEO_START_TIMEOUT:-300}/" "$G2R_CONFIG"
exec /usr/bin/go2rtc -config "$G2R_CONFIG"
