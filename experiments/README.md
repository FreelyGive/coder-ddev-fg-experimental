# Experimental Freeform development

This fork develops optional Freeform capabilities for multiple coding agents, browser and terminal interfaces, and Drupal worktrees with independent runtime data. The Canvas migration template is a downstream consumer. General improvements should remain independently reviewable for contribution to [ddev/coder-ddev](https://github.com/ddev/coder-ddev).

## Current state

The initial baseline is upstream commit `7d46ecb33182e29990b62e415cd6410f9a449b8b`. Canvas Migration now consumes the canonical Freeform Terraform source with a migration-specific extension and shared modules. Deterministic packaging records the exact source content for the workbench. Optional CloudCLI passed an existing-workspace smoke trial; agent control and later restart persistence still need testing. Agent selection, Herdr and worktree helpers remain planned. Track evidence and upstream links in [TRACKER.md](TRACKER.md).

The fork includes `freeform`, `drupal-core`, `drupal-contrib` and `canvas-migration`. Migration behavior was imported from the workbench's existing v9 package; unfinished Source-destination work stays separate. See [Canvas maintenance](../canvas-migration/MAINTAINERS.md) for provenance, synchronization and packaging.

## Repository and branches

- `origin`: `https://github.com/FreelyGive/coder-ddev-fg-experimental.git`.
- `upstream`: `https://github.com/ddev/coder-ddev.git`.
- `main`: follows upstream; remains the default branch initially.
- `fg-experimental`: long-lived integration branch for reviewed experiments and fork-specific tracking.
- Feature branches: follow the owning repository's naming instructions in [AGENTS.md](../AGENTS.md). Start upstream contributions from a freshly fetched `upstream/main`; base dependent FG-only work on `fg-experimental` and record that dependency.

Use separate worktrees or checkouts for concurrent tasks. Keep fork-specific documentation and deployment choices out of upstream feature PRs. Once upstream accepts a change, integrate the upstream result and retire any equivalent local patch after checking for conflicts.

## Preparing upstream contributions

Keep one feature branch per contribution until upstream merges it. Merge the feature branch into `fg-experimental` for combined testing, while keeping its own history based on upstream and free of Canvas-specific changes. Put the proposal Markdown under [`proposals/`](proposals/README.md) on `fg-experimental`, not on the feature branch. There is no need to open a PR or maintain a second copy as a patch file during local testing.

1. Refresh `upstream/main` and create the feature in a separate worktree using the branch naming convention above. Record the full upstream base commit in its proposal.
2. Implement and validate the feature on plain Freeform. Commit its source, tests and user documentation on the feature branch. Keep deployment assignments, proposal tracking and Canvas integration on the FG side.
3. Merge that branch into `fg-experimental` without squashing, then test the combined result. If equivalent code already exists from an earlier combined commit, reconcile it during the merge without duplicating it or rewriting published history.
4. Make feature fixes on the feature branch first and merge them into `fg-experimental`. Never merge `fg-experimental` back into an upstream feature branch. Add Canvas-specific adjustments separately on the integration branch.
5. Update the proposal with the feature commit, integration commit, exact test evidence, remaining checks and dependencies. A trial of an earlier combined version is useful evidence but does not prove that the extracted branch passed the same runtime checks.
6. When ready, follow the upstream contribution guidance, including discussion before a substantial feature. The user pushes the feature branch. Open the upstream PR from that branch and use the proposal's PR description. Record the real link; until then, mark it as not opened.
7. After upstream merges, sync the clean `main` and integrate upstream into `fg-experimental`. Upstream may squash or edit the contribution, so check the resulting behavior and diff rather than relying only on commit ancestry. Keep the feature branch until acceptance is verified; retire it only with the user's agreement.

For example, review the CloudCLI contribution independently with:

```bash
git diff 7d46ecb33182e29990b62e415cd6410f9a449b8b...20261201_jamesabrahams_optional_cloudcli
```

The recorded base keeps that review reproducible. Before submission, also compare against freshly fetched `upstream/main` and reconcile upstream changes on the feature branch. Dependent features must name their prerequisite branches and intended submission order; do not silently include unrelated work.

Only generate a patch when someone requests one. The branch is the authoritative contribution; a separately maintained patch would drift. A local Git merge does not publish a Coder version, change the workbench's pinned package or restart a workspace.

The user performs authentication and remote Git pushes. Commit only when requested. Shared files contain no account assignments, deployment credentials, Terraform state or runtime data. Record task-specific Coder assignments in ignored local configuration and verify the target before remote operations.

## Template dependency design

The dependency is shared source code, packaged with a content digest and, for committed builds, a source revision:

```text
Upstream DDEV Freeform
    -> FG shared Freeform modules and assets
        -> FG experimental Freeform template
        -> Canvas migration template plus migration-specific setup
            -> Workbench's verified, pinned template package
```

`freeform/template.tf` is canonical and is synchronized unchanged into Canvas Migration. A native Terraform override file specializes project settings and startup hooks while retaining the existing root resource addresses. Shared modules continue to provide Docker and agent behavior. Changing a deployed Coder template name does not establish inheritance. Canonical shared files are synchronized through `make sync-shared`, never edited in vendored directories.

Record the FG source commit, module versions, image version or digest, packaged archive checksum and successful test evidence for each migration release. A migration release must not silently follow the moving integration branch. Keep the current migration release selected until the replacement passes end-to-end validation.

Before moving existing Terraform resources into modules, inspect their addresses and plan a state-compatible transition. Test in a new disposable workspace first; preserve existing home directories, database volumes and workspace identities during any later upgrade trial.

## Validation and publication

Use the checks required by the owning repository for the files changed. Template changes require formatting, `make validate`, `make test-templates`, relevant shell checks and a real Coder workspace trial. Documentation changes require the applicable documentation checks. Record results rather than treating Terraform validation as proof of runtime behavior.

For each runtime trial, record the source revision, template version, image, enabled options and observed outcome. Check initial startup, browser or SSH reconnect, workspace stop/start, and persistence of project data. Agent authentication is completed by the user. An interface reconnect and a workspace restart are different tests.

Review inherited CI and publishing workflows before enabling them for fork releases. Use a distinct experimental Coder template identity and an inactive test version before promotion. Local source, a Git branch, an uploaded template version and a deployed workspace are separate states; report each accurately.

After testing, inventory the created workspaces and their data. Present the exact cleanup list for the user's retention or deletion decision. A merge does not authorize resource deletion.

## Tracking work

Use the stable IDs in [TRACKER.md](TRACKER.md) until GitHub issues exist. Add the real issue and PR links when published; never substitute a planned issue for an existing one. Each entry should identify its feature branch, tested revision, evidence, upstream disposition and consuming migration release where applicable.

Suggested issue labels are `agent-support`, `interface`, `worktrees`, `database`, `migration-dependency`, and `upstream-candidate`. These are proposed labels, not repository settings applied by this setup.
