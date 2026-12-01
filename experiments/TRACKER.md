# Freeform experiment tracker

EXP-01, EXP-03 and EXP-06 have a local implementation and candidate package; An existing-workspace CloudCLI smoke trial passed; agent control and login persistence across a later restart remain unverified. Other entries remain planned. No GitHub issues or upstream PRs have been created by this work. Replace pending fields with links and evidence as work progresses.

Upstream preparation on 2026-12-01: `fg-experimental` now includes the previously tested combined branch. CloudCLI has a separate upstream-based feature branch and [proposal write-up](proposals/cloudcli.md); the [coding-agent proposal](proposals/coding-agents.md) tracks the separate Claude/Codex feature. Keep proposal documents on the integration branch and feature branches until upstream acceptance. See the [contribution workflow](README.md#preparing-upstream-contributions).

Local evidence on 2026-11-28: all template configurations validate; 64 Terraform mock tests, seven migration installer tests, four session tests and two deterministic packaging tests pass. ShellCheck, Markdown lint and the strict documentation build pass. Work is on `20261128_jamesabrahams_shared_freeform`; the workbench consumer is on `codex/fg-freeform-base` with candidate `migration-fg-v3-cloudcli`. The assembled workbench/audit package validates and has been uploaded inactive for a selected existing-workspace trial. Keep the existing Coder template name `canvas-migration`.

| ID | Work item | Status | Depends on | Fork issue / PR | Upstream issue / PR |
| --- | --- | --- | --- | --- | --- |
| EXP-01 | Shared Freeform base and reproducible packaging | Local candidate | None | Pending | Pending |
| EXP-02 | Optional coding agents and conditional settings | Claude/Codex form and install verified | None; coordinate with EXP-01 | Pending | Pending |
| EXP-03 | CloudCLI browser interface trial | Runtime smoke passed; upstream branch extracted | No shared-base dependency; EXP-02 for wider agent matrix | [Proposal](proposals/cloudcli.md) | Not opened |
| EXP-04 | Drupal worktrees and database/file lifecycle | Planned | None | Pending | Pending |
| EXP-05 | Herdr terminal-session trial | Planned | EXP-02 and EXP-04 for full trial | Pending | Pending |
| EXP-06 | Migration template consumes pinned FG base | Local candidate | EXP-01 | Pending | Pending |

## EXP-01: Shared Freeform base and reproducible packaging

**Problem:** Separate templates copy Freeform infrastructure and startup behavior, making drift difficult to detect.

**Acceptance:** Identify and extract the common infrastructure, startup and optional-tool contracts without changing default Freeform behavior. Produce a self-contained template package with source provenance and checksums. Keep vendored assets synchronized through the existing build mechanism. Assess Terraform address changes before an existing-workspace upgrade.

**Validation:** Repository template checks, package consistency, a fresh workspace and an explicitly scoped persistence/upgrade trial. Record image and provider/module versions. No trial recorded yet.

**Upstream scope:** General reuse and extension points. FG release naming and downstream migration choices remain in the fork.

## EXP-02: Optional coding agents and IDE launchers

**Problem:** Current Freeform integration centers on Claude; users need Claude and Codex choices with a shorter, conditional settings form. OpenCode, Gemini CLI and Antigravity are deferred.

**Acceptance:** Select one or more CLI agents while preserving existing Claude configurations. Show settings only for selected agents, with runner-only settings conditional on the Claude mode. Use registry modules after verifying their interfaces and base-image prerequisites. Document installation, user authentication, project directory, instructions/skills, MCP setup and resume behavior for each integration. Do not assume Claude configuration or permission settings apply to other agents. Keep CloudCLI independent and default off. See the [design proposal](proposals/coding-agents.md).

**Validation:** Disabled options install or launch nothing for that option. Test each enabled option, mixed selections, restart behavior and a simple project/MCP interaction. Record unsupported capabilities explicitly. No trial recorded yet.

**Upstream scope:** Optional modules and generic launch/configuration hooks. Migration-specific prompts remain downstream.

## EXP-03: CloudCLI browser interface trial

**Problem:** Users want a clearer browser interface for coding agents, project files and terminal access.

**Acceptance:** Evaluate the self-hosted UI inside the Coder workspace as an optional app. Check the selected module's Node requirements, provider support, Coder subdomain/WebSocket routing, project discovery and authentication flow. Use a pinned release and owner-restricted access. Keep a working terminal route available.

**Local implementation:** Optional `enable_cloudcli` switch in the shared base, default off; registry module `1.0.1`, CloudCLI `1.35.0`, Node.js 24 image, owner-only subdomain app on loopback port 3001. Freeform and Canvas tests cover disabled, enabled and stopped states. The packaged candidate inherits the same base. Freeform `freeform-cloudcli-v2` and inactive Canvas `migration-fg-v3-cloudcli` have been uploaded. The latter preserves the deployment memory-unit fix and is under an existing-workspace trial. See the [trial instructions](../docs/content/freeform/cloudcli.md). Dashboard hooks are passed per run, so CloudCLI resume is not yet a verified substitute for the Migration Agent terminal.

**Validation:** The 2026-11-28 migration-workspace smoke trial below verified health, history indexing and user login/UI access. Still test launch and reconnect to Claude and Codex sessions where supported, approval prompts, MCP access and workspace stop/start. Record what persists and what requires resuming. Plain-Freeform runtime validation of the extracted branch is still required; see the [upstream proposal](proposals/cloudcli.md).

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

## CloudCLI trial evidence, 2026-11-28

Published `freeform-cloudcli-v2` to the separate FG Freeform template and uploaded `migration-fg-v3-cloudcli` inactive to the existing Canvas template. One user-selected existing migration workspace was upgraded; no new workspace was created and the global active migration version stayed unchanged. The branch-local inventory records its identity and recovery backup.

CloudCLI 1.35.0 runs with Node.js 24.22.3, passes its HTTP health check and reports initial synchronization of seven Claude session files with zero failures. The user confirmed first-use login and that the UI works. Migration setup reports ready. The site UUID, content count and Composer checksums match the pre-upgrade baseline; both Drupal-managed files are present. The whole public-files checksum changed during startup, so byte-for-byte preservation of that full tree is not claimed. A database export and project-configuration archive remain in the workspace's persistent home directory.

The live comparison also caught the deployment's memory-unit fix, which is now retained in the shared base and covered by tests. All 64 Terraform mock tests and the workbench package checks pass. Generic Freeform was uploaded but has no separate fresh-workspace runtime trial. CloudCLI-driven agent resume, migration progress hooks and authentication persistence across a subsequent restart still need testing. See the trial guide for Coder's non-blocking JSON-override preview warning.

## Codex trial evidence, 2026-12-01

The standalone contribution through `d3fe62c` is merged without squashing into `fg-experimental`. Integration commit `d82dd945069fe8127c9a396a49fc7c5219f5de2b` supplies the existing Canvas template's `migration-fg-v5-codex` package and the combined Freeform candidate `freeform-fg-agents-v4`. Both are inactive candidates. The workbench consumes that committed package; dashboard source and migration dispatch remain Claude-only. CloudCLI remains independently optional and defaults off. No upstream PR has been opened.

Validation: 56 standalone and 71 combined Terraform mock tests passed, with formatting, template validation and documentation checks. The browser form now reliably shows all Claude controls only when selected. The deployed preview library cannot render chained conditional counts, so the extra mode-dependent visibility layer was removed. Fresh Freeform and Canvas trials installed Codex CLI 0.172.0 without managing user configuration. The home-ownership race found during the first trial is fixed before concurrent agent scripts launch.

Authentication, model/MCP interaction, session resume and login persistence require user acceptance. The trial does not establish Codex compatibility with the dashboard's Claude hooks. Existing migration workspaces and globally active template versions are unchanged; exact trial identities and retention decisions are recorded in the ignored branch-local inventory.

The fresh Canvas trial was stopped during Drupal installation after observing almost-full 4 GiB swap and saturated CPU on the shared host. Its partial project is retained for review; full v5 startup needs a fresh trial with adequate capacity. The Freeform trial passed restart with Codex available. The final v5 Canvas form retains required Claude, optional Codex and default-off CloudCLI.
