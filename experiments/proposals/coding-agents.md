# Optional Codex and conditional Claude settings

## Contribution record

- Feature branch: `20261201_jamesabrahams_coding_agents`.
- Upstream base: `7d46ecb33182e29990b62e415cd6410f9a449b8b`.
- Feature commit: `d3fe62c` (local; user pushes).
- Integration target: `fg-experimental`, with the existing Canvas Migration template consuming the tested source.
- Dependencies: upstream Freeform only; CloudCLI and Canvas-specific changes are excluded from the feature branch.
- Upstream issue/discussion and PR: not opened.
- Proposed title: `feat(freeform): add optional Codex and conditional Claude settings`.
- Scope decision: Claude and Codex only. OpenCode, Gemini CLI and Antigravity are deferred. The dashboard continues using Claude exclusively.

## Implementation and evidence

The new multi-select defaults to Claude, preserving access to existing saved Claude settings. Selecting Codex adds the registry module and a terminal launcher with an optional saved-session picker. All Claude settings appear together only when Claude is selected. Permission and capacity values only take effect for the enabled mode. Saved parameter names and types remain unchanged. Other templates retain the shared modules' previous visibility defaults.

Codex uses registry module `5.5.0`, CLI `0.172.0`, and `manage_config = false`. It does not inject credentials, change user configuration or launch an automated task. CloudCLI remains independently optional and defaults off. No AgentAPI integration is added.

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
- Keep shared-module defaults compatible for Drupal Core and Contrib and vendor changes through the existing synchronization targets.

## Manual Testing Instructions

Create a fresh Freeform workspace and check no-agent, Claude-only, Codex-only and mixed selections. Verify conditional fields in the real Coder form and upgrade compatibility with saved Claude remote-control and runner settings. Wait for Codex installation, complete login and trust yourself, and check a project/MCP interaction. Test restart persistence and deselection while no agents are working. A session picker resumes saved history; it does not attach to an existing terminal process.

## Automated Testing Overview

All 56 standalone template mock tests pass, including new checks for no integrations, Codex-only, mixed agents retaining Claude flags, stopped workspaces and the legacy Claude default. Formatting, template validation, strict documentation build, Markdown lint and documented-parameter checks pass. Mock tests do not establish browser visibility or authenticated runtime behavior.

## Release/Deployment Notes

The selection defaults to Claude. Existing parameter names/types are retained; changing selections requires a workspace restart. Deselecting Codex removes the app and installation pipeline but retains saved data and binaries. Models, authentication and MCP configuration remain user-managed. This contribution does not change downstream migration dispatch or add OpenCode, Gemini CLI, Antigravity or AgentAPI.

Developed with assistance from [Codex](https://openai.com/codex/).
