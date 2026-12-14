package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"time"

	"golang.org/x/crypto/ssh"
)

// Exercise the same SSH server and Coder connection as an external client.
// The one-use device key stays in memory. Discard terminal metadata.
func check(parent context.Context, ln net.Listener, host ssh.Signer, run bridge) error {
	ctx, cancel := context.WithTimeout(parent, 45*time.Second)
	defer cancel()
	device, err := newHostKey()
	if err != nil {
		return err
	}
	go serve(ctx, ln, serverConfig(host, device.PublicKey()), run)
	raw, err := net.DialTimeout("tcp", ln.Addr().String(), time.Second)
	if err != nil {
		return err
	}
	defer raw.Close()
	if deadline, ok := ctx.Deadline(); ok {
		_ = raw.SetDeadline(deadline)
	}
	conn, chs, reqs, err := ssh.NewClientConn(raw, ln.Addr().String(), &ssh.ClientConfig{
		User: "herdr", Auth: []ssh.AuthMethod{ssh.PublicKeys(device)}, HostKeyCallback: ssh.FixedHostKey(host.PublicKey()),
	})
	if err != nil {
		return err
	}
	client := ssh.NewClient(conn, chs, reqs)
	defer client.Close()
	s, err := client.NewSession()
	if err != nil {
		return err
	}
	defer s.Close()
	in, err := s.StdinPipe()
	if err != nil {
		return err
	}
	out, err := s.StdoutPipe()
	if err != nil {
		return err
	}
	if err := s.Start("hc connect"); err != nil {
		return err
	}
	if _, err := io.WriteString(in, `{"jsonrpc":"2.0","id":1,"method":"terminal.list","params":{}}`+"\n"); err != nil {
		return err
	}
	var reply struct {
		JSONRPC string `json:"jsonrpc"`
		ID      int    `json:"id"`
		Result  *struct {
			Terminals *[]json.RawMessage `json:"terminals"`
		} `json:"result"`
	}
	if err := json.NewDecoder(io.LimitReader(out, 8<<20)).Decode(&reply); err != nil {
		return err
	}
	if reply.JSONRPC != "2.0" || reply.ID != 1 || reply.Result == nil || reply.Result.Terminals == nil {
		return errors.New("missing Core terminal list")
	}
	return nil
}
