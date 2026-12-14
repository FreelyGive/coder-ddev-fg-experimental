// Each SSH session resolves one authenticated device grant before contacting Core.
package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"time"

	"golang.org/x/crypto/ssh"
)

// The upstream Linux client probes PATH and then the standard install path.
// Recognize its request exactly. Never execute any string from the client.
const coreProbe = `sh -c 'p=$(command -v herdr-core) || p=$HOME/.local/bin/herdr-core; [ -x "$p" ] || { echo "herdr-core is not installed here" >&2; exit 127; }; exec "$p" connect'`

type bridge func(context.Context, ssh.Channel) error

func newHostKey() (ssh.Signer, error) {
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	return ssh.NewSignerFromKey(key)
}

func serverConfig(host ssh.Signer, device ssh.PublicKey) *ssh.ServerConfig {
	cfg := &ssh.ServerConfig{MaxAuthTries: 3, PublicKeyCallback: func(c ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
		if c.User() != "herdr" || !bytes.Equal(device.Marshal(), key.Marshal()) {
			return nil, errors.New("unknown device or login")
		}
		return &ssh.Permissions{}, nil
	}}
	cfg.AddHostKey(host)
	return cfg
}

// Reject shell, PTY, forwarding, subsystems and additional channels.
// The listener or device grant may impose a shorter lifetime.
func serveConn(parent context.Context, raw net.Conn, cfg *ssh.ServerConfig, route router) error {
	defer raw.Close()
	ctx, cancel := context.WithTimeout(parent, time.Hour)
	defer cancel()
	stop := context.AfterFunc(ctx, func() { raw.Close() })
	defer stop()
	if err := raw.SetDeadline(time.Now().Add(15 * time.Second)); err != nil {
		return err
	}
	conn, chans, requests, err := ssh.NewServerConn(raw, cfg)
	if err != nil {
		return err
	}
	defer conn.Close()
	run, release := route(ctx, conn)
	if run == nil {
		return errors.New("access expired")
	}
	defer release()
	go ssh.DiscardRequests(requests)
	go func() { conn.Wait(); cancel() }()
	for next := range chans {
		if next.ChannelType() != "session" || len(next.ExtraData()) != 0 {
			_ = next.Reject(ssh.Prohibited, "session only")
			continue
		}
		ch, reqs, err := next.Accept()
		if err != nil {
			return err
		}
		defer ch.Close()
		go func() {
			for other := range chans {
				_ = other.Reject(ssh.Prohibited, "one session only")
			}
		}()
		for req := range reqs {
			var cmd struct{ Command string }
			if req.Type != "exec" || ssh.Unmarshal(req.Payload, &cmd) != nil ||
				(cmd.Command != "hc connect" && cmd.Command != "herdr-core connect" && cmd.Command != coreProbe) {
				_ = req.Reply(false, nil)
				continue
			}
			if err := raw.SetDeadline(time.Time{}); err != nil {
				return err
			}
			if err := req.Reply(true, nil); err != nil {
				return err
			}
			go func() { ssh.DiscardRequests(reqs); cancel() }()
			err := run(ctx, ch)
			var status uint32
			if err != nil {
				status = 1
			}
			_, _ = ch.SendRequest("exit-status", false, ssh.Marshal(struct{ Status uint32 }{status}))
			return err
		}
		return errors.New("no Core request")
	}
	return errors.New("no SSH session")
}

type router func(context.Context, *ssh.ServerConn) (bridge, func())

func serve(ctx context.Context, listener net.Listener, cfg *ssh.ServerConfig, run bridge) error {
	return listenSSH(ctx, listener, cfg, func(context.Context, *ssh.ServerConn) (bridge, func()) { return run, func() {} })
}
func listenSSH(ctx context.Context, listener net.Listener, cfg *ssh.ServerConfig, route router) error {
	defer listener.Close()
	stop := context.AfterFunc(ctx, func() { listener.Close() })
	defer stop()
	// Limit work even for local clients that leave a handshake unfinished.
	slots := make(chan struct{}, 4)
	for {
		c, err := listener.Accept()
		if err != nil {
			return err
		}
		select {
		case slots <- struct{}{}:
			go func() {
				defer func() { <-slots }()
				if err := serveConn(ctx, c, cfg, route); err != nil && ctx.Err() == nil {
					// SDK errors may include response bodies. Keep them private.
					fmt.Println("connection rejected or closed before completion")
				}
			}()
		default:
			_ = c.Close()
		}
	}
}
