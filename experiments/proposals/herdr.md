# EXP-05 Freeform orchestration with Herdr

**Paused on 2026-12-14.** The priority is to explore workspace creation and agent coordination directly in Coder. Keep Herdr optional and revisit the interface after that workflow is understood. Gateway deployment and phone testing are on hold.

## Contribution record

- Feature branch `20261212_jamesabrahams_freeform_herdr` from `upstream/main` at `9b29af9c52e789f1918897b86abbe3cd0fce453b`.
- Local controller under `scripts/freeform-herdr/` and optional runtime switches under `freeform/`. The runtime changes are also in the experimental checkout for packaging. Local feature snapshot only. No merge, Git push, issue or PR at the time of the pause. No Canvas changes or promotion.
- Controller SHA-256 `5651d66d72f988c19feb34b39f053684b3bcb76b07f873d0ad496e3c4876b8ed`. Launcher SHA-256 `0f51623852588f8f09cd32069f97ead6d41c6ff35601388bb146cd3ab56379bc`.
- Reference design from [Ivan's orchestrator](https://ivanboring.github.io/marcus-drupal-dev-setup/orchestrator.html). The dashboard provided the pinned CLI create, parameter quoting and identity check patterns. No dashboard runtime dependency.

## Restoring the integration changes

The feature checkout includes the controller, gateway, Terraform files, tests and Freeform guide. Its companion patch at `scripts/freeform-herdr/fg-experimental.patch` preserves just the EXP-05 packaging, guide and tracker edits for `fg-experimental` at `c06582830e14d6918824d05318bf4f2dc9eb258a`. These files belong to the combined checkout. Skip the patch if those changes are already present. To rebuild the integration changes on that base, copy the three Herdr files under `freeform/`, the `scripts/freeform-herdr/` directory and this proposal from the feature commit. Keep the integration version of the Freeform guide and use `git apply --check scripts/freeform-herdr/fg-experimental.patch` followed by `git apply scripts/freeform-herdr/fg-experimental.patch` to insert the Herdr section and apply the other edits. Keep the patch and proposal out of any upstream PR.

## Evidence from 2026-12-12

Used existing Freeform Experimental 0.1.1, Coder client 2.38.3, server 2.39.5 and DDEV 1.25.6. Created one private workspace through the helper with two reserved sites. The first attempt exposed the CLI's comma parsing. Quoting the entire parameter as a CSV field fixed it. All seven apps reported owner access. Both app URLs returned HTTP 303 anonymously. Both internal DDEV routes returned distinct test pages.

After a stop and controller restart, both projects persisted but DDEV reported them stopped. Starting each site restored both pages. The final worker SSH command with a TTY and Claude's version flag returned 2.1.330 in both projects. No paid agent task ran. The ignored branch inventory records the retained test workspace. Review retention with the operator before deletion.

The MCP client negotiated one tool, listed approved projects and observed refusals for another workspace, an unregistered project and creation above the cap. The current supervised trial uses an Owner login. Those refusals establish local policy behaviour only. The workspace started its own Git SSH agent. Treat every project on that host and its credentials as accessible to the worker.

Sixteen offline tests passed. The strict docs build, Markdown lint and parameter checks passed. Herdr responses were simulated. The launcher refused to run outside Herdr. Still to verify are the actual restricted Claude tool list, two-way worker conversation, parallel tasks, login and approval screens, reconnection and a second account's positive and negative sharing tests. No authenticated browser check or plain upstream runtime trial yet.

## Freeform two-runtime trial on 2026-12-12

The new trial uses two independent switches, `enable_herdr_tui` and `enable_herdr_core`, both off by default. It leaves the Claude Remote launcher alone. TUI uses registry module 1.0.0 with a verified TUI 0.9.5 download. Core 0.1.23 starts independently. The Freeform package adds the two Herdr files and updated provenance to 0.1.1. The migration package excludes them.

The namespaced 0.2.0 prerelease imported inactive. The default stayed at 0.1.1. The ignored resource inventory records the exact trial workspace and version. Source tree SHA-256 `0d82b8ac628777c9acbf37a92abc3c9bf33aa24f1d6cb986003747ec152b5b6e`. Archive SHA-256 `80ed571d0030a2830e0c9cb4363b3fd92b3368365aac8f88064989d9cc6b0ed4`.

Passed 55 feature and 87 integration Terraform tests, package checks and installer ShellCheck. In a fresh workspace both commands resolved on PATH. The registry module started the TUI in its own tmux session. Core answered a local terminal list request through `hc connect` and ran a one-line terminal command. These checks used the workspace shell. Interactive TUI use and real desktop and phone connections remain unverified.

## Desktop and gateway checks on 2026-12-12

The workspace has no standalone sshd or published SSH port. The Mac uses a named OpenSSH alias with a pinned host key, agent forwarding off and Coder autostart disabled. The Coder proxy transports SSH to the workspace agent. The Mac's Herdr Core registered this alias and a remote command returned the expected workspace UUID. The visual Desktop interface and reconnection across a rebuild remain unverified.

The feature checkout's `scripts/freeform-herdr/gateway` contains a separate Go prototype. It accepts a device public key on loopback, selects one workspace by UUID and runs a fixed Core connect command. The gateway is outside the template. Two different tests passed.

1. A real isolated Core 0.1.23 client used the gateway with a test adapter backed by the existing Coder SSH alias. It verified the remote workspace UUID. The check used temporary SSH keys and pinned the gateway host key.
2. The operator ran the one-shot SDK check with a five-minute grant restricted to `workspace:read` and `workspace:ssh` for that UUID. The gateway fetched only the latest build job and agents, used `DialAgent` and `SSHClient` from Coder 2.39.5 and verified a Core terminal list response. The CLI issued the grant. The connection used the SDK independently of the Mac's SSH configuration. The CLI 2.38.3 version warning did not prevent this check.

Go tests covered replacement workspaces, stopped builds, unavailable or ambiguous agents, rejected device keys and logins, blocked shell, PTY and forwarding requests, binary streams and simulated Coder denial and revocation. Race detection, vet and module verification passed. The live grant test covered one permitted workspace. Cross-account denials and revocation during a live session remain open. Core grants terminal and file access as the workspace user even when the gateway rejects ordinary shell requests.

## Local and browser access

Test the existing TUI controller first. [Herdr's machine profiles](https://herdr.dev/tui/docs/connecting-machines/) let a Mac keep local agents alongside remote sessions in one window. A worker that needs to keep running after the Mac disconnects should run under a session manager in the Coder workspace. The current prototype opens SSH in a local pane. Verify remote ownership by disconnecting the Mac and reattaching to the same worker. Keep the controller's grants separate from the human operator's local sessions.

[Ovis](https://github.com/ovis-sh/ovis/blob/main/docs/guide.md) is deferred. The operator selected the TUI terminal and the official Core clients.

## Mobile access decision

The [official Herdr mobile app](https://herdr.dev/mobile) connects over SSH to [herdr-core](https://herdr.dev/core). It cannot see sessions created by Herdr TUI, which the current controller uses. The [community Coder Registry module](https://registry.coder.com/modules/gojnimer6553/herdr) starts Herdr TUI. Its optional [Mobile Relay](https://github.com/0cv/herdr-mobile-relay) is a separate third-party web client. Installing both runtimes on one machine does not share their terminals.

### Connect Herdr candidate on 2026-12-12

The gateway installer and runbook are in the feature branch under `scripts/freeform-herdr/gateway`. Install once per deployment for a single trusted Freeform template. Users open the external **Connect Herdr** app, authenticate independently with Coder and get the workspace address, their Coder username, the allocated SSH port and a host fingerprint. The page accepts only a phone's public key. Users manage their own device grants. The Mac is outside this path.

A wildcard DNS suffix directs workspace names to the gateway. Every active workspace gets a dedicated port because SSH does not send the requested hostname. The host key derives from the workspace UUID and a protected gateway seed. The gateway uses the SDK to connect to the current agent, checks the workspace and SSH permission on a timer, and ends access on revocation or expiry. Users in one workspace share Core terminals and filesystem access.

**Security difference from the single-workspace trial.** Coder OAuth grants user read and workspace read and SSH scopes across resources the user can access. The gateway enforces the workspace binding in application code. Its OAuth credential can have broader reach than the single-workspace API token used in the earlier test. Review that trade-off before deployment and use a restricted Coder member for tests.

Terraform validation passed with 29 feature and 49 integration Freeform tests. The packaging tests, Go race detector, vet, dependency verification and installer ShellCheck passed. Local tests used simulated OAuth and Coder responses with real SSH clients. They covered different logins on the same workspace, another workspace, incorrect keys, cross-user removal, live disconnection, denied permissions and expiry controls. The Linux x86-64 executable started as an unprivileged user inside an isolated container. The installer has not run on a systemd server.

The test deployment returned HTTP 404 for OAuth discovery. The administrator must verify or enable Coder OAuth, register the confidential client and configure HTTPS, wildcard SSH DNS and a dedicated TCP range. The default portal variable remains empty. No new version was activated or uploaded. Verify the native app's key setup and actual SSH handshake, then test two real users and access removal with the Mac offline.

Local candidate SHA-256 values are `f1729cee73efcd3cbc52a2b9694b7687e5d3e8505917627fd9d2a884c6320281` for the Freeform archive and `876863f38e98ee7bd6b5e4e364489e6f82d40a3e3a409a7a0e5fb5d599de1108` for the Linux installer.

Separately check Claude Remote Control of the coordinator. The template's existing launcher is unchanged.

## Draft upstream PR description

### Short Summary (TL;DR)

Add an optional local example for coordinating Freeform workers with Herdr. A controller creates a workspace, reserves private app names and creates DDEV projects on demand. It opens a separate local Herdr pane for each worker over Coder SSH. No template installation or default change is required.

### Why

Developers running multiple sites need a way to give each agent a known project and follow progress without sharing their whole terminal session. A dedicated Coder member can own the workers. The operator can grant access to selected existing environments. The controller tracks exact IDs and checks private routes before connecting.

### How to review

Follow the feature branch's `scripts/freeform-herdr/README.md`. Check that an unrelated workspace, a replacement with the same name, a missing private route and a blocked agent are refused. Verify two workers return distinct project paths, a human can handle sign-in and no prompt reaches an ordinary shell. Check that the operator can revoke access and that the sites survive a restart.
