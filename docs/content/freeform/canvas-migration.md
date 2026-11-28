# Experimental Canvas Migration

The FG fork's Canvas Migration template extends Freeform with Drupal CMS, Canvas, Storybook and migration-agent setup. It uses the existing Coder template name `canvas-migration`. General FG development uses the separate `freeform-fg-experimental` template; publishing either does not update the upstream `freeform` template.

The CloudCLI candidate passed a user-selected existing-workspace smoke trial. It remains inactive globally; wider agent-control and persistence checks are required before promotion. See the [CloudCLI trial](cloudcli.md) for evidence and limits.

## What is shared

Freeform's Terraform source, Docker startup, routing, SSH setup and agent modules are shared. The migration extension fixes one project name per workspace, runs the migration installer before starting agents and adds Storybook, setup-log and Migration Agent buttons. Generic Freeform continues to support multiple projects and manual project setup.

The migration version retains existing resource addresses and persistent paths. This avoids introducing a Terraform state move merely to share source. It does not remove the need to review a real upgrade plan and test data persistence.

## Build and delivery

From the fork repository root, `make sync-shared` refreshes the migration template's copy of the canonical Freeform base. `make validate` and `make test-templates` cover both templates. `scripts/package-template.py` builds a self-contained archive with provenance and checksums, excluding runtime state and local credentials.

The migration workbench imports that archive, adds its pinned optional audit skill, then verifies the assembled package before upload. Git publication, Coder upload, version promotion and selection in an installed workbench are separate steps. Existing workspaces keep their identity and are not upgraded by publishing source.

The migration agent is still Claude. The shared base includes an optional [CloudCLI browser interface](cloudcli.md), disabled by default. Enable it in the migration workspace to trial session discovery. Additional coding agents, Herdr and database/worktree helpers remain separate experiments.
