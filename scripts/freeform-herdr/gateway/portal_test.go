package main

import (
	"context"
	"encoding/json"
	"fmt"
	stdhtml "html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/coder/coder/v2/codersdk"
	"github.com/google/uuid"
	"golang.org/x/crypto/ssh"
	"golang.org/x/oauth2"
)

func testRegistry(t *testing.T) *registry {
	return &registry{root: t.Context(), seed: make([]byte, 32), domain: "ssh.example.org", bind: "127.0.0.1", endpoints: map[uuid.UUID]*endpoint{}}
}

func TestWorkspaceRouting(t *testing.T) {
	r := testRegistry(t)
	ws, other := uuid.New(), uuid.New()
	alice := identity{workspace: ws, user: uuid.New(), login: "alice", expires: time.Now().Add(time.Minute)}
	bob := identity{workspace: ws, user: uuid.New(), login: "bob", expires: alice.expires}
	second := alice
	second.workspace = other
	a, b := signer(t), signer(t)
	add := func(who identity, k ssh.Signer) uuid.UUID {
		id, err := r.enroll(who, k.PublicKey())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { r.remove(who, id) })
		return id
	}
	aid := add(alice, a)
	add(bob, b)
	add(second, b)
	e1, e2 := r.endpoints[ws], r.endpoints[other]
	if e1.address == e2.address || e1.port == e2.port || ssh.FingerprintSHA256(e1.host.PublicKey()) == ssh.FingerprintSHA256(e2.host.PublicKey()) {
		t.Fatal("workspace collision")
	}
	dial := func(ep *endpoint, login string, k ssh.Signer, want bool) *ssh.Client {
		c, err := ssh.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", ep.port), &ssh.ClientConfig{User: login, Auth: []ssh.AuthMethod{ssh.PublicKeys(k)}, HostKeyCallback: ssh.FixedHostKey(ep.host.PublicKey()), Timeout: time.Second})
		if want != (err == nil) {
			t.Fatalf("unexpected auth for %s: %v", login, err)
		}
		if c != nil {
			t.Cleanup(func() { c.Close() })
		}
		return c
	}
	ca := dial(e1, "alice", a, true)
	cb := dial(e1, "bob", b, true)
	dial(e1, "bob", a, false)
	dial(e2, "alice", a, false)
	dial(e2, "alice", b, true)
	if r.remove(bob, aid) || r.remove(second, aid) || !r.remove(alice, aid) {
		t.Fatal("wrong removal policy")
	}
	done := make(chan struct{})
	go func() { ca.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("still connected after removal")
	}
	dial(e1, "alice", a, false)
	if _, _, err := cb.SendRequest("keepalive@openssh.com", true, nil); err != nil {
		t.Fatal("other user disconnected")
	}
}

func TestConnectHerdr(t *testing.T) {
	ws, agent, tid, user := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	public, _ := url.Parse("https://connect.example.org")
	connect := "/connect?workspace=" + ws.String()
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/oauth2/tokens":
			if r.FormValue("code_verifier") == "" || r.FormValue("code") != "test-code" {
				t.Error("missing PKCE exchange")
			}
			fmt.Fprint(w, `{"access_token":"sample","token_type":"bearer","expires_in":3600}`)
		case "/api/v2/users/me":
			fmt.Fprintf(w, `{"id":"%s","username":"alice"}`, user)
		case "/api/v2/workspaces/" + ws.String():
			work := codersdk.Workspace{ID: ws, TemplateID: tid, Name: "demo", OwnerName: "bob"}
			work.LatestBuild.Status = "running"
			work.LatestBuild.Resources = []codersdk.WorkspaceResource{{Agents: []codersdk.WorkspaceAgent{{ID: agent, Name: "main", Status: "connected", Apps: []codersdk.WorkspaceApp{{External: true, Slug: "connect-herdr", URL: public.String() + connect}}}}}}
			_ = json.NewEncoder(w).Encode(work)
		case "/api/v2/authcheck":
			fmt.Fprint(w, `{"ssh":true,"update":false}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	defer api.Close()
	coder, _ := url.Parse(api.URL)
	p := &portal{public: public, coder: coder, registry: testRegistry(t), sessions: map[string]session{}, templateID: tid,
		oauth:  oauth2.Config{Endpoint: oauth2.Endpoint{AuthURL: api.URL + "/oauth2/authorize", TokenURL: api.URL + "/oauth2/tokens"}, ClientID: "example"},
		verify: func(_ context.Context, who identity) bool { return who.workspace == ws && who.user == user }}
	var cookie *http.Cookie
	req := func(path string, form url.Values, want int) *httptest.ResponseRecorder {
		method := "GET"
		if form != nil {
			method = "POST"
		}
		r := httptest.NewRequest(method, public.String()+path, strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Origin", public.String())
		if cookie != nil {
			r.AddCookie(cookie)
		}
		res := httptest.NewRecorder()
		p.ServeHTTP(res, r)
		if res.Code != want {
			t.Fatalf("%s got %d, expected %d", path, res.Code, want)
		}
		if cookies := res.Result().Cookies(); len(cookies) > 0 {
			cookie = cookies[0]
			if !cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode {
				t.Fatal("unsafe session cookie")
			}
		}
		return res
	}
	req("/devices", nil, 403)
	req(connect, nil, 302)
	req("/callback?code=test-code&state=other", nil, 403)
	res := req(connect, nil, 302)
	auth, _ := url.Parse(res.Header().Get("Location"))
	if auth.Query().Get("code_challenge_method") != "S256" {
		t.Fatal("missing S256")
	}
	req("/callback?code=test-code&state="+auth.Query().Get("state"), nil, 303)
	html := req("/devices", nil, 200).Body.String()
	for _, field := range []string{"w-" + ws.String() + ".ssh.example.org", "alice", "bob/demo", "Port", "SHA256:"} {
		if !strings.Contains(html, field) {
			t.Errorf("missing setup detail %s", field)
		}
	}
	req("/devices", url.Values{"csrf": {"invalid"}}, 403)
	sess := p.sessions[cookie.Value]
	key := signer(t).PublicKey()
	req("/devices", url.Values{"csrf": {sess.csrf}, "public": {string(ssh.MarshalAuthorizedKey(key))}}, 303)
	if !strings.Contains(stdhtml.UnescapeString(req("/devices", nil, 200).Body.String()), ssh.FingerprintSHA256(key)) {
		t.Fatal("device not listed")
	}
	for id := range p.registry.endpoints[ws].devices {
		req("/devices", url.Values{"csrf": {sess.csrf}, "remove": {id.String()}}, 303)
	}
	if len(p.registry.endpoints) != 0 {
		t.Fatal("port still assigned")
	}
}
