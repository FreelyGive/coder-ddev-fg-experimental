# Optional Codex and conditional Claude settings

## Contribution record

- Feature branch: `20261201_jamesabrahams_coding_agents`.
- Upstream base: `7d46ecb33182e29990b62e415cd6410f9a449b8b`.
- Feature commit: `21d304f` (local; user pushes). Includes the earlier conditional-agent changes plus direct pairing, shared-home project registration and opt-in permission defaults.
- Integration target: `fg-experimental`, with the existing Canvas Migration template consuming the tested source.
- Dependencies: upstream Freeform only; CloudCLI and Canvas-specific changes are excluded from the feature branch.
- Upstream issue/discussion and PR: not opened.
- Proposed title: `feat(freeform): add optional Codex and conditional Claude settings`.
- Scope decision: Claude and Codex only. OpenCode, Gemini CLI and Antigravity are deferred. The dashboard continues using Claude exclusively.

## Implementation and evidence

The new multi-select defaults to Claude, preserving access to existing saved Claude settings. Selecting Codex adds the registry module and a terminal launcher with an optional saved-session picker. All Claude settings appear together only when Claude is selected. Permission and capacity values only take effect for the enabled mode. Saved parameter names and types remain unchanged. Other templates retain the shared modules' previous visibility defaults.

Codex uses registry module `5.5.0`, CLI `0.172.0`, and `manage_config = false`. It does not inject credentials or launch an automated task. Remote-control setup preserves other configuration and only adds folder trust when no explicit choice exists. CloudCLI remains independently optional and defaults off. No AgentAPI integration is added.

The Canvas extension always retains Claude and offers Codex as an additional agent. Its launcher opens the migration project. Its Codex installer does not pre-create that directory, avoiding a race with migration setup. The dashboard's launch code and progress hooks are unchanged.

Standalone validation passed on 2026-12-01: Terraform 1.9.8 formatting, all template configurations, 56 mock tests, strict documentation build, Markdown lint and documented-parameter checks. Integration commit `d82dd945069fe8127c9a396a49fc7c5219f5de2b` passes 71 combined template mock tests and is packaged as inactive Canvas candidate `migration-fg-v5-codex`. User sign-in and authenticated agent/MCP interaction remain separate acceptance checks; no credentials are copied from the host.

The deployed Coder 2.38.11 preview library has a [known chained-count limitation](https://github.com/coder/preview/blob/c0dfdeecbd89/preview_test.go#L153-L179). A second visibility layer silently omitted permission/capacity controls in the browser despite passing Terraform tests. The implementation therefore gates all Claude fields on agent selection, with no second conditional layer. The first fresh workspace also exposed a home-ownership race; ownership is now established before concurrent agent scripts start.

Live checks on 2026-12-01: the upstream-only `freeform-agents-v3` browser form correctly hides all Claude controls for Codex-only selection and reveals remote control, permission, runner and capacity controls for mixed selection. Codex CLI 0.172.0 installs successfully in fresh Freeform and Canvas trials; its script explicitly preserves user configuration. The combined FG candidate is `freeform-fg-agents-v4`, retaining default-off CloudCLI. Freeform passed a subsequent restart with Codex still available. The fresh Canvas v4 trial was stopped during Drupal setup when the shared host had nearly full 4 GiB swap and saturated CPU; the final v5 form passed, but a complete v5 startup trial requires adequate capacity. User login, authenticated model/MCP interaction, resume and authentication persistence are not yet verified. No paid task or existing migration was started or resumed.

## Draft upstream PR description

## Short Summary (TL;DR)

Allow Freeform users to select Claude Code, Codex CLI, both or neither, showing only the relevant agent settings while preserving existing Claude parameter names and types.

## How This PR Solves The Issue

- Default the new selector to Claude so existing workspace modes remain available on upgrade.
- Show Claude remote-control and runner switches only when selected, together with their settings.
- Install Codex using registry module `5.5.0` and CLI `0.172.0`, preserving user-managed configuration and authentication.
- Add an interactive terminal launcher and optional saved-session picker without AgentAPI or an automated prompt.
- Keep Claude, Codex and the Freeform terminal in `/home/coder`; provide a default-off Codex permission-bypass switch for terminal launches and workspace system defaults. Document client overrides and verify the desktop permission control in a new chat.
- Offer an opt-in remote control app with the workspace's SSH details, project folder and user-operated Remote Control pairing steps.
- Install the distribution bubblewrap package before Codex and report the sandbox probe result; document the separate host AppArmor prerequisite.
- Keep shared-module defaults compatible for Drupal Core and Contrib and vendor changes through the existing synchronization targets.

## Manual Testing Instructions

Create a fresh Freeform workspace and check no-agent, Claude-only, Codex-only and mixed selections. Verify conditional fields in the real Coder form and upgrade compatibility with saved Claude remote-control and runner settings. Wait for Codex installation, complete login and trust yourself, and check a project/MCP interaction. Test restart persistence and deselection while no agents are working. A session picker resumes saved history; it does not attach to an existing terminal process.

## Automated Testing Overview

All 62 standalone template mock tests pass, including checks for no integrations, Codex-only, opt-in remote control, mixed agents retaining Claude flags, stopped workspaces and the legacy Claude default. The combined experimental tree passes 79 mock tests, thirteen helper tests and two packaging tests. The standalone tree also runs the thirteen helper tests. Formatting, template validation, strict documentation build, Markdown lint and documented-parameter checks pass. Mock tests do not establish browser visibility or authenticated runtime behavior.

The user confirmed desktop SSH access to their Codex workspace. The exact prerequisite and sandbox-check scripts were exercised there without restarting the agent: bubblewrap installation is idempotent and the probe reports the outstanding network-namespace failure. Host AppArmor remediation and subsequent sandbox success remain unverified. Project-folder guidance distinguishes the desktop label and ordinary folder from a DDEV project. Automatic discovery of independently started CLI conversations remains unverified.

## Release/Deployment Notes

The selection defaults to Claude. Existing coding-agent parameter names/types are retained; changing selections requires a workspace restart. Deselecting Codex removes the app and installation pipeline but retains saved data and binaries. Models, authentication and MCP configuration remain user-managed. This contribution does not change downstream migration dispatch or add OpenCode, Gemini CLI, Antigravity or AgentAPI.

Developed with assistance from [Codex](https://openai.com/codex/).

## Host-side permission defaults follow-up

The default-off switch now manages `/etc/codex/config.toml` inside the workspace before Coder starts. It supplies `default_permissions = ":danger-full-access"` and `approval_policy = "never"` while enabled, removes only exact template-owned content while disabled or deselected, and preserves independent configuration. The CLI module still uses `manage_config = false`. Shell-helper tests cover repeat starts, removal, independent and modified configuration, and symlinks. Desktop inheritance still needs a fresh-chat runtime check; this is a default, not an enforced client policy.

## Direct pairing and project registration

The user confirmed that `codex remote-control start` followed by `codex remote-control pair` connects directly to their desktop client. Replace the old instructions-only setting with default-off `codex_remote_control`; upgrading does not silently enable service startup from an old setup-only selection. The module post-install hook starts remote control after login, and the Codex Pair terminal button starts it if needed and generates a fresh code on demand. Startup never generates pairing codes.

The helper registers the workspace name and agent directory through the running Codex daemon's experimental project API over its private Unix WebSocket. The Ubuntu `python3-websocket` dependency is installed only with remote control enabled. Existing same-root projects, names and explicit trust choices are retained. The API registration, root, trusted state and idempotent reuse were verified against Codex 0.172.0 in the user's test workspace without restarting the daemon or running an agent task. Desktop visibility remains a separate client check; failed project setup does not block pairing.
