# Optional CloudCLI in Freeform

## Contribution record

- Experiment: [EXP-03](../TRACKER.md#exp-03-cloudcli-browser-interface-trial).
- Feature branch: `20261201_jamesabrahams_optional_cloudcli`.
- Upstream base: `7d46ecb33182e29990b62e415cd6410f9a449b8b`, refreshed from `upstream/main` on 2026-12-01.
- Feature commit: `59f26827a7f9a1662d71e85e98b47f790e06206f` (local, not pushed).
- Integration branch: `fg-experimental`; merge commit `88217c3d88c7fd577a1fa46bb4137b2914998e0f` (local, not pushed).
- Source of the extraction: `ba2320566deea20e8e5ecad7c84d26d95b82b86c` on `20261128_jamesabrahams_shared_freeform`.
- Dependencies: upstream Freeform only. The shared-base refactor, Canvas template, packaging changes and memory-unit correction are excluded.
- Upstream issue/discussion: not opened. Discuss the proposed feature with maintainers before submission, as requested by the upstream PR template.
- Upstream PR: not opened. Local preparation only; the user performs remote Git pushes.
- Proposed title: `feat(freeform): add optional CloudCLI browser interface`.

## Evidence and remaining work

Local validation of the extracted branch passed on 2026-12-01: Terraform 1.9.8 formatting, `make validate` for all three templates and `ci-lock`, and `make test-templates` with 53 passing tests (14 Drupal Core, 14 Drupal Contrib, 25 Freeform). The strict Zensical build, Markdown lint and documented-parameter checks also passed. The scope is three files: Freeform Terraform, its mock tests and its workspace-creation documentation. The extracted CloudCLI parameter and module blocks exactly match the previously trialled combined source.

Integration validation also passed on 2026-12-01: all four templates and `ci-lock` validate, and all 64 mock tests pass (14 Drupal Core, 14 Drupal Contrib, 26 Freeform, 10 Canvas Migration). The merge retains the exact runtime and test tree from `ba2320566deea20e8e5ecad7c84d26d95b82b86c`; only user documentation changes in the merge commit. The final integration documentation also passes its strict build, lint and parameter checks. No new template version was published and no workspace was restarted.

The earlier combined implementation passed an existing migration-workspace smoke trial on 2026-11-28. CloudCLI 1.35.0 returned a healthy response, indexed seven Claude session files with zero failures, and the user confirmed first-use login and UI access. That trial used the FG Canvas derivative, not a new workspace built from this extracted upstream branch. See [the retained trial evidence](../TRACKER.md#cloudcli-trial-evidence-2026-11-28).

Before presenting the feature as runtime-validated on plain Freeform, test this branch in a fresh workspace, including disabled/enabled behavior, browser interaction and WebSockets, authenticated session access, stop/start persistence and disabling the option again. Agent control, Codex/OpenCode interaction and login persistence after a later restart remain unverified. Keep account-specific workspace assignments and backups in ignored local configuration.

## Draft upstream PR description

## Short Summary (TL;DR)

Add an optional CloudCLI browser app to Freeform so users can inspect agent sessions in the same workspace. The switch defaults off; enabling it adds the pinned registry module without changing existing Claude options.

## The Issue

Freeform users who work with coding agents need an optional browser interface for their workspace's sessions. CloudCLI provides another interface alongside the existing terminal, but should not add startup work or an app for users who leave it disabled.

## How This PR Solves The Issue

- Add a mutable `enable_cloudcli` switch, defaulting to `false`.
- Instantiate registry module `edd88-pixel/cloudcli` version `1.0.1` only for an enabled, started workspace, with CloudCLI pinned to `1.35.0`.
- Use `/home/coder` for project discovery and the module's owner-only subdomain app on loopback port `3001`, independently of DDEV project sharing.
- Document separate first-use CloudCLI account setup, agent installation/authentication, deployment prerequisites, logs and disabling the feature while retaining saved data.
- Extract the feature from an existing combined experiment at the user's request; keep Canvas-specific infrastructure and fork tracking out of this contribution.

## Manual Testing Instructions

1. Publish an inactive candidate built from this feature branch to a test Coder deployment with wildcard app URLs, TLS and WebSocket support. Use a fresh Freeform workspace and the normal Node.js 24 workspace image.
2. Leave CloudCLI disabled. Confirm normal workspace startup and the absence of the CloudCLI app and install/start scripts.
3. Enable CloudCLI and restart the test workspace. Wait for the app to become healthy, complete its first-use account setup yourself and check project discovery under `/home/coder`.
4. Authenticate a supported agent yourself and create a disposable session. Check history, browser reconnect and interactive approval handling. Check that project sharing does not change the app's owner-only access.
5. With agents idle, stop/start the workspace and check saved projects, session history and CloudCLI login. Do not equate saved session history with survival of an agent process.
6. Disable CloudCLI and restart. Confirm the app and its startup pipeline are absent and saved data remains on the home volume.

An earlier FG Canvas-based smoke trial confirmed health, Claude history indexing and user login/UI access. The extracted branch still needs the plain-Freeform runtime checks above; agent resume and later-restart authentication persistence are not yet verified.

## Automated Testing Overview

Three Terraform mock tests cover the disabled default, the enabled startup pipeline and absence of the module while the workspace is stopped. Terraform 1.9.8 formatting, `make validate` and all 53 template mock tests passed on the extracted branch, along with the strict documentation build, Markdown lint and documented-parameter checks. Mock tests do not verify runtime installation, authentication or browser behavior.

## Release/Deployment Notes

Existing workspaces retain the disabled default unless users explicitly enable the feature. Enabling or disabling it requires a workspace rebuild/restart, so wait for active agents to finish. CloudCLI requires Node.js 22 or newer and npm; the current image supplies Node.js 24. The deployment needs wildcard app URLs with TLS and WebSocket support. The module does not install or authenticate coding agents, and its own account setup is separate from Coder sign-in. Saved CloudCLI data stays under the persistent home directory when disabled.

Developed with assistance from [Codex](https://openai.com/codex/).
