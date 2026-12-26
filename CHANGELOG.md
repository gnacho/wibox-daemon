# Changelog

Every release of this project, newest first. The full notes live in the
release page linked from each entry.

## [v0.10.61](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.61)

v0.10.61: the `-video` producer stops as soon as go2rtc sends SIGINT, also while it waits for a sleeping doorbell. Before, the signal was ignored until go2rtc's SIGKILL 15 s later, and the video lock stayed taken in the meantime (#51).

## [v0.10.60](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.60)

v0.10.60: the daemon can now create the account it requires. `-accept-invite` takes an invitation link and prints the `WIBOX_ACCOUNT` and `WIBOX_PASSWORD` that had no documented source, and the add-on gained an `accept_invite` option so this works from Home Assistant, where the binary was locked inside a container that would not start without those very credentials (#42, #45). A p2pconnect attempt that gets no answer at all now says so in the log instead of passing in silence (#40).

## [v0.10.59](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.59)

v0.10.59: `/open?wait=0` opens through a live video session even when the cloud device list says the doorbell is offline, which it does while the live view runs. Before, it answered 503 asleep (#37).

## [v0.10.58](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.58)

v0.10.58: P2P discovery falls back to another host. `/mst/query` answers 502 on r1-8, which broke the warm-up and the live view; discovery now tries `WIBOX_DISCOVERY_URL`, the base URL and then https://matainde.qvcloud.net (#34).

## [v0.10.57](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.57)

v0.10.57: when the provider drops the cloud session and answers 100100001 (inconsistent session) or 100100000 (not logged in), the daemon logs in again and retries. Before, it kept sending the dead session and the cloud stayed in error until the add-on was restarted (#31).

## [v0.10.56](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.56)

v0.10.56: the cloud login recovers on its own when the gateway forgets the duplex cookie. Before, every relogin reused the dead cookie and timed out until the add-on was restarted (#27).

## [v0.10.55](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.55)

v0.10.55: build the daemon the add-on announces. 0.10.54 shipped the 0.10.53 binary; this one really contains the security changes of 0.10.54.

## [v0.10.54](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.54)

v0.10.54: require a token for the camera and close the API without one. The add-on no longer starts without `api_token`; set `rtsp_password` and add `?token=<api_token>` to the still image URL.

## [v0.10.53](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.53)

v0.10.53: bundle go2rtc 1.10.0

## [v0.10.52](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.52)

v0.10.52: keep the live view warm after the last viewer

## [v0.10.51](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.51)

v0.10.51: keep the live view warm after the last viewer

## [v0.10.50](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.50)

v0.10.50: serve a live frame from the snapshot endpoint

## [v0.10.49](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.49)

v0.10.49: emit the SPS with nal_ref_idc 3

## [v0.10.48](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.48)

v0.10.48: reuse a real keyframe as the filler

## [v0.10.47](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.47)

v0.10.47: restore the filler keyframe

## [v0.10.46](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.46)

v0.10.46: the filler carries only the parameters

## [v0.10.45](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.45)

v0.10.45: drop the filler video frame

## [v0.10.44](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.44)

v0.10.44: our parameters before every frame

## [v0.10.43](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.43)

v0.10.43: log the first keyframes

## [v0.10.42](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.42)

v0.10.42: our SPS and PPS inside the keyframe packet

## [v0.10.41](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.41)

v0.10.41: repeat the SPS and PPS with every keyframe

## [v0.10.40](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.40)

v0.10.40: decrypt only the encrypted media prefix

## [v0.10.39](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.39)

v0.10.39: normalise the timestamps

## [v0.10.38](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.38)

v0.10.38: mux the audio

## [v0.10.37](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.37)

v0.10.37: renew the cloud session

## [v0.10.36](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.36)

v0.10.36: wait for the lock

## [v0.10.35](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.35)

v0.10.35: feed the video track

## [v0.10.34](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.34)

v0.10.34: keep the stream fed

## [v0.10.33](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.33)

v0.10.33: only a successful open keeps the bell busy

## [v0.10.32](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.32)

v0.10.32: let the bell release an open

## [v0.10.31](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.31)

v0.10.31: forward frames before the keyframe

## [v0.10.30](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.30)

v0.10.30: audio frame in the opening header

## [v0.10.29](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.29)

v0.10.29: camera entry without a stream

## [v0.10.28](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.28)

v0.10.28: stream header before dialling

## [v0.10.27](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.27)

v0.10.27: snapshot and immediate stream header

## [v0.10.26](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.26)

v0.10.26: announce the video track early

## [v0.10.25](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.25)

v0.10.25: export the home assistant variables

## [v0.10.24](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.24)

v0.10.24: create the camera entry automatically

## [v0.10.23](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.23)

v0.10.23: name the process holding the video lock

## [v0.10.22](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.22)

v0.10.22: answer /devices from the cached list

## [v0.10.21](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.21)

v0.10.21: http server timeouts and a clean shutdown

## [v0.10.20](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.20)

v0.10.20: let the supervisor watch the add-on

## [v0.10.19](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.19)

v0.10.19: configurable producer start timeout

## [v0.10.18](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.18)

v0.10.18: tune how long the daemon looks for the bell

## [v0.10.17](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.17)

v0.10.17: stop waiting ten minutes for a stream

## [v0.10.16](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.16)

v0.10.16: configurable retry ceiling

## [v0.10.15](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.15)

v0.10.15: the cooldown says how long is left

## [v0.10.14](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.14)

v0.10.14: rotate the log while it grows

## [v0.10.13](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.13)

v0.10.13: report the video lock in /status

## [v0.10.12](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.12)

v0.10.12: configurable video retry delay

## [v0.10.11](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.11)

v0.10.11: opening cooldown in the add-on options

## [v0.10.10](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.10)

v0.10.10: ignore a second press

## [v0.10.9](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.9)

v0.10.9: back off between video reconnects

## [v0.10.8](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.8)

v0.10.8: keep retrying while somebody is watching

## [v0.10.7](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.7)

v0.10.7: fail fast when the doorbell is asleep

## [v0.10.6](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.6)

v0.10.6: report whether the doorbell is awake

## [v0.10.5](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.5)

v0.10.5: one video session per host

## [v0.10.4](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.4)

v0.10.4: timestamps never repeat

## [v0.10.3](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.3)

v0.10.3: room for the media burst

## [v0.10.2](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.2)

v0.10.2: show the frames waiting for a keyframe

## [v0.10.1](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.1)

v0.10.1: rotate the add-on log

## [v0.10.0](https://github.com/gnacho/wibox-daemon/releases/tag/v0.10.0)

v0.10.0: -version and a configurable cloud check

## [v0.9.9](https://github.com/gnacho/wibox-daemon/releases/tag/v0.9.9)

v0.9.9: describe the RTSP port the add-on really uses

## [v0.9.8](https://github.com/gnacho/wibox-daemon/releases/tag/v0.9.8)

v0.9.8: keep the cloud error field stable

## [v0.9.7](https://github.com/gnacho/wibox-daemon/releases/tag/v0.9.7)

v0.9.7: cloud session health in /status

## [v0.9.6](https://github.com/gnacho/wibox-daemon/releases/tag/v0.9.6)

v0.9.6: fall back to a fresh tunnel

## [v0.9.5](https://github.com/gnacho/wibox-daemon/releases/tag/v0.9.5)

v0.9.5: stable frame counters in /status

## [v0.9.4](https://github.com/gnacho/wibox-daemon/releases/tag/v0.9.4)

v0.9.4: probe the candidates in parallel

## [v0.9.3](https://github.com/gnacho/wibox-daemon/releases/tag/v0.9.3)

v0.9.3: report frames and keyframes on /status

## [v0.9.2](https://github.com/gnacho/wibox-daemon/releases/tag/v0.9.2)

v0.9.2: session cap and play resends as add-on options

## [v0.9.1](https://github.com/gnacho/wibox-daemon/releases/tag/v0.9.1)

v0.9.1: log the video child to a file

## [v0.9.0](https://github.com/gnacho/wibox-daemon/releases/tag/v0.9.0)

v0.9.0: talk to the visitor over the LAN

## [v0.8.1](https://github.com/gnacho/wibox-daemon/releases/tag/v0.8.1)

v0.8.1: cap the video session lifetime

## [v0.8.0](https://github.com/gnacho/wibox-daemon/releases/tag/v0.8.0)

v0.8.0: /status, protocol doc and CI

## [v0.7.1](https://github.com/gnacho/wibox-daemon/releases/tag/v0.7.1)

v0.7.1: ask the video session first

## [v0.7.0](https://github.com/gnacho/wibox-daemon/releases/tag/v0.7.0)

v0.7.0: open the door over the live video session

## [v0.6.1](https://github.com/gnacho/wibox-daemon/releases/tag/v0.6.1)

v0.6.1: audio first, video after the keyframe

## [v0.6.0](https://github.com/gnacho/wibox-daemon/releases/tag/v0.6.0)

v0.6.0: video and audio in one MPEG-TS stream

## [v0.5.1](https://github.com/gnacho/wibox-daemon/releases/tag/v0.5.1)

v0.5.1: a real time budget for the doorbell search

## [v0.5.0](https://github.com/gnacho/wibox-daemon/releases/tag/v0.5.0)

v0.5.0: every media frame, the audio, and a wifi doorbell that lies about sleeping

## [v0.4.1](https://github.com/gnacho/wibox-daemon/releases/tag/v0.4.1)

v0.4.1: free ports for the bundled go2rtc

## [v0.4.0](https://github.com/gnacho/wibox-daemon/releases/tag/v0.4.0)

v0.4.0: go2rtc inside the add-on, RTSP on 8554

## [v0.3.0](https://github.com/gnacho/wibox-daemon/releases/tag/v0.3.0)

v0.3.0: media stream reassembly and SPS/PPS injection

## [v0.2.1](https://github.com/gnacho/wibox-daemon/releases/tag/v0.2.1)

v0.2.1: root endpoint with the endpoint list

## [v0.2.0](https://github.com/gnacho/wibox-daemon/releases/tag/v0.2.0)

v0.2.0: remote door opening and video stream in pure Go

## [v0.1.0](https://github.com/gnacho/wibox-daemon/releases/tag/v0.1.0)

v0.1.0 - x86 daemon that opens the doorbell over LAN
