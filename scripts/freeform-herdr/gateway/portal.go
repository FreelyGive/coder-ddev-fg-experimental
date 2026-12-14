package main

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/coder/coder/v2/codersdk"
	"github.com/coder/coder/v2/codersdk/wsrelated"
	"github.com/google/uuid"
	"golang.org/x/crypto/ssh"
	"golang.org/x/oauth2"
)

type session struct {
	identity
	state, verifier, csrf string
	deadline              time.Time
}

type portal struct {
	coder, public *url.URL
	templateID    uuid.UUID
	oauth         oauth2.Config
	registry      *registry
	mu            sync.Mutex
	sessions      map[string]session
	verify        func(context.Context, identity) bool
}

const cookieName = "__Host-herdr"

func (p *portal) save(w http.ResponseWriter, s session) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.sessions) >= 1024 {
		return false
	}
	id := oauth2.GenerateVerifier()
	p.sessions[id] = s
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: id, Path: "/", MaxAge: int(time.Until(s.deadline).Seconds()), Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	return true
}

func (p *portal) load(r *http.Request, consume bool) (session, bool) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return session{}, false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	s, ok := p.sessions[c.Value]
	if consume {
		delete(p.sessions, c.Value)
	}
	return s, ok && time.Now().Before(s.deadline)
}

func (p *portal) sweep(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			p.mu.Lock()
			for k, s := range p.sessions {
				if !now.Before(s.deadline) {
					delete(p.sessions, k)
				}
			}
			p.mu.Unlock()
		}
	}
}

func (p *portal) callback(ctx context.Context, s session, code string) (identity, error) {
	denied := errors.New("could not verify Coder access")
	token, err := p.oauth.Exchange(ctx, code, oauth2.VerifierOption(s.verifier))
	if err != nil || !token.Valid() {
		return identity{}, denied
	}
	c := codersdk.New(p.coder, codersdk.WithSessionToken(token.AccessToken))
	c.HTTPClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	me, err := c.User(ctx, codersdk.Me)
	if err != nil || me.ID == uuid.Nil || me.Username == "" {
		return identity{}, denied
	}
	ws, err := c.Workspace(ctx, s.workspace, codersdk.WorkspaceOptions{IncludeRelated: &wsrelated.Config{
		LatestBuild: &wsrelated.LatestBuild{Job: &wsrelated.Job{}, Resources: &wsrelated.Resources{Agents: &wsrelated.Agents{Apps: &wsrelated.Apps{}}}},
	}})
	if err != nil || ws.TemplateID != p.templateID {
		return identity{}, denied
	}
	agent, err := agentID(ws, s.workspace)
	if err != nil {
		return identity{}, denied
	}
	enabled := false
	for _, res := range ws.LatestBuild.Resources {
		for _, a := range res.Agents {
			if a.ID != agent {
				continue
			}
			for _, app := range a.Apps {
				if app.External && app.Slug == "connect-herdr" && app.URL == p.public.String()+"/connect?workspace="+ws.ID.String() {
					enabled = true
				}
			}
		}
	}
	if !enabled {
		return identity{}, denied
	}
	end := time.Now().Add(time.Hour)
	if !token.Expiry.IsZero() && token.Expiry.Before(end) {
		end = token.Expiry
	}
	who := identity{user: me.ID, workspace: ws.ID, agent: agent, login: me.Username, name: ws.OwnerName + "/" + ws.Name, client: c, expires: end}
	if !grantValid(ctx, c, ws.ID, agent) {
		return identity{}, denied
	}
	return who, nil
}

func (p *portal) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'; style-src 'unsafe-inline'; form-action 'self'; base-uri 'none'")
	if r.Host != p.public.Host {
		http.Error(w, "Invalid host", 400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	fail := func() { http.Error(w, "Access unavailable. Check Coder permissions and reopen Connect Herdr.", 403) }
	switch {
	case r.Method == "GET" && r.URL.Path == "/connect":
		ws, err := uuid.Parse(r.URL.Query().Get("workspace"))
		if err != nil || ws == uuid.Nil {
			fail()
			return
		}
		s := session{identity: identity{workspace: ws}, state: oauth2.GenerateVerifier(), verifier: oauth2.GenerateVerifier(), deadline: time.Now().Add(5 * time.Minute)}
		if !p.save(w, s) {
			http.Error(w, "Try again later", 503)
			return
		}
		http.Redirect(w, r, p.oauth.AuthCodeURL(s.state, oauth2.S256ChallengeOption(s.verifier)), http.StatusFound)
	case r.Method == "GET" && r.URL.Path == "/callback":
		s, ok := p.load(r, true)
		if !ok || s.state == "" || s.state != r.URL.Query().Get("state") || r.URL.Query().Get("code") == "" {
			fail()
			return
		}
		who, err := p.callback(ctx, s, r.URL.Query().Get("code"))
		if err != nil {
			fail()
			return
		}
		if p.registry.prepare(who.workspace) != nil {
			http.Error(w, "No SSH ports available. Contact the gateway administrator.", 503)
			return
		}
		if !p.save(w, session{identity: who, csrf: oauth2.GenerateVerifier(), deadline: minTime(who.expires, time.Now().Add(10*time.Minute))}) {
			fail()
			return
		}
		http.Redirect(w, r, "/devices", 303)
	case r.URL.Path == "/devices" && (r.Method == "GET" || r.Method == "POST"):
		s, ok := p.load(r, false)
		if !ok || s.user == uuid.Nil || s.csrf == "" {
			fail()
			return
		}
		if r.Method == "POST" {
			r.Body = http.MaxBytesReader(w, r.Body, 8192)
			if r.Header.Get("Origin") != p.public.String() || r.ParseForm() != nil || r.PostForm.Get("csrf") != s.csrf {
				fail()
				return
			}
			if raw := r.PostForm.Get("remove"); raw != "" {
				id, err := uuid.Parse(raw)
				if err != nil || !p.registry.remove(s.identity, id) {
					fail()
					return
				}
			} else {
				key, err := parseDevice([]byte(r.PostForm.Get("public")))
				if err != nil {
					p.render(w, s, "Paste one SSH public key from your phone. Never enter a private key.")
					return
				}
				if !p.verify(ctx, s.identity) {
					p.render(w, s, "Cannot reach Core. Check workspace access and the Herdr Core setting.")
					return
				}
				if _, err := p.registry.enroll(s.identity, key); err != nil {
					p.render(w, s, err.Error())
					return
				}
			}
			http.Redirect(w, r, "/devices", 303)
			return
		}
		p.render(w, s, "")
	default:
		http.NotFound(w, r)
	}
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

func (p *portal) render(w http.ResponseWriter, s session, message string) {
	data := struct {
		Login, Workspace, Address, Host, CSRF, Message string
		Port                                           int
		Devices                                        map[string]string
	}{Login: s.login, Workspace: s.name, CSRF: s.csrf, Message: message, Devices: make(map[string]string)}
	p.registry.mu.Lock()
	if ep := p.registry.endpoints[s.workspace]; ep != nil {
		data.Address, data.Port, data.Host = ep.address, ep.port, ssh.FingerprintSHA256(ep.host.PublicKey())
		for id, d := range ep.devices {
			if d.user == s.user {
				data.Devices[id.String()] = fmt.Sprintf("%s · until %s", d.fingerprint, d.expires.UTC().Format("15:04 UTC"))
			}
		}
	}
	p.registry.mu.Unlock()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = page.Execute(w, data)
}

var page = template.Must(template.New("connect").Parse(`<!doctype html><html lang="en"><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1"><title>Connect Herdr</title>
<style>body{font:17px/1.55 system-ui;margin:3rem auto;padding:0 1rem;max-width:41rem;color:#162735;background:#f5f8fa}section{background:white;padding:1.25rem;border:1px solid #ccd9e0;border-radius:.8rem;margin:1rem 0}h1,h2{line-height:1.2;margin:.5rem 0}h2{font-size:1.2rem}code,dd{overflow-wrap:anywhere;font:1rem/1.6 monospace}dt{font-weight:bold}dd{margin:0 0 .5rem}button{background:#095a56;padding:.7rem 1rem;color:white;border:0;border-radius:.4rem;font:inherit;cursor:pointer}input{box-sizing:border-box;width:100%;font:inherit;padding:.7rem;margin:.5rem 0}form{margin:1rem 0}strong{color:#922b11}</style>
<main><h1>Connect Herdr</h1><p>Signed in as <b>{{.Login}}</b> · {{.Workspace}}</p>
{{if .Message}}<strong role="alert">{{.Message}}</strong>{{end}}
{{if .Address}}<section><h2>Add this machine in Herdr</h2><dl>
<dt>Address</dt><dd>{{.Address}}</dd><dt>User</dt><dd>{{.Login}}</dd><dt>Port</dt><dd>{{.Port}}</dd>
<dt>Verify the SSH host fingerprint</dt><dd>{{.Host}}</dd></dl>
If the fingerprint differs, cancel the connection.</section>
{{end}}{{if .Devices}}<section><h2>Your devices</h2>{{range $id,$label:=.Devices}}<form method="post" action="/devices"><input type="hidden" name="csrf" value="{{$.CSRF}}"><p><code>{{$label}}</code></p>
<button name="remove" value="{{$id}}">Disconnect and remove</button></form>{{end}}</section>{{end}}
<section><h2>Authorize a phone</h2><p>Copy the phone’s SSH public key. This grants terminal and file access to the shared workspace, including other Core sessions. Each person should sign in separately.</p>
<form method="post" action="/devices"><input type="hidden" name="csrf" value="{{.CSRF}}">
<label>Phone public key<input name="public" autocomplete="off" spellcheck="false" required maxlength="4096" pattern="(ssh-ed25519|ssh-rsa|ecdsa-sha2-nistp256) .+" placeholder="ssh-ed25519 …"></label>
<button>Authorize for up to one hour</button></form></section>
<p>Return through Connect Herdr to manage your devices. A workspace rebuild or gateway restart ends access.</p></main></html>`))
