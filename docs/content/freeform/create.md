# Creating a Freeform Workspace

## From the web

1. Open [the freeform template](https://coder.ddev.com/templates/coder/freeform/workspace?mode=manual).
2. Give the workspace a **name**. Use lowercase letters, digits and hyphens, for example `client-site`. The name appears in all of the workspace's URLs.
3. Fill in the settings described below, or leave the defaults.
4. Click **Create workspace**. The workspace is usually ready in about a minute; you can watch the startup log on the workspace page.

## Settings

You can change every setting below later. On the workspace page, open **Settings → Parameters**, change the value, then restart the workspace. Changes take effect on the next start.

### DDEV project names

A comma-separated list of the DDEV projects you plan to run, for example `shop,blog`. For each name, the workspace gets:

- an app button for the site, labeled with the project name,
- a **Mailpit (name)** button for captured email,
- an **xhgui (name)** button for profiling.

Leave it empty for a single project with the same name as the workspace.

!!! warning "Names must match exactly"
    The name you list here must be exactly the name of the DDEV project (`name:` in `.ddev/config.yaml`, set with `ddev config --project-name=...`). Use lowercase letters, digits and hyphens. If a project isn't listed, its site has no app button and no working URL. `ddev coder-setup` warns you when this happens.

### Public Sharing

Off by default, so only you can open your sites. Turn it on to let anyone with the link open every listed project's site, without signing in. Mailpit and xhgui always stay private. See [Sharing your site](sharing.md).

### VS Code Extensions

Choose which extensions VS Code for Web installs. You can also install more extensions from the Extensions view at any time; they stay installed across restarts.

### Herdr TUI and Herdr Core

Choose either switch, both, or neither. Both default to off. They install separate runtimes and do not change how Claude Remote Control starts.

- **Herdr TUI** adds an owner-only terminal button. Click it or run `herdr` from a workspace terminal, including an SSH shell. Start your agent inside a TUI pane to see it there.
- **Herdr Core** starts the service used by [Herdr Desktop](https://herdr.dev/) and [Herdr Mobile](https://herdr.dev/mobile/). Run `hc ls` in the workspace to list its terminals. To create a shell that you can visit from a connected app, run `hc run --bg --name demo bash` and then `hc attach demo`.

On installations with a mobile gateway, select **Connect Herdr**. Sign in as yourself and check the workspace name. Each person needs Coder SSH access. A teammate can open the same Connect Herdr link and sign in separately.

1. In the phone app, add a machine and enter **Address**, **User** and **Port** from the page.
2. Compare the SSH host fingerprint. Cancel if it differs.
3. Copy the phone's **public** SSH key to Connect Herdr and select **Authorize**. Retry the connection. Keep the private key on your device. If your app offers no way to copy a public key, stop here.
4. To revoke access, reopen Connect Herdr and select **Disconnect and remove** for that phone.

The trial lasts up to one hour. Enrolling a phone gives it access to the workspace user's files and Core terminals, including work by other people. Use separate workspaces for separate trust levels. When the gateway is unconfigured, each app needs its own SSH route. The template publishes no workspace ports.

Enabling both lets you compare them. A terminal created under one runtime is not automatically listed in the other. Signing out of a client leaves programs on the running workspace. Stopping the workspace ends live processes. Turning a switch off removes the corresponding startup configuration and button on the next build, leaving the installed files and user data in the home directory.

### Enable Claude Code remote control

Off by default. Turn it on to control Claude Code running in this workspace from [claude.ai/code](https://claude.ai/code) or the Claude mobile app. **Claude Code: skip permission prompts** passes `--dangerously-skip-permissions`. See [Claude Code](../workspaces/ai-tools.md#claude-code-remote-control).

### Run a Claude Code self-hosted runner

Off by default. Turn it on to have this workspace run sessions you start on claude.ai/code in a self-hosted environment. **Claude Code runner: concurrent sessions** sets how many run at once (1 to 4). This can't be combined with remote control, and the workspace should be used only for the runner. See [Claude Code](../workspaces/ai-tools.md#claude-code-self-hosted-runner).

## From the command line

With the [Coder CLI](../workspaces/coder-cli.md) logged in to coder.ddev.com:

```bash
coder create --template freeform my-workspace
```

The CLI asks for each setting. Because a list of project names contains commas, put it in a file instead of using `--parameter`, which splits values on commas:

```bash
cat > params.yaml <<'YAML'
project_names: "shop,blog"
YAML
coder create --template freeform my-workspace --rich-parameter-file params.yaml --yes
```

## Resources

Each workspace gets the CPU, memory and disk that coder.ddev.com allocates to every workspace. You don't choose them when creating it. If you need more, [open an issue](https://github.com/ddev/coder-ddev/issues) to discuss your use case.
