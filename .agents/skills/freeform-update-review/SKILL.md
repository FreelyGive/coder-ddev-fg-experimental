---
name: freeform-update-review
description: Review Freeform Experimental dependencies, including Claude Code and runner changes, and recommend scoped updates with their effect on fresh and existing workspaces.
---

# Review Freeform updates

Run from the fork's integration checkout. A request for recommendations is a read-only review. Record which branch, revision and local modifications the report describes. When comparing to the deployed template, use the template version and its packaged source provenance.

1. Run `python3 scripts/freeform-tool-versions.py`. It reads CLI pins, discovers module declarations in the Freeform Terraform files and vendored modules, reads the Freeform provider lockfile, and checks the image's Claude Homebrew cask. A lookup error leaves that component unverified. The published provider version may fall outside the template's constraints.
2. Inspect the sources around each installation. The inventory recognizes the repository's literal HCL declarations. Look for new files, computed sources, installation hooks, extensions, downloads and image packages that need manual review. Start with:

   ```bash
   rg -n 'source\s*=|version\s*=|_version\s*=|apt-get|brew |npm |curl |^FROM ' \
     freeform modules shared image/Dockerfile
   ```

3. For a local module, compare its owning directory with upstream DDEV. For example, inspect `git log --oneline HEAD..upstream/main -- modules/claude-remote-control modules/claude-self-hosted-runner` and the actual diffs. Use a fresh upstream ref where available and report the revision compared. Check for equivalent local changes before recommending a merge or backport. Use `make sync-shared` after editing a canonical module.
4. Treat Claude Code itself separately. The shared image installs the Homebrew cask at build time. A new image seeds fresh Homebrew volumes. Existing workspaces retain their own volume at `/home/linuxbrew`. If a workspace is in scope, read `claude --version` there; otherwise report its installed version as unknown. For an approved workspace-only update, use `brew upgrade claude-code@latest`, verify the binary, and coordinate runner restarts with active sessions. Check a fresh workspace separately if the goal is a newer default.
5. Read the publisher's release notes for recommended changes. For Coder modules, compare inputs, scripts and defaults against their callers. For providers, check each constraint and the effect on existing Terraform state. For image packages, identify the image registry/tag the deployment actually uses. Compare installed package versions or image manifests where available. A floating installer in a Dockerfile establishes how the image was built, not which binary is running today.
6. Return a short prioritized table: component, declared or observed version, available version or upstream commit, reason to update or defer, file or command to change, and verification step. Include a link to the relevant release or diff. Explain separately how the change reaches a fresh workspace and an existing one. Call out checks that require a login or access to a running workspace.

When asked to implement a recommendation, edit the owning source. The existing `--update codex` and `--update cloudcli` commands update exact CLI pins and their generated Canvas copies. For module or provider changes, inspect the Terraform init/lockfile diff and run `make validate test-templates`. For packaging changes also run `python3 scripts/test_package_template.py`. Test the affected path in a disposable workspace when runtime testing is in scope. Review Claude login, Remote Control and runner behavior for Claude changes. Review Codex sign-in and pairing for Codex changes.

A source edit reaches new workspaces after the intended template package is published and promoted. Image changes also need a published image containing the change. An existing workspace takes the template change on update/rebuild, and persistent volumes may retain previously installed tools. State exactly which steps were completed.
