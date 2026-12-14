package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"

	"github.com/coder/coder/v2/codersdk"
	"github.com/google/uuid"
)

// A denied agent request must not fall back to the CLI. Check the grant
// again on the next connection, even for an unchanged workspace ID.
func TestSDKDenialAndRevocation(t *testing.T) {
	ws, agent := uuid.New(), uuid.New()
	var reads, dials atomic.Int32
	api := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get(codersdk.SessionTokenHeader) != "test-only" {
			t.Error("expected a scoped SDK read")
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v2/workspaces/" + ws.String():
			if r.URL.Query().Get("include_related") != "latest_build.job,latest_build.resources.agents" {
				t.Error("unexpected data request")
			}
			if reads.Add(1) == 1 {
				fmt.Fprintf(w, `{"id":"%s","latest_build":{"status":"running","resources":[{"agents":[{"id":"%s","name":"main","status":"connected"}]}]}}`, ws, agent)
				return
			}
		case "/api/v2/workspaceagents/" + agent.String() + "/connection":
			dials.Add(1)
		default:
			t.Error("unexpected endpoint")
		}
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, `{"message":"permission denied"}`)
	}))
	defer api.Close()
	u, err := url.Parse(api.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := codersdk.New(u, codersdk.WithSessionToken("test-only"))
	client.HTTPClient = api.Client()
	run := coderBridge(client, ws)
	for range 2 {
		if err := run(t.Context(), nil); err == nil {
			t.Fatal("denied connection succeeded")
		}
	}
	if reads.Load() != 2 || dials.Load() != 1 {
		t.Fatalf("reads %d, dials %d", reads.Load(), dials.Load())
	}
}
