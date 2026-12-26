package main

// The enrolment exchange (enrol_envelope.go, enrol_session.go, enrol_accept.go and
// their tests) was written as a probe in gnacho/wibox-android under bridge/, to
// prove the contract before this daemon depended on it. It lives here now because
// this is the program that needs the credentials. Those files keep their original
// English comments, and so does this one, so the block reads as one piece.

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// The gateway presents a self-signed Qualvision certificate with no common name in
// the subject, so the system roots reject it. The stock app ships this CA and so do
// we: asking a user to find a PEM is how the probe in the other repository stayed
// unusable to anyone who was not already reading the source.
//
//go:embed assets/ca.pem
var gatewayCA []byte

const (
	enrolBaseURL = "https://r1-8.qvcloud.net"
	enrolTimeout = 120 * time.Second
	enrolMemo    = "wibox-daemon"
)

// inviteLink is what an invitation link carries. The stock app prints it as a QR and
// as a share.qvcloud.net URL; only three of its parameters matter here.
type inviteLink struct {
	Code     string
	DeviceID string
	From     string
	OemID    string
	AppID    string
}

// parseInviteLink reads the parameters without url.Parse, on purpose. A real code can
// contain a literal '#' in the middle of the query - InviteCode=v5jnPVh#&OwnerId=... is
// one we measured - and every URL parser treats that as the start of a fragment and
// throws the rest away, including the DeviceId. The code is also persistent per user,
// so there is no regenerating a cleaner one.
//
// A bare query string works too: whoever has only the two values can pass
// "InviteCode=x&DeviceId=y" instead of a whole link.
func parseInviteLink(raw string) (inviteLink, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return inviteLink{}, fmt.Errorf("empty invitation link")
	}
	if i := strings.Index(s, "?"); i >= 0 {
		s = s[i+1:]
	}

	var out inviteLink
	for _, pair := range strings.Split(s, "&") {
		key, value, found := strings.Cut(pair, "=")
		if !found {
			continue
		}
		// Unescaping leaves a literal '#' alone, which is what we want: it is part
		// of the code, not an escape.
		if decoded, err := url.QueryUnescape(value); err == nil {
			value = decoded
		}
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "invitecode":
			out.Code = value
		case "deviceid":
			out.DeviceID = value
		case "from":
			out.From = value
		case "oemid":
			out.OemID = value
		case "appid":
			out.AppID = value
		}
	}

	if out.Code == "" || out.DeviceID == "" {
		return inviteLink{}, fmt.Errorf("the link carries no InviteCode and DeviceId pair")
	}
	if out.From == "" {
		out.From = "QrInvite"
	}
	return out, nil
}

// enrolHTTPClient builds the client the exchange runs on: the embedded CA verifies the
// chain, and the host name is not checked because the certificate has no name to check.
func enrolHTTPClient(timeout time.Duration) (*http.Client, error) {
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(gatewayCA) {
		return nil, fmt.Errorf("the embedded CA is not a PEM certificate")
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{
		MinVersion:         tls.VersionTLS12,
		RootCAs:            pool,
		InsecureSkipVerify: true,
		VerifyPeerCertificate: func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
			if len(rawCerts) == 0 {
				return fmt.Errorf("empty certificate chain")
			}
			cert, err := x509.ParseCertificate(rawCerts[0])
			if err != nil {
				return err
			}
			intermediates := x509.NewCertPool()
			for _, raw := range rawCerts[1:] {
				if parsed, err := x509.ParseCertificate(raw); err == nil {
					intermediates.AddCert(parsed)
				}
			}
			_, err = cert.Verify(x509.VerifyOptions{Roots: pool, Intermediates: intermediates})
			return err
		},
	}
	return &http.Client{Timeout: timeout, Transport: transport}, nil
}

// acceptInvitation runs one enrolment and writes the credentials it obtained. The
// password is not received: it is sent. need-create=1 asks the server to create the
// account protected by the password in the request, so WIBOX_PASSWORD is whatever we
// generate here and WIBOX_ACCOUNT is what comes back.
func acceptInvitation(ctx context.Context, raw string, out, errOut io.Writer) int {
	client, err := enrolHTTPClient(enrolTimeout)
	if err != nil {
		fmt.Fprintln(errOut, "tls:", err)
		return 2
	}
	return acceptInvitationVia(ctx, raw, enrolBaseURL, client, out, errOut)
}

// acceptInvitationVia is the same exchange against a given gateway, so the wiring can
// be tested without the vendor server: whether the password printed is the password
// sent is the one thing a user cannot recover from if we get it wrong.
func acceptInvitationVia(ctx context.Context, raw, baseURL string, client *http.Client, out, errOut io.Writer) int {
	link, err := parseInviteLink(raw)
	if err != nil {
		fmt.Fprintln(errOut, "invitation:", err)
		fmt.Fprintln(errOut, "expected the link the stock app shows under device, settings, users, +, QR")
		return 2
	}
	if link.OemID != "" && link.OemID != "G0021" {
		fmt.Fprintf(errOut, "warning: OemId=%s, measured against G0021 only\n", link.OemID)
	}
	if link.AppID != "" && link.AppID != "2021" {
		fmt.Fprintf(errOut, "warning: AppId=%s, measured against 2021 only\n", link.AppID)
	}

	clientID, err := newEnrolClientID()
	if err != nil {
		fmt.Fprintln(errOut, "client id:", err)
		return 2
	}
	password, err := newEnrolPassword()
	if err != nil {
		fmt.Fprintln(errOut, "password:", err)
		return 2
	}
	fmt.Fprintf(out, "gateway: %s\ndevice: %s\nclient: %s\n", baseURL, link.DeviceID, clientID)

	got, err := enrol(ctx, enrolConfig{
		BaseURL:  baseURL,
		ClientID: clientID,
		Content: acceptContent{
			ShareCode:  link.Code,
			DeviceID:   link.DeviceID,
			Memo:       enrolMemo,
			NeedCreate: true,
			Password:   password,
			WayFrom:    link.From,
		},
		Timeout: enrolTimeout,
		Log:     errOut,
		HTTP:    client,
	})
	if err != nil {
		fmt.Fprintln(errOut, "exchange failed:", err)
		return 2
	}

	fmt.Fprintf(out, "result: %d\n", got.Result)
	if !got.accepted() {
		fmt.Fprintf(errOut, "the server rejected the accept: %s\n", enrolVerdict(got.Result))
		return 1
	}

	fmt.Fprintf(out, "\nWIBOX_ACCOUNT=%s\nWIBOX_PASSWORD=%s\nWIBOX_DEVICE_ID=%s\nWIBOX_CLIENT_ID=%s\n",
		got.Account, password, link.DeviceID, clientID)
	fmt.Fprintf(out, "\nmodel: %s\npowers: %s\npassword-expired: %s\n",
		got.Model, got.Powers, got.PasswordExpire)
	fmt.Fprintln(errOut, "keep the password: it is not stored anywhere and the server never sends it back.")
	if got.PasswordExpire != "" {
		fmt.Fprintf(errOut, "the account password expires on %s, after which this has to be repeated.\n", got.PasswordExpire)
	}
	return 0
}

// enrolVerdict names the codes a normal mistake reaches. Everything else is left as a
// number rather than guessed at: docs/protocol.md has the full list.
func enrolVerdict(code int) string {
	switch code {
	case 100151007:
		return "100151007, the invitation is spent or expired. Opening the link in the stock app consumes it; generate a new one and do not open it."
	case 100004:
		return "100004, the server refused the shape of the request. That is our bug, not yours: please report it."
	case 100009:
		return "100009, protocol version rejected. Ours is out of date against the gateway; please report it."
	case 100100002:
		return "100100002, unknown account."
	case 100100003:
		return "100100003, wrong password."
	default:
		return fmt.Sprintf("%d, see docs/protocol.md", code)
	}
}

func newEnrolClientID() (string, error) {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return "003-2021-" + hex.EncodeToString(buf), nil
}

// newEnrolPassword generates the password the new account is created with. A UUID is
// what the stock app sends, and the server stores it as given.
func newEnrolPassword() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	buf[6] = (buf[6] & 0x0f) | 0x40
	buf[8] = (buf[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", buf[0:4], buf[4:6], buf[6:8], buf[8:10], buf[10:16]), nil
}
