package main

import (
	"bytes"
	"context"
	"io"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/coder/v2/codersdk"
	"github.com/google/uuid"
	"golang.org/x/crypto/ssh"
)

func TestAgentBinding(t *testing.T) {
	id, agent := uuid.New(), uuid.New()
	for _, tc := range []struct {
		name      string
		workspace uuid.UUID
		state     codersdk.WorkspaceStatus
		agent     string
		status    codersdk.WorkspaceAgentStatus
		copies    int
		ok        bool
	}{
		{"assigned", id, "running", "main", "connected", 1, true},
		{"replaced", uuid.New(), "running", "main", "connected", 1, false},
		{"stopped", id, "stopped", "main", "connected", 1, false},
		{"offline", id, "running", "main", "disconnected", 1, false},
		{"other", id, "running", "other", "connected", 1, false},
		{"ambiguous", id, "running", "main", "connected", 2, false},
		{"missing", id, "running", "main", "connected", 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ws := codersdk.Workspace{ID: tc.workspace}
			ws.LatestBuild.Status = tc.state
			for range tc.copies {
				ws.LatestBuild.Resources = append(ws.LatestBuild.Resources, codersdk.WorkspaceResource{
					Agents: []codersdk.WorkspaceAgent{{Name: tc.agent, Status: tc.status, ID: agent}},
				})
			}
			got, err := agentID(ws, id)
			if (err == nil) != tc.ok || (tc.ok && got != agent) {
				t.Fatalf("agent %v error %v", got, err)
			}
		})
	}
}

func signer(t *testing.T) ssh.Signer {
	t.Helper()
	key, err := newHostKey()
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func start(t *testing.T, device ssh.PublicKey, run bridge) (string, ssh.PublicKey) {
	t.Helper()
	host := signer(t)
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	go serve(ctx, ln, serverConfig(host, device), run)
	return ln.Addr().String(), host.PublicKey()
}

func TestSSH(t *testing.T) {
	device := signer(t)
	var calls atomic.Int32
	addr, host := start(t, device.PublicKey(), func(ctx context.Context, ch ssh.Channel) error {
		calls.Add(1)
		_, err := io.Copy(ch, ch)
		return err
	})
	dial := func(user string, key ssh.Signer) (*ssh.Client, error) {
		return ssh.Dial("tcp", addr, &ssh.ClientConfig{User: user, Auth: []ssh.AuthMethod{ssh.PublicKeys(key)}, HostKeyCallback: ssh.FixedHostKey(host), Timeout: 3 * time.Second})
	}
	if c, err := dial("herdr", signer(t)); err == nil {
		c.Close()
		t.Fatal("unknown device admitted")
	}
	if c, err := dial("other", device); err == nil {
		c.Close()
		t.Fatal("wrong login admitted")
	}
	c, err := dial("herdr", device)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if _, err := c.Dial("tcp", "127.0.0.1:22"); err == nil {
		t.Fatal("forwarding allowed")
	}
	s, err := c.NewSession()
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RequestPty("xterm", 40, 80, nil); err == nil {
		t.Fatal("pty allowed")
	}
	if err := s.Shell(); err == nil {
		t.Fatal("shell allowed")
	}
	if err := s.RequestSubsystem("sftp"); err == nil {
		t.Fatal("subsystem allowed")
	}
	if err := s.Start("hc connect; exit"); err == nil {
		t.Fatal("unexpected command allowed")
	}
	if _, err := c.NewSession(); err == nil {
		t.Fatal("second channel allowed")
	}
	if calls.Load() != 0 {
		t.Fatal("rejected request reached workspace")
	}
	s.Close()
	for _, command := range []string{"hc connect", "herdr-core connect", coreProbe} {
		c, err := dial("herdr", device)
		if err != nil {
			t.Fatal(err)
		}
		s, err := c.NewSession()
		if err != nil {
			t.Fatal(err)
		}
		payload := bytes.Repeat([]byte{0, 13, 10, 0xff}, 32768)
		s.Stdin = bytes.NewReader(payload)
		out, err := s.Output(command)
		c.Close()
		if err != nil || !bytes.Equal(payload, out) {
			t.Fatalf("protocol changed: %d bytes, %v", len(out), err)
		}
	}
	if calls.Load() != 3 {
		t.Fatal("unexpected number of calls")
	}
}
