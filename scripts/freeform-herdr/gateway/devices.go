package main

import (
	"context"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	"github.com/coder/coder/v2/codersdk"
	"github.com/google/uuid"
	"golang.org/x/crypto/ssh"
)

type identity struct {
	user, workspace, agent uuid.UUID
	login, name            string
	client                 *codersdk.Client
	expires                time.Time
}
type device struct {
	identity
	fingerprint string
	ctx         context.Context
	stop        context.CancelFunc
}
type endpoint struct {
	address string
	port    int
	host    ssh.Signer
	devices map[uuid.UUID]*device
	close   context.CancelFunc
}
type registry struct {
	mu           sync.Mutex
	root         context.Context
	seed         []byte
	domain, bind string
	first, last  int
	endpoints    map[uuid.UUID]*endpoint
}

// A wildcard DNS record selects the gateway. SSH sends no hostname, so each
// active workspace also gets a distinct port and a stable, distinct host key.
func (r *registry) open(ws uuid.UUID) (*endpoint, error) {
	mac := hmac.New(sha256.New, r.seed)
	mac.Write([]byte("herdr-host-v1/" + ws.String()))
	key, err := ssh.NewSignerFromKey(ed25519.NewKeyFromSeed(mac.Sum(nil)))
	if err != nil {
		return nil, err
	}
	var ln net.Listener
	for p := r.first; p <= r.last; p++ {
		ln, err = net.Listen("tcp4", fmt.Sprintf("%s:%d", r.bind, p))
		if err == nil {
			break
		}
	}
	if ln == nil {
		return nil, errors.New("no gateway port available")
	}
	ctx, stop := context.WithCancel(r.root)
	ep := &endpoint{"w-" + ws.String() + "." + r.domain, ln.Addr().(*net.TCPAddr).Port, key, make(map[uuid.UUID]*device), stop}
	r.endpoints[ws] = ep
	cfg := &ssh.ServerConfig{MaxAuthTries: 3, PublicKeyCallback: func(c ssh.ConnMetadata, k ssh.PublicKey) (*ssh.Permissions, error) {
		r.mu.Lock()
		defer r.mu.Unlock()
		for id, d := range ep.devices {
			if c.User() == d.login && d.fingerprint == ssh.FingerprintSHA256(k) && d.ctx.Err() == nil {
				return &ssh.Permissions{Extensions: map[string]string{"device": id.String()}}, nil
			}
		}
		return nil, errors.New("unknown device")
	}}
	cfg.AddHostKey(key)
	route := func(ctx context.Context, c *ssh.ServerConn) (bridge, func()) {
		id, err := uuid.Parse(c.Permissions.Extensions["device"])
		if err != nil {
			return nil, nil
		}
		r.mu.Lock()
		d := ep.devices[id]
		r.mu.Unlock()
		if d == nil || d.ctx.Err() != nil {
			return nil, nil
		}
		disconnect := context.AfterFunc(d.ctx, func() { c.Close() })
		log.Printf("connected workspace=%s user=%s device=%s", ws, d.user, id)
		run := func(current context.Context, ch ssh.Channel) error {
			if d.ctx.Err() != nil {
				return errors.New("revoked")
			}
			if !grantValid(current, d.client, ws, d.agent) {
				return errors.New("access withdrawn")
			}
			return coderBridge(d.client, ws, d.agent)(current, ch)
		}
		return run, func() { disconnect(); log.Printf("disconnected workspace=%s user=%s device=%s", ws, d.user, id) }
	}
	go func() {
		if err := listenSSH(ctx, ln, cfg, route); err != nil && ctx.Err() == nil {
			log.Printf("SSH listener failed workspace=%s", ws)
			stop()
		}
	}()
	return ep, nil
}

// Reserve an address for five minutes while the phone obtains its key.
// With no device records the SSH listener denies every authentication.
func (r *registry) prepare(ws uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.endpoints[ws] != nil {
		return nil
	}
	ep, err := r.open(ws)
	if err != nil {
		return err
	}
	time.AfterFunc(5*time.Minute, func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.endpoints[ws] == ep && len(ep.devices) == 0 {
			delete(r.endpoints, ws)
			ep.close()
		}
	})
	return nil
}

func (r *registry) enroll(who identity, key ssh.PublicKey) (uuid.UUID, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ws := who.workspace
	fp := ssh.FingerprintSHA256(key)
	if !time.Now().Before(who.expires) {
		return uuid.Nil, errors.New("sign in again")
	}
	ep := r.endpoints[ws]
	if ep == nil {
		var err error
		ep, err = r.open(ws)
		if err != nil {
			return uuid.Nil, err
		}
	}
	count := 0
	for _, other := range ep.devices {
		if other.fingerprint == fp {
			return uuid.Nil, errors.New("device already enrolled, remove it before adding it again")
		}
		if other.user == who.user {
			count++
		}
	}
	if count >= 4 {
		return uuid.Nil, errors.New("remove a device before adding another")
	}
	id := uuid.New()
	ctx, stop := context.WithDeadline(r.root, who.expires)
	d := &device{who, fp, ctx, stop}
	ep.devices[id] = d
	log.Printf("enrolled workspace=%s user=%s device=%s", ws, who.user, id)
	go func() {
		watchGrant(ctx, stop, 15*time.Second, func(c context.Context) bool { return grantValid(c, d.client, ws, d.agent) })
		r.remove(who, id)
	}()
	return id, nil
}

// The actor's immutable Coder ID and workspace must both match. Closing
// the final registration also stops accepting connections on this port.
func (r *registry) remove(who identity, id uuid.UUID) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	ep := r.endpoints[who.workspace]
	if ep == nil {
		return false
	}
	d := ep.devices[id]
	if d == nil || who.user != d.user {
		return false
	}
	delete(ep.devices, id)
	d.stop()
	log.Printf("removed workspace=%s user=%s device=%s", who.workspace, who.user, id)
	if len(ep.devices) == 0 {
		delete(r.endpoints, who.workspace)
		ep.close()
	}
	return true
}
