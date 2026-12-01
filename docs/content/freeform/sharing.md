# Sharing Your Site

In the FG experimental template, **Project Sharing** controls who can open the sites for every project listed in **DDEV project names**. Private is the default.

1. On the workspace page, open **Settings → Parameters**.
2. Set **Project Sharing** to **Private (only me)**, **FreelyGive team (signed-in Coder users)**, or **Public (anyone with the link)**.
3. Save and restart the workspace. Send teammates the site URL from `ddev launch`.

Team access uses Coder's `authenticated` app-sharing level: **any signed-in user on this deployment** can open the site. It is not restricted to an FG group and does not add collaborators to the workspace. Public access requires no Coder sign-in. These choices do not bypass the site's own Drupal login.

Mailpit, xhgui, Adminer, VS Code, CloudCLI and terminal access retain their existing private access controls. Other forwarded ports keep their own sharing settings. To stop sharing sites, select Private and restart.

!!! warning "Public means public"
    Anyone who gets the URL can open the site while it is running, including search engines and bots if the link is posted somewhere. Do not share sites that contain real customer data. Use the site's own login for protected content.

## Upgrade from earlier FG versions

The new dropdown is named `project_sharing`. Earlier versions used `share_projects` as a boolean; the manually edited team-sharing version changed it to a string under the same name. Coder validates parameter types before Terraform can migrate values, so this source uses a new name instead of repeating that incompatible type change.

**Reselect the intended sharing level when upgrading an existing workspace.** Old parameter values and bookmarked links using the old parameter do not set the new dropdown; it defaults to Private. Update any automation or deep links to send `project_sharing=false`, `project_sharing=team`, or `project_sharing=true`. The Canvas derivative inherits the new name for Drupal and Storybook; do not promote it until its callers have been updated.

The upstream hosted template still uses its documented Public Sharing switch; this three-way dropdown is an FG experiment.

## Sharing the workspace itself

To let a teammate use your workspace (VS Code, terminal and private sites), share it with another coder.ddev.com user. On the workspace page, click **Share**, or use the CLI:

```bash
coder sharing add my-workspace --user their-username:use    # role: use or admin
coder sharing status my-workspace
coder sharing remove my-workspace --user their-username
```

They then see the workspace in their own Coder dashboard. See [Coder's shared workspaces documentation](https://coder.com/docs/user-guides/shared-workspaces) for what each role allows.
