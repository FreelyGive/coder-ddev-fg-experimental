package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/coder/coder/v2/codersdk"
	"github.com/google/uuid"
)

func TestTrialGrant(t *testing.T) {
	id, agent := uuid.New(), uuid.New()
	for _, tc := range []struct {
		name, answer string
		ok           bool
	}{
		{"allowed", `{"ssh":true,"update":false}`, true},
		{"ssh withdrawn", `{"ssh":false,"update":false}`, false},
		{"broad token", `{"ssh":true,"update":true}`, false},
		{"incomplete", `{"ssh":true}`, false},
		{"unavailable", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/api/v2/workspaces/" + id.String():
					fmt.Fprintf(w, `{"id":"%s","latest_build":{"status":"running","resources":[{"agents":[{"id":"%s","name":"main","status":"connected"}]}]}}`, id, agent)
				case "/api/v2/authcheck":
					var req codersdk.AuthorizationRequest
					if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
						t.Error(err)
					}
					for _, action := range []string{"ssh", "update"} {
						q := req.Checks[action]
						if q.Object.ResourceID != id.String() || q.Object.ResourceType != "workspace" || string(q.Action) != action {
							t.Error("wrong grant query")
						}
					}
					if tc.answer == "" {
						w.WriteHeader(http.StatusServiceUnavailable)
						return
					}
					fmt.Fprint(w, tc.answer)
				default:
					t.Error("unexpected request")
				}
			}))
			defer api.Close()
			u, _ := url.Parse(api.URL)
			c := codersdk.New(u)
			c.HTTPClient = api.Client()
			if grantValid(t.Context(), c, id, agent) != tc.ok {
				t.Fatal("grant result")
			}
			if grantValid(t.Context(), c, id, uuid.New()) {
				t.Fatal("rebuild accepted")
			}
		})
	}
}

func TestActiveRevocation(t *testing.T) {
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	go watchGrant(ctx, stop, time.Millisecond, func(context.Context) bool { return false })
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("trial did not stop")
	}
}
