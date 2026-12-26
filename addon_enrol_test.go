package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func readRunScript(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("wibox/run.sh")
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// The option is useless unless the add-on reaches it before the check that used to
// stop the container: refusing to start without the credentials is what made the
// binary that creates them unreachable in the first place.
func TestAddonRunsTheEnrolmentBeforeDemandingCredentials(t *testing.T) {
	script := readRunScript(t)

	enrol := strings.Index(script, `ACCEPT_INVITE="$(value accept_invite)"`)
	if enrol < 0 {
		t.Fatal("run.sh never reads the accept_invite option")
	}
	required := strings.Index(script, "for required in WIBOX_ACCOUNT")
	if required < 0 {
		t.Fatal("run.sh no longer checks the required options")
	}
	if enrol > required {
		t.Fatalf("the enrolment is read at %d, after the required check at %d", enrol, required)
	}

	config, err := os.ReadFile("wibox/config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"accept_invite: \"\"", "accept_invite: \"str?\""} {
		if !strings.Contains(string(config), want) {
			t.Errorf("config.yaml is missing %q, so the option cannot be set from Home Assistant", want)
		}
	}
}

// The invitation is consumed by using it. A restart loop that sent it again would
// leave the user with 100151007 and no credentials, which is unrecoverable without
// generating another invitation in the stock app.
func TestAddonOnlyBurnsAnInvitationThatReachedTheServer(t *testing.T) {
	script := readRunScript(t)
	if !strings.Contains(script, `if [ "$RC" -le 1 ]; then`) {
		t.Error("run.sh marks the link regardless of the exit code; a network failure would burn an intact invitation")
	}
	if !strings.Contains(script, "accept-invite.used") {
		t.Error("run.sh keeps no record of a used invitation, so a restart would send it again")
	}
	if !strings.Contains(script, `chmod 600`) {
		t.Error("the dump holds an account password and is left world readable")
	}
}

// Walks the script with a fake daemon. The paths are rewritten because /data only
// exists inside the add-on; the logic under test is the same.
func TestAddonEnrolmentFlow(t *testing.T) {
	for _, tool := range []string{"sh", "jq", "sha256sum"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is not available here", tool)
		}
	}

	dir := t.TempDir()
	data := filepath.Join(dir, "data")
	bin := filepath.Join(dir, "bin")
	for _, d := range []string{data, bin} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	script := strings.ReplaceAll(readRunScript(t), "/data/", data+"/")
	runPath := filepath.Join(dir, "run.sh")
	if err := os.WriteFile(runPath, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	calls := filepath.Join(dir, "calls")
	fake := "#!/bin/sh\necho call >> " + calls + "\necho 'result: 0'\necho 'WIBOX_ACCOUNT=OX-test'\necho 'WIBOX_PASSWORD=uuid-test'\n"
	if err := os.WriteFile(filepath.Join(bin, "wibox-daemon"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	options := `{"accept_invite":"InviteCode=x&DeviceId=y"}`
	if err := os.WriteFile(filepath.Join(data, "options.json"), []byte(options), 0o644); err != nil {
		t.Fatal(err)
	}

	run := func() string {
		t.Helper()
		cmd := exec.Command("sh", runPath)
		cmd.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"))
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("run.sh: %v\n%s", err, out)
		}
		return string(out)
	}

	first := run()
	if !strings.Contains(first, "WIBOX_ACCOUNT=OX-test") {
		t.Errorf("the credentials are not in the log:\n%s", first)
	}
	if !strings.Contains(first, "vacia accept_invite") {
		t.Errorf("the log does not say to clear the option:\n%s", first)
	}

	// What a watchdog restart looks like.
	second := run()
	if strings.Contains(second, "ya se envio una vez") == false {
		t.Errorf("a restart did not recognise the spent link:\n%s", second)
	}

	sent, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(string(sent), "call"); got != 1 {
		t.Fatalf("the invitation was sent %d times across two starts, want 1", got)
	}

	info, err := os.Stat(filepath.Join(data, "accept-invite.out"))
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Errorf("the dump with the password is %04o, want 0600", mode)
	}
}
