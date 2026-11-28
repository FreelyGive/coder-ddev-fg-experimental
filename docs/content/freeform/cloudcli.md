# CloudCLI trial in FG Freeform

Enable **Enable CloudCLI (experimental)** when creating a workspace from `freeform-fg-experimental`, or from an FG-based version of the existing `canvas-migration` template. The switch defaults off. This feature is in the FG fork; it is not deployed to upstream DDEV Freeform.

The integration pins the [CloudCLI registry module](https://registry.coder.com/modules/edd88-pixel/cloudcli) to `1.0.1` and the CloudCLI npm package to `1.35.0`. The workspace image supplies Node.js 24; the module requires Node.js 22 or newer and npm. No image rebuild is required by this change.

## Open the interface

Wait for the **CloudCLI** app to become healthy, then open it from the workspace page. Complete CloudCLI's first-use account setup yourself. Coder sign-in and CloudCLI sign-in are separate. Install and authenticate your chosen coding agent in the workspace if it is not already available; this module does neither.

The app uses loopback port `3001` and an owner-only Coder subdomain. The Coder deployment must have a working wildcard app URL with TLS and WebSocket support. Public Sharing for DDEV projects does not expose CloudCLI.

Project discovery covers `/home/coder`, including the migration project at `/home/coder/migration`. CloudCLI reads the agent's session history in this workspace; it does not aggregate agents from other Coder workspaces. See [CloudCLI session management](https://cloudcli.ai/docs/features/session-management).

## Migration session trial

1. Test in a fresh workspace using an explicitly selected candidate version. Keep existing migration workspaces on their current version until the trial passes.
2. Enable CloudCLI in that migration workspace. Enabling it only in the workbench's development workspace cannot show a different migration workspace's sessions.
3. Start a migration through the dashboard after its normal setup and Claude sign-in. In CloudCLI, find the migration project and check that the session history appears and updates.
4. Keep the existing **Migration Agent** terminal for replying to that running agent. A CloudCLI resume is not yet verified to attach to the dashboard's live tmux process. The dashboard supplies per-run `--settings` hooks and `MIGRATION_MILESTONES`; a separate resumed process may not retain those progress reports.
5. Check browser reconnect and approval prompts. Test stop/start only after the test agent is idle, then verify that project files, CloudCLI sign-in and session history persist. A saved history does not mean an agent process survived a workspace stop.

An existing-workspace smoke trial passed on 2026-11-28: CloudCLI reported seven indexed Claude sessions without failures, and the user confirmed login and UI access. Migration readiness and site identity/content checks passed after upgrade. Agent control, WebSocket interaction, login persistence across a later restart and dashboard tracking remain runtime acceptance checks. Other agents, including Codex and OpenCode, need separate installation and trials; the migration runner still uses Claude.

## Troubleshooting and rollback

CloudCLI stores its package, SQLite database, logs and process state under `~/.coder-modules/edd88-pixel/cloudcli` on the persistent home volume. Check `logs/install.log`, `logs/start.log` and `logs/cloudcli.log` there if the app does not become healthy. A port conflict makes startup fail; the module does not stop an unrelated process.

To disable the trial, turn off **Enable CloudCLI (experimental)** in workspace parameters and restart. Restart stops the workspace processes and the next start omits the app and its install/start scripts; it retains the saved data. Do not delete data or restart a workspace with active agents merely to change the interface.

## Candidate upgrade notes

`migration-fg-v3-cloudcli` includes the live deployment's Docker memory-unit correction: the template's GiB value is converted to MB for the Docker provider. The candidate is uploaded inactive; upgrading one selected workspace does not promote it for all users.

Coder 2.38.11's parameter preview warns that `release_override.tf.json` is skipped by its override parser. Terraform accepts the file and the build uses the image setting, but a future package should emit this override as HCL to avoid a misleading dynamic-parameter warning. The warning does not prevent changing the CloudCLI switch.

Existing-workspace changes preserve the project-name parameter and persistent storage addresses. Record a database export and baseline checks first. Use the workspace's **Change version** action to select the inactive candidate; a generic **Update** selects the deployment's active version instead. Then enable CloudCLI under **Settings → Parameters** and allow setup to finish after its restart. Preserve all other parameter values.
