package main

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestParseInviteLinkKeepsAHashInsideTheCode(t *testing.T) {
	// The reason this parser exists. A real code came back as "v5jnPVh#", with the
	// hash in the middle of the query, and it is persistent per user: there is no
	// asking the app for a cleaner one. url.Parse would call everything from the
	// hash onwards a fragment and lose DeviceId with it.
	raw := "https://share.qvcloud.net/webs/invite_nologin/page_G0021/index.jsp?InviteCode=v5jnPVh#&OwnerId=2041769&OemId=G0021&DeviceId=23123csfewyk&From=QrInvite&AppId=2021"

	got, err := parseInviteLink(raw)
	if err != nil {
		t.Fatalf("parseInviteLink: %v", err)
	}
	if got.Code != "v5jnPVh#" {
		t.Errorf("code = %q, want %q", got.Code, "v5jnPVh#")
	}
	if got.DeviceID != "23123csfewyk" {
		t.Errorf("device = %q, want %q", got.DeviceID, "23123csfewyk")
	}
	if got.From != "QrInvite" {
		t.Errorf("from = %q, want QrInvite", got.From)
	}
	if got.OemID != "G0021" || got.AppID != "2021" {
		t.Errorf("oem/app = %q/%q, want G0021/2021", got.OemID, got.AppID)
	}
}

func TestParseInviteLinkTakesABareQueryString(t *testing.T) {
	// Whoever has the two values and not the link should not have to invent a URL
	// around them.
	got, err := parseInviteLink("InviteCode=zBKXLhpV&DeviceId=23123csfewyk")
	if err != nil {
		t.Fatalf("parseInviteLink: %v", err)
	}
	if got.Code != "zBKXLhpV" || got.DeviceID != "23123csfewyk" {
		t.Fatalf("got %+v", got)
	}
	if got.From != "QrInvite" {
		t.Errorf("from = %q, want the QrInvite default", got.From)
	}
}

func TestParseInviteLinkRejectsALinkWithoutThePair(t *testing.T) {
	for _, raw := range []string{
		"",
		"   ",
		"https://share.qvcloud.net/webs/invite_nologin/page_G0021/index.jsp?OwnerId=2041769",
		"InviteCode=zBKXLhpV",
		"DeviceId=23123csfewyk",
	} {
		if _, err := parseInviteLink(raw); err == nil {
			t.Errorf("parseInviteLink(%q) = nil error, want one", raw)
		}
	}
}

func TestParseInviteLinkUnescapesTheValues(t *testing.T) {
	got, err := parseInviteLink("?InviteCode=a%2Bb&DeviceId=dev%2D1&From=QrInvite")
	if err != nil {
		t.Fatalf("parseInviteLink: %v", err)
	}
	if got.Code != "a+b" {
		t.Errorf("code = %q, want %q", got.Code, "a+b")
	}
	if got.DeviceID != "dev-1" {
		t.Errorf("device = %q, want %q", got.DeviceID, "dev-1")
	}
}

func TestEmbeddedGatewayCAIsUsable(t *testing.T) {
	// A broken embed would only surface on a live run, against the one server that
	// cannot be reached from a test.
	client, err := enrolHTTPClient(enrolTimeout)
	if err != nil {
		t.Fatalf("enrolHTTPClient: %v", err)
	}
	if client.Transport == nil {
		t.Fatal("the client carries no transport, so the CA is not in use")
	}
	if !strings.Contains(string(gatewayCA), "BEGIN CERTIFICATE") {
		t.Error("the embedded CA does not look like a PEM certificate")
	}
}

func TestEnrolVerdictNamesTheReachableMistakes(t *testing.T) {
	// A spent invitation is the error a first-time user hits, so it has to say what
	// to do rather than print a number.
	spent := enrolVerdict(100151007)
	if !strings.Contains(spent, "spent") || !strings.Contains(spent, "new one") {
		t.Errorf("100151007 = %q, want it to explain the invitation is used up", spent)
	}
	if !strings.Contains(enrolVerdict(100100003), "wrong password") {
		t.Errorf("100100003 = %q", enrolVerdict(100100003))
	}
	// Ours to fix, and it should say so instead of blaming the user.
	if !strings.Contains(enrolVerdict(100004), "report it") {
		t.Errorf("100004 = %q, want it to ask for a report", enrolVerdict(100004))
	}
	if got := enrolVerdict(999); !strings.Contains(got, "999") || !strings.Contains(got, "protocol.md") {
		t.Errorf("unknown code = %q, want the number and where to look", got)
	}
}

func TestEnrolCredentialShapes(t *testing.T) {
	id, err := newEnrolClientID()
	if err != nil {
		t.Fatalf("newEnrolClientID: %v", err)
	}
	if !strings.HasPrefix(id, "003-2021-") || len(id) != len("003-2021-")+16 {
		t.Errorf("client id = %q, want 003-2021- and 16 hex digits", id)
	}
	password, err := newEnrolPassword()
	if err != nil {
		t.Fatalf("newEnrolPassword: %v", err)
	}
	if len(password) != 36 || strings.Count(password, "-") != 4 {
		t.Errorf("password = %q, want a 36 character UUID", password)
	}
	if password[14] != '4' {
		t.Errorf("password = %q, want version 4 in the third group", password)
	}
}

// sentPassword digs the password out of the envelope the gateway received, which is
// the only authority on what was actually sent.
func sentPassword(t *testing.T, gateway *fakeEnrolGateway) string {
	t.Helper()
	gateway.mu.Lock()
	defer gateway.mu.Unlock()
	_, inner, found := strings.Cut(gateway.upBody, "<password>")
	if !found {
		t.Fatalf("the request carried no password element: %s", gateway.upBody)
	}
	value, _, found := strings.Cut(inner, "</password>")
	if !found {
		t.Fatalf("unterminated password element: %s", gateway.upBody)
	}
	return value
}

func TestAcceptInvitationPrintsThePasswordItSent(t *testing.T) {
	// The invariant a user cannot recover from. The server never sends the password
	// back - it is created from the one in the request - so if the line we print is
	// not the line we sent, the account is lost and there is no second chance with
	// that invitation.
	gateway := &fakeEnrolGateway{answer: enrolSuccessAnswer}
	server := startEnrolGateway(t, gateway)

	var out, errOut strings.Builder
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	code := acceptInvitationVia(ctx, "InviteCode=zBKXLhpV&DeviceId=testdevice01", server.URL,
		&http.Client{Timeout: 5 * time.Second}, &out, &errOut)
	if code != 0 {
		t.Fatalf("exit = %d, want 0\nout: %s\nerr: %s", code, out.String(), errOut.String())
	}

	want := sentPassword(t, gateway)
	if want == "" {
		t.Fatal("the request carried an empty password")
	}
	if !strings.Contains(out.String(), "WIBOX_PASSWORD="+want) {
		t.Errorf("printed output does not carry the password that was sent (%s):\n%s", want, out.String())
	}
	if !strings.Contains(out.String(), "WIBOX_ACCOUNT=OX00000000001f28dd003-2021-abcdef") {
		t.Errorf("printed output does not carry the account from the response:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "WIBOX_DEVICE_ID=testdevice01") {
		t.Errorf("printed output does not carry the device id:\n%s", out.String())
	}
	// Expiry is in the answer and has to reach the user: the credentials stop
	// working on that date.
	if !strings.Contains(out.String(), "2026-11-30") {
		t.Errorf("the expiry date is not reported:\n%s", out.String())
	}
}

func TestAcceptInvitationExplainsASpentInvitation(t *testing.T) {
	rejected := strings.Replace(enrolSuccessAnswer, "<result>0</result>", "<result>100151007</result>", 1)
	gateway := &fakeEnrolGateway{answer: rejected}
	server := startEnrolGateway(t, gateway)

	var out, errOut strings.Builder
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	code := acceptInvitationVia(ctx, "InviteCode=spent&DeviceId=testdevice01", server.URL,
		&http.Client{Timeout: 5 * time.Second}, &out, &errOut)
	if code != 1 {
		t.Fatalf("exit = %d, want 1 for a server verdict", code)
	}
	if strings.Contains(out.String(), "WIBOX_ACCOUNT=") {
		t.Error("credentials were printed for a rejected accept")
	}
	if !strings.Contains(errOut.String(), "spent") {
		t.Errorf("the rejection is not explained:\n%s", errOut.String())
	}
}

func TestAcceptInvitationRejectsABadLinkBeforeAnyRequest(t *testing.T) {
	gateway := &fakeEnrolGateway{answer: enrolSuccessAnswer}
	server := startEnrolGateway(t, gateway)

	var out, errOut strings.Builder
	code := acceptInvitationVia(context.Background(), "https://share.qvcloud.net/x?OwnerId=1", server.URL,
		&http.Client{Timeout: 5 * time.Second}, &out, &errOut)
	if code != 2 {
		t.Fatalf("exit = %d, want 2 for a malformed link", code)
	}
	if steps, _, _ := gateway.snapshot(); len(steps) != 0 {
		t.Errorf("the gateway was contacted anyway: %v", steps)
	}
}
