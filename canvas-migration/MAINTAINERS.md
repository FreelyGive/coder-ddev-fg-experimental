# Canvas Migration on FG Freeform

`freeform/template.tf` and `freeform/coding-agents.tf` are the canonical base. `make sync-shared` copies it unchanged into this directory together with the canonical shared modules and scripts. `migration_override.tf` specializes existing Terraform blocks; `migration.tf` adds migration parameters and app buttons. Make base changes in Freeform and migration changes only in those extension files.

This uses Terraform's native override-file rules to retain the resource addresses, project parameter name, home directory path and volume names used by the existing `canvas-migration` template. Moving the entire base into a child module would change those addresses. Do not hand-edit the generated `template.tf`, and do not remove an extension without reviewing the merged configuration.

The migration scripts and tests originate from the workbench's `migration-v9-audit-home` package (SHA-256 `f23552372f4a91326fb80d98fd29b03a32fc9139fa06164461326fcfacbaea84`). They preserve the existing Drupal/Canvas/Storybook setup and dashboard-owned Migration Agent session attachment. Unfinished Source-destination support is not included. The optional audit skill is still packaged by the workbench from its separate pinned repository.

## Build and verify

Run `make validate` and `make test-templates` from the repository root. Run the installer tests with `bats canvas-migration/tests/setup.bats`, session tests with `python3 -m unittest discover -s canvas-migration/tests -p 'test_*.py'`, and ShellCheck on the migration shell scripts. Check the shared-source invariant with `cmp freeform/template.tf canvas-migration/template.tf`.

Build a runtime-only archive after synchronization and validation:

```bash
python3 scripts/package-template.py canvas-migration /tmp/canvas-migration-fg.tar.gz
```

The archive contains the image-version default from `VERSION`, provider lockfile and `template-provenance.json`. It excludes Terraform caches, state and credentials. Repeated packaging of identical inputs produces identical archive bytes. Provenance records a source commit only for clean source; uncommitted builds record the base commit and exact content digest without claiming that the base commit contains the changes. Commit and rebuild before publishing a release that promises a Git commit pin.

## Deploy and adopt

Keep the Coder template name `canvas-migration`. Upload new versions inactive, test a new workspace, then explicitly promote/select the tested version. Never use this upload to rename or recreate an existing workspace. Generic FG development uses the separate `freeform-fg-experimental` template; the existing upstream `freeform` is unchanged.

The workbench imports this archive with `modules/coder/import-template.mjs`, adds its pinned audit skill and verifies both archive and assembled tree checksums. Its installed configuration preserves an existing saved template/version selection. Publishing source does not upload a Coder version, promote it or upgrade a workspace.

## Runtime and recovery

The Coder provisioner needs the existing Sysbox runtime, Docker access and workspace cleanup helper. The installer still fetches `canvas-storybook-ai@feat/coder`; pinning this template does not make that remote installer immutable. Complete Claude authentication in the workspace yourself.

Setup writes `~/.local/state/canvas-migration/installed` only after verification. It preserves an existing project without that marker; inspect the setup log, repair the project, then run `~/.local/bin/migration-setup --verify-existing`. Existing projects are not reinstalled on restart.

## Optional Codex

The dashboard continues launching migrations with Claude only. The Canvas form offers Codex under **Additional coding agents**; Claude is required independently of that selection. CloudCLI is a separate switch and defaults off. Codex models, authentication and MCP settings remain user-managed.

The Codex module must use `workdir = null` in this extension. This leaves project creation to migration setup while module scripts run concurrently, avoiding a race with its existing-project checks. The terminal launcher still opens `local.workspace_directory` after setup. Run fresh-workspace installation checks when changing this contract.
