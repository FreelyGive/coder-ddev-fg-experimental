package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"time"

	"github.com/coder/coder/v2/codersdk"
	"github.com/google/uuid"
	"golang.org/x/crypto/ssh"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "portal" {
		if err := portalMain(); err != nil {
			log.Fatal(err)
		}
		return
	}
	origin := flag.String("url", "", "Coder HTTPS origin")
	target := flag.String("workspace", "", "one workspace UUID")
	pub := flag.String("device", "", "path to a single SSH public key")
	probe := flag.Bool("check", false, "check the complete Core connection once and exit")
	flag.Parse()
	u, err := url.Parse(*origin)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		log.Fatal("expected Coder HTTPS origin")
	}
	id, err := uuid.Parse(*target)
	if err != nil || id == uuid.Nil {
		log.Fatal("expected workspace UUID")
	}
	var device ssh.PublicKey
	if !*probe {
		data, err := os.ReadFile(*pub)
		if err != nil {
			log.Fatal("cannot read device public key")
		}
		key, _, opts, rest, err := ssh.ParseAuthorizedKey(data)
		if err != nil || len(opts) != 0 || len(bytes.TrimSpace(rest)) != 0 {
			log.Fatal("expected one plain SSH public key")
		}
		device = key
	} else if *pub != "" {
		log.Fatal("use either -check or -device")
	}
	input, err := os.Stdin.Stat()
	if err != nil || input.Mode()&os.ModeCharDevice != 0 {
		log.Fatal("supply a scoped token through a private pipe")
	}
	secret, err := io.ReadAll(io.LimitReader(os.Stdin, 4096))
	token := bytes.TrimSpace(secret)
	if err != nil || len(secret) == 4096 || len(token) == 0 || bytes.ContainsAny(token, " \t\n\r") {
		log.Fatal("invalid token input")
	}
	client := codersdk.New(u, codersdk.WithSessionToken(string(token)))
	client.HTTPClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	host, err := newHostKey()
	if err != nil {
		log.Fatal("host key creation failed")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	preflight, done := context.WithTimeout(ctx, 15*time.Second)
	ws, err := workspace(preflight, client, id)
	done()
	if err != nil {
		log.Fatal("Coder could not read this workspace with the supplied grant")
	}
	if _, err := agentID(ws, id); err != nil {
		log.Fatal(err)
	}
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		log.Fatal("cannot bind loopback")
	}
	if *probe {
		if err := check(ctx, ln, host, coderBridge(client, id)); err != nil {
			log.Fatal("Core connection check failed")
		}
		fmt.Println("PASS: Coder SDK reached Herdr Core on the assigned workspace")
		return
	}
	fmt.Printf("SSH user herdr at %s, host key %s\n", ln.Addr(), ssh.FingerprintSHA256(host.PublicKey()))
	if err := serve(ctx, ln, serverConfig(host, device), coderBridge(client, id)); err != nil && ctx.Err() == nil {
		log.Fatal("listener failed")
	}
}
