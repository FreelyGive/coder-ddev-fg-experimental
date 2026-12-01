# Recover the deployed team-sharing change

## Scope and provenance

Recovered the manual Freeform template change from the deployed `freeform-cloudcli-v2-team-sharing` version on 2026-12-01. A comparison with its `freeform-cloudcli-v2` package found changes only in `template.tf`: the three-way website-sharing dropdown, its app-sharing mapping, and the workspace sharing label. The deployed package retained its older provenance file, so that file is not proof of the manual edit's source revision or author. Deployment/account details and downloaded archives stay outside Git.

This branch keeps the recovered behavior separately reviewable from Codex permission defaults. It does not claim authorship of the original manual change or reproduce the entire deployed archive. The current experimental base retains its newer agent support and packaging work.

## Behavior

Private maps to `owner`, team maps to `authenticated`, and public maps to `public`. Team means every signed-in Coder user on the deployment; it is not an FG group ACL. Only project websites change access. Granting collaborators terminal or SSH access is a separate Coder Share action.

The recovery deliberately uses the new `project_sharing` parameter name. The deployed edit changed `share_projects` from bool to string, contrary to the repository's compatibility rule. Existing workspace upgrades must reselect their sharing level; otherwise the new value defaults private. The Canvas source mirrors the Freeform base and updates its override/tests, but no migration template deployment or workbench caller change is included.

## Validation and remaining work

Terraform tests cover private/public/team mapping, multiple projects, private auxiliary apps, and inherited Drupal/Storybook sharing. Validate against the real Coder parameter form before promotion; mock providers do not enforce Coder's saved-value type validation. Runtime signed-in versus anonymous access should be checked with separate user sessions. No workspace ACLs are granted by this change.

Developed with assistance from [Codex](https://openai.com/codex/).
