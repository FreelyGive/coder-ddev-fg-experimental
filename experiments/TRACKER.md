# Freeform experiment tracker

All entries below are planned work. No GitHub issues, upstream PRs, runtime trials or releases have been created by this setup. Replace pending fields with links and evidence as work progresses.

| ID | Work item | Status | Depends on | Fork issue / PR | Upstream issue / PR |
| --- | --- | --- | --- | --- | --- |
| EXP-01 | Shared Freeform base and reproducible packaging | Planned | None | Pending | Pending |
| EXP-02 | Optional coding agents and IDE launchers | Planned | None; coordinate with EXP-01 | Pending | Pending |
| EXP-03 | CloudCLI browser interface trial | Planned | EXP-02 for agent matrix | Pending | Pending |
| EXP-04 | Drupal worktrees and database/file lifecycle | Planned | None | Pending | Pending |
| EXP-05 | Herdr terminal-session trial | Planned | EXP-02 and EXP-04 for full trial | Pending | Pending |
| EXP-06 | Migration template consumes pinned FG base | Planned | EXP-01; reconcile migration branch | Pending | Pending |

## EXP-01: Shared Freeform base and reproducible packaging

**Problem:** Separate templates copy Freeform infrastructure and startup behavior, making drift difficult to detect.

**Acceptance:** Identify and extract the common infrastructure, startup and optional-tool contracts without changing default Freeform behavior. Produce a self-contained template package with source provenance and checksums. Keep vendored assets synchronized through the existing build mechanism. Assess Terraform address changes before an existing-workspace upgrade.

**Validation:** Repository template checks, package consistency, a fresh workspace and an explicitly scoped persistence/upgrade trial. Record image and provider/module versions. No trial recorded yet.

**Upstream scope:** General reuse and extension points. FG release naming and downstream migration choices remain in the fork.

## EXP-02: Optional coding agents and IDE launchers

**Problem:** Current Freeform integration centers on Claude; users need Claude, Codex, OpenCode and Antigravity choices.

**Acceptance:** Independently select CLI agents and a preferred launcher while retaining the current default behavior. Treat Antigravity's IDE connection separately from CLI execution. Verify existing registry modules and base-image prerequisites before implementation. Document installation, user authentication, project directory, instructions/skills, MCP setup and resume behavior for each integration. Do not assume Claude configuration or permission settings apply to other agents.

**Validation:** Disabled options install or launch nothing for that option. Test each enabled option, mixed selections, restart behavior and a simple project/MCP interaction. Record unsupported capabilities explicitly. No trial recorded yet.

**Upstream scope:** Optional modules and generic launch/configuration hooks. Migration-specific prompts remain downstream.

## EXP-03: CloudCLI browser interface trial

**Problem:** Users want a clearer browser interface for coding agents, project files and terminal access.

**Acceptance:** Evaluate the self-hosted UI inside the Coder workspace as an optional app. Check the selected module's Node requirements, provider support, Coder subdomain/WebSocket routing, project discovery and authentication flow. Use a pinned release and owner-restricted access. Keep a working terminal route available.

**Validation:** Launch and reconnect to Claude, Codex and OpenCode sessions where supported; exercise approval prompts, MCP access and workspace stop/start. Record what persists and what requires resuming. Compare usability with the existing interface. No trial recorded yet.

**Upstream scope:** Optional interface integration if the trial demonstrates value; propose module fixes to the module's owning repository.

## EXP-04: Drupal worktrees and database/file lifecycle

**Problem:** Git worktrees separate source files but do not automatically isolate Drupal databases, uploaded files, service ports or Coder app registration.

**Acceptance:** Give each concurrent worktree a distinct DDEV project identity, database, writable files and working routes. Define creation from an explicit database/files baseline, refresh, restart, retention and cleanup. Inspect the image's installed DDEV version and supported snapshot/worktree behavior before adding helpers. Keep local overrides and data out of Git. Database refreshes are explicit replacement operations; merging Git branches never merges databases.

**Validation:** Run two worktrees concurrently; change content and upload a file in one and verify the other is unaffected. Verify both app URLs and auxiliary ports. Restart, refresh from a named baseline, and remove only the reviewed test resources while preserving the sibling. No trial recorded yet.

**Upstream scope:** Reusable DDEV/Freeform lifecycle and routing improvements; distinguish template changes from DDEV-core changes. Separate DDEV projects in one Coder workspace share host access and are not a security boundary.

## EXP-05: Herdr terminal-session trial

**Problem:** Developers need to manage several agent terminals and reconnect without losing track of their work.

**Acceptance:** Evaluate Herdr TUI as an optional workspace tool. Confirm the chosen release/module's session model, reproducible installation and startup behavior. Map panes to explicit project/worktree directories. Evaluate independently of CloudCLI before attempting combined session management. Mobile plugins are outside the initial trial.

**Validation:** Run supported agents in separate panes/worktrees, inspect idle/working/blocked states, disconnect/reconnect, and test Coder stop/start separately. Document whether sessions survive, can resume, or must restart. Verify project isolation through EXP-04. No trial recorded yet.

**Upstream scope:** Optional integration if it improves the workflow; session-manager fixes belong in their owning project.

## EXP-06: Migration template consumes pinned FG base

**Problem:** The migration template needs the tested FG capabilities while keeping its own Canvas, Storybook, installer and migration behavior reproducible.

**Acceptance:** Reconcile the existing migration source branch with the current upstream baseline. Consume the EXP-01 shared base at a reviewed FG revision. Preserve the workbench's archive/tree verification and existing installation selection behavior. Keep migration-specific instructions and readiness checks downstream. Record the exact source-to-package-to-template-version relationship and the previous usable release.

**Validation:** Package verification, a fresh migration workspace, installer readiness, Drupal/Canvas/Storybook access, selected-agent MCP access and an end-to-end migration smoke test. Separately verify restart and any proposed upgrade of existing workspaces. No trial recorded yet.

**Upstream scope:** Generic fixes can be submitted independently; the decision to consume an FG experimental release belongs to the migration project.

## Evidence to add when an experiment starts

- Feature branch and source commit.
- Fork issue/PR and upstream issue/PR, or an explicit decision to keep the change downstream.
- Dependency revisions, image identity and package checksum where applicable.
- Checks run, their results and material gaps.
- Tested template version and trial date; account-specific resource inventory stays in ignored local configuration.
- Integration decision, consuming release and cleanup/retention outcome.
