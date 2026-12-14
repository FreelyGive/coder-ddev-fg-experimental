# Herdr Core over Coder SSH

For the self-service **Connect Herdr** button, see the [gateway installer and user guide](INSTALL.md). The tests below exercise the original single-workspace prototype separately.

This experiment checks two ways to reach the same Freeform workspace. Both need Core enabled and the workspace running. The TUI uses a separate server. The gateway lives outside Terraform and the template archive.

## Desktop

Use an explicit OpenSSH host alias that already reaches your workspace through Coder. Verify the workspace UUID before adding it. Herdr's [machine dialog](https://github.com/herdrdev/herdr-core/blob/master/docs/machines.md) accepts the same alias as OpenSSH. The equivalent CLI steps for an alias called `my-freeform` are below.

```bash
ssh -T my-freeform 'printenv CODER_WORKSPACE_ID'
hc machine add my-freeform --name freeform
hc exec --on freeform /usr/bin/printenv CODER_WORKSPACE_ID
```

If the host key changes after a rebuild, verify the workspace and key before updating the pin. Remove this machine with `hc machine rm freeform` if you added it for the trial. This leaves the workspace intact.

## Check the SDK path

The Go prototype listens only on a random IPv4 loopback port. It accepts a single device key for SSH user `herdr` and pins the target UUID when the process starts. For each connection it reads the current Coder build, finds the connected `main` agent and calls the [workspace SDK](https://pkg.go.dev/github.com/coder/coder/v2/codersdk/workspacesdk). Coder authorizes the tunnel. The remote command checks the workspace UUID again before starting the Core protocol. There is no CLI fallback or autostart.

Build with Go 1.26.10 or later. The dependency replacements match Coder v2.39.5's networking dependencies. Run these commands from this directory.

```bash
go test -race ./...
go vet ./...
go build -o ./gateway .
```

As the operator, sign in separately using a dedicated Coder member. Verify the deployment, workspace UUID and access. Set `CODER_URL` to your HTTPS origin and `WORKSPACE_ID` to that UUID. Run the whole pipeline in a private terminal. It issues a [five-minute workspace grant](https://coder.com/docs/reference/cli/tokens/create) directly into the process. Never run its first half alone or paste the token into chat.

```bash
set -o pipefail
coder --url "${CODER_URL:?}" tokens create --lifetime 5m \
    --scope workspace:read --scope workspace:ssh --allow "workspace:${WORKSPACE_ID:?}" |
    ./gateway -url "$CODER_URL" -workspace "$WORKSPACE_ID" -check
```

The check uses a one-time in-memory SSH key and pins the gateway host key. It requests `terminal.list`, discards the response contents after verifying the structure, then exits. PASS means the SDK reached Core. It does not verify a phone client.

For a local client test, replace `-check` with `-device /path/to/test-device.pub` and supply only a public key. Verify the displayed host fingerprint before connecting to the printed loopback port as `herdr`. Restarting changes the host key and port. The listener ends after ten minutes or Ctrl+C. The listener lifetime also bounds its connections. Token expiry or revocation can take effect on a subsequent connection. Stop the process immediately to cut off existing access. Programs started in Core may continue running.

## Test coverage and deployment limits

The default tests exercise SSH authentication, command restrictions, binary streams, workspace substitution, ambiguous or unavailable agents, and simulated access denial and revocation. An optional test uses an isolated local Core session and a temporary device key. It substitutes an existing SSH alias for the SDK and verifies the actual remote workspace ID. Run this separately from the SDK check.

```bash
TEST_HERDR_ALIAS=my-freeform TEST_WORKSPACE_ID="${WORKSPACE_ID:?}" go test -count=1 -run TestLiveCore -v .
```

The gateway accepts only the recognized Core connect requests, including the Linux probe from Core 0.1.23. It rejects shell, PTY, forwarding and file-transfer subsystems. **Core access still gives the device terminal and file access as the workspace user**, including credentials available there. Use a disposable workspace. A limited token protects the Coder API only.

The original single-device command stays on loopback. The separate `portal` subcommand runs the multi-user gateway. Use the installer guide for its permissions and network requirements. The mobile app handshake remains unverified.
