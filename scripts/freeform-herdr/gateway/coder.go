package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/coder/coder/v2/codersdk"
	"github.com/coder/coder/v2/codersdk/workspacesdk"
	"github.com/coder/coder/v2/codersdk/wsrelated"
	"github.com/google/uuid"
	"golang.org/x/crypto/ssh"
)

func agentID(ws codersdk.Workspace, expected uuid.UUID) (uuid.UUID, error) {
	if expected == uuid.Nil || ws.ID != expected || ws.LatestBuild.Status != codersdk.WorkspaceStatusRunning {
		return uuid.Nil, errors.New("workspace unavailable")
	}
	var id uuid.UUID
	for _, resource := range ws.LatestBuild.Resources {
		for _, agent := range resource.Agents {
			if agent.Name != "main" {
				continue
			}
			if id != uuid.Nil || agent.ID == uuid.Nil || agent.Status != codersdk.WorkspaceAgentConnected {
				return uuid.Nil, errors.New("main agent unavailable or ambiguous")
			}
			id = agent.ID
		}
	}
	if id == uuid.Nil {
		return uuid.Nil, errors.New("missing main agent")
	}
	return id, nil
}

// Recheck the workspace inside the remote process before carrying protocol bytes.
// id is parsed as a UUID before formatting. The device supplies no shell text.
func coreCommand(id uuid.UUID) string {
	return fmt.Sprintf(`test "$CODER_WORKSPACE_ID" = "%s" && exec "$HOME/.local/bin/herdr-core" connect`, id)
}

func coderBridge(client *codersdk.Client, id uuid.UUID, pinned ...uuid.UUID) bridge {
	return func(ctx context.Context, ch ssh.Channel) error {
		dial, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		ws, err := workspace(dial, client, id)
		if err != nil {
			return err
		}
		agent, err := agentID(ws, id)
		if err != nil {
			return err
		}
		if len(pinned) > 0 && pinned[0] != agent {
			return errors.New("workspace rebuilt")
		}
		tunnel, err := workspacesdk.New(client).DialAgent(dial, agent, nil)
		if err != nil {
			return err
		}
		defer tunnel.Close()
		remote, err := tunnel.SSHClient(dial)
		if err != nil {
			return err
		}
		defer remote.Close()
		stop := context.AfterFunc(ctx, func() { remote.Close() })
		defer stop()
		session, err := remote.NewSession()
		if err != nil {
			return err
		}
		defer session.Close()
		session.Stdin = ch
		session.Stdout = ch
		// Never mix diagnostics into the binary protocol or send SDK errors to a device.
		return session.Run(coreCommand(id))
	}
}

// Asking for the default response also requests the template. Fetch only
// the build job (status) and agents to avoid needing template read access.
func workspace(ctx context.Context, client *codersdk.Client, id uuid.UUID) (codersdk.Workspace, error) {
	return client.Workspace(ctx, id, codersdk.WorkspaceOptions{IncludeRelated: &wsrelated.Config{
		LatestBuild: &wsrelated.LatestBuild{Job: &wsrelated.Job{}, Resources: &wsrelated.Resources{Agents: &wsrelated.Agents{}}},
	}})
}
