package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/oauth2"
)

func origin(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.String() != raw {
		return nil, errors.New("set HTTPS origins without paths or trailing slashes")
	}
	return u, nil
}

func portalMain() error {
	if os.Geteuid() == 0 {
		return errors.New("run the gateway as a dedicated non-root user")
	}
	coder, err := origin(os.Getenv("HERDR_CODER_URL"))
	if err != nil {
		return err
	}
	public, err := origin(os.Getenv("HERDR_PORTAL_URL"))
	if err != nil {
		return err
	}
	tid, err := uuid.Parse(os.Getenv("HERDR_TEMPLATE_ID"))
	if err != nil || tid == uuid.Nil {
		return errors.New("provide one Coder template UUID")
	}
	dns := os.Getenv("HERDR_SSH_DOMAIN")
	if len(dns) > 210 || !regexp.MustCompile(`^([a-z0-9][a-z0-9-]*\.)+[a-z]{2,}$`).MatchString(dns) {
		return errors.New("invalid SSH domain")
	}
	first, _ := strconv.Atoi(os.Getenv("HERDR_PORT_FIRST"))
	last, _ := strconv.Atoi(os.Getenv("HERDR_PORT_LAST"))
	if first < 1024 || last < first || last > 65535 || last-first >= 256 {
		return errors.New("configure 1 to 256 unprivileged SSH ports")
	}
	clientID := os.Getenv("HERDR_CLIENT_ID")
	dir := os.Getenv("CREDENTIALS_DIRECTORY")
	if dir == "" || clientID == "" {
		return errors.New("missing systemd credentials or Coder client ID")
	}
	secret, err := os.ReadFile(dir + "/oauth-secret")
	if err != nil || len(strings.TrimSpace(string(secret))) == 0 {
		return errors.New("missing OAuth secret")
	}
	seed, err := os.ReadFile(dir + "/host-seed")
	if err != nil || len(seed) != 32 {
		return errors.New("missing host seed")
	}
	ctx := context.Background()
	p := &portal{coder: coder, public: public, templateID: tid, sessions: make(map[string]session),
		registry: &registry{root: ctx, seed: seed, domain: dns, bind: "0.0.0.0", first: first, last: last, endpoints: make(map[uuid.UUID]*endpoint)},
		oauth: oauth2.Config{ClientID: clientID, ClientSecret: strings.TrimSpace(string(secret)), RedirectURL: public.String() + "/callback",
			Scopes:   []string{"user:read", "workspace:read", "workspace:ssh"},
			Endpoint: oauth2.Endpoint{AuthURL: coder.String() + "/oauth2/authorize", TokenURL: coder.String() + "/oauth2/tokens", AuthStyle: oauth2.AuthStyleInHeader}}}
	p.verify = func(c context.Context, who identity) bool {
		if !grantValid(c, who.client, who.workspace, who.agent) {
			return false
		}
		host, e := newHostKey()
		if e != nil {
			return false
		}
		ln, e := net.Listen("tcp4", "127.0.0.1:0")
		return e == nil && check(c, ln, host, coderBridge(who.client, who.workspace, who.agent)) == nil
	}
	go p.sweep(ctx)
	fmt.Println("Connect Herdr portal ready on loopback")
	srv := http.Server{Addr: "127.0.0.1:9781", Handler: p, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 55 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
	return srv.ListenAndServe()
}
