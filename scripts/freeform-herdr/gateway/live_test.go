package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/ssh"
)

// TestLiveCore exercises a real hc client without handling a Coder API secret.
// Only this test substitutes an existing OpenSSH alias for the SDK dialer.
func TestLiveCore(t *testing.T) {
	alias := os.Getenv("TEST_HERDR_ALIAS")
	if alias == "" {
		t.Skip("requires TEST_HERDR_ALIAS and TEST_WORKSPACE_ID")
	}
	id, err := uuid.Parse(os.Getenv("TEST_WORKSPACE_ID"))
	if err != nil || id == uuid.Nil || !regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*$`).MatchString(alias) {
		t.Fatal("invalid test target")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	device, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	backend := func(ctx context.Context, ch ssh.Channel) error {
		cmd := exec.CommandContext(ctx, "ssh", "-T", "-oBatchMode=yes", "-oForwardAgent=no", "-oClearAllForwardings=yes", alias, coreCommand(id))
		cmd.Stdin, cmd.Stdout = ch, ch
		cmd.WaitDelay = time.Second
		return cmd.Run()
	}
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if err := check(ctx, ln, signer(t), backend); err != nil {
		t.Fatalf("check: %v", err)
	}
	addr, host := start(t, device.PublicKey(), backend)
	temp := t.TempDir()
	path := func(name string) string { return filepath.Join(temp, name) }
	save := func(name string, b []byte) {
		if err := os.WriteFile(path(name), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	block, err := ssh.MarshalPrivateKey(key, "one test")
	if err != nil {
		t.Fatal(err)
	}
	save("device", pem.EncodeToMemory(block))
	_, port, _ := net.SplitHostPort(addr)
	save("known", []byte("[127.0.0.1]:"+port+" "+string(ssh.MarshalAuthorizedKey(host))))
	// Isolate the test client and its state. Do not use Desktop's running core.
	env := append(os.Environ(), "HC_SESSION=gw"+uuid.NewString()[:8], "HC_SOCKET="+path("hc.sock"),
		"XDG_STATE_HOME="+temp, "XDG_CONFIG_HOME="+temp)
	hc := func(args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, "hc", args...)
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		return strings.TrimSpace(string(out)), err
	}

	via := fmt.Sprintf("ssh -F /dev/null -T -o BatchMode=yes -o IdentitiesOnly=yes -o StrictHostKeyChecking=yes -o UserKnownHostsFile=%s -i %s -p %s herdr@127.0.0.1", quote(path("known")), quote(path("device")), port)
	defer hc("server", "stop")
	if out, err := hc("machine", "add", "--name", "check", "--via", via); err != nil {
		t.Fatalf("add: %s: %v", out, err)
	}
	out, err := hc("exec", "--on", "check", "/usr/bin/printenv", "CODER_WORKSPACE_ID")
	if err != nil || out != id.String() {
		t.Fatalf("workspace identity check failed: %v", err)
	}
	t.Log("verified the workspace ID through hc, loopback SSH and the Coder alias")
}

func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }
