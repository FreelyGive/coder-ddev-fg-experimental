package main

import (
	"bytes"
	"context"
	"errors"
	"log"
	"time"

	"github.com/coder/coder/v2/codersdk"
	"github.com/google/uuid"
	"golang.org/x/crypto/ssh"
)

func parseDevice(data []byte) (ssh.PublicKey, error) {
	if bytes.ContainsAny(bytes.TrimSpace(data), "\r\n") {
		return nil, errors.New("one line required")
	}
	if !bytes.HasPrefix(data, []byte("ssh-")) && !bytes.HasPrefix(data, []byte("ecdsa-")) {
		return nil, errors.New("public key required")
	}
	key, _, opts, rest, err := ssh.ParseAuthorizedKey(data)
	if err != nil || len(opts) != 0 || len(bytes.TrimSpace(rest)) != 0 {
		return nil, errors.New("expected exactly one SSH public key")
	}
	if key.Type() != ssh.KeyAlgoED25519 && key.Type() != ssh.KeyAlgoRSA && key.Type() != ssh.KeyAlgoECDSA256 {
		return nil, errors.New("unsupported device key type")
	}
	return key, nil
}

// The device cannot choose the workspace or use another session after a
// rebuild. Failure to revalidate stops the device grant, including live SSH.
func grantValid(ctx context.Context, client *codersdk.Client, ws, agent uuid.UUID) bool {
	w, err := workspace(ctx, client, ws)
	if err != nil {
		return false
	}
	active, err := agentID(w, ws)
	if err != nil || active != agent {
		return false
	}
	obj := codersdk.AuthorizationObject{ResourceType: codersdk.ResourceWorkspace, ResourceID: ws.String()}
	allowed, err := client.AuthCheck(ctx, codersdk.AuthorizationRequest{Checks: map[string]codersdk.AuthorizationCheck{
		"ssh":    {Object: obj, Action: codersdk.ActionSSH},
		"update": {Object: obj, Action: codersdk.ActionUpdate},
	}})
	update, known := allowed["update"]
	return err == nil && allowed["ssh"] && known && !update
}

func watchGrant(ctx context.Context, stop context.CancelFunc, interval time.Duration, valid func(context.Context) bool) {
	tick := time.NewTicker(interval)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			check, done := context.WithTimeout(ctx, 8*time.Second)
			ok := valid(check)
			done()
			if !ok {
				if ctx.Err() == nil {
					log.Print("grant check failed, ending device access")
				}
				stop()
				return
			}
		}
	}
}
