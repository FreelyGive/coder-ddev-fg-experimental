# Optional Codex and conditional Claude settings

## Contribution record

- Feature branch: `20261201_jamesabrahams_coding_agents`.
- Upstream base: `7d46ecb33182e29990b62e415cd6410f9a449b8b`.
- Feature commit: `2c01932` (local; user pushes).
- Integration target: `fg-experimental`, with the existing Canvas Migration template consuming the tested source.
- Dependencies: upstream Freeform only; CloudCLI and Canvas-specific changes are excluded from the feature branch.
- Upstream issue/discussion and PR: not opened.
- Proposed title: `feat(freeform): add optional Codex and conditional Claude settings`.
- Scope decision: Claude and Codex only. OpenCode, Gemini CLI and Antigravity are deferred. The dashboard continues using Claude exclusively.

## Implementation and evidence

The new multi-select defaults to Claude, preserving access to existing saved Claude settings. Selecting Codex adds the registry module and a terminal launcher with an optional saved-session picker. Claude permission settings appear only with remote control enabled; runner capacity appears only with the runner enabled. Saved parameter names and types remain unchanged. Other templates retain the shared modules' previous visibility defaults.

Codex uses registry module `5.5.0`, CLI `0.172.0`, and `manage_config = false`. It does not inject credentials, change user configuration or launch an automated task. CloudCLI remains independently optional and defaults off. No AgentAPI integration is added.

The Canvas extension always retains Claude and offers Codex as an additional agent. Its launcher opens the migration project. Its Codex installer does not pre-create that directory, which would otherwise suppress migration installation. The dashboard's launch code and progress hooks are unchanged.

Standalone validation passed on 2026-12-01: Terraform 1.9.8 formatting, all template configurations, 55 mock tests, strict documentation build, Markdown lint and documented-parameter checks. Runtime trial results and the final integration revision will be recorded after testing. User sign-in and authenticated agent/MCP interaction remain separate acceptance checks; no credentials are copied from the host.

## Draft upstream PR description

## Short Summary (TL;DR)

Allow Freeform users to select Claude Code, Codex CLI, both or neither, showing only the relevant agent settings while preserving existing Claude parameter names and types.

## How This PR Solves The Issue

- Default the new selector to Claude so existing workspace modes remain available on upgrade.
- Show Claude remote-control and runner switches only when selected, and show their dependent settings only when enabled.
- Install Codex using registry module `5.5.0` and CLI `0.172.0`, preserving user-managed configuration and authentication.
- Add an interactive terminal launcher and optional saved-session picker without AgentAPI or an automated prompt.
- Keep shared-module defaults compatible for Drupal Core and Contrib and vendor changes through the existing synchronization targets.

## Manual Testing Instructions

Create a fresh Freeform workspace and check no-agent, Claude-only, Codex-only and mixed selections. Verify conditional fields in the real Coder form and upgrade compatibility with saved Claude remote-control and runner settings. Wait for Codex installation, complete login and trust yourself, and check a project/MCP interaction. Test restart persistence and deselection while no agents are working. A session picker resumes saved history; it does not attach to an existing terminal process.

## Automated Testing Overview

All 55 standalone template mock tests pass, including new checks for no integrations, Codex-only, mixed agents retaining Claude flags, stopped workspaces and the legacy Claude default. Formatting, template validation, strict documentation build, Markdown lint and documented-parameter checks pass. Mock tests do not establish browser visibility or authenticated runtime behavior.

## Release/Deployment Notes

The selection defaults to Claude. Existing parameter names/types are retained; changing selections requires a workspace restart. Deselecting Codex removes the app and installation pipeline but retains saved data and binaries. Models, authentication and MCP configuration remain user-managed. This contribution does not change downstream migration dispatch or add OpenCode, Gemini CLI, Antigravity or AgentAPI.

Developed with assistance from [Codex](https://openai.com/codex/).
