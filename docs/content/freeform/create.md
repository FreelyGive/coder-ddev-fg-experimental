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

### Project Sharing (FG fork)

Choose **Private (only me)**, **FreelyGive team (signed-in Coder users)**, or **Public (anyone with the link)** for every listed project's site. Private is the default. Team access means any signed-in user on this Coder deployment, not a particular group. Mailpit, xhgui and Adminer stay private. This controls website access, not workspace collaboration. Existing workspaces must reselect their sharing level when upgrading from the old Public Sharing switch or manually edited team-sharing version; the new parameter defaults private. See [Sharing your site](sharing.md).

### VS Code Extensions

Choose which extensions VS Code for Web installs. You can also install more extensions from the Extensions view at any time; they stay installed across restarts.

### Enable CloudCLI (experimental, FG fork)

This option is available in FG Freeform and its Canvas Migration derivative; it is not yet available on upstream coder.ddev.com. See the [CloudCLI trial](cloudcli.md) for migration-specific limitations and evidence.

Off by default. Turn it on to add a private **CloudCLI** browser app for agent sessions in this workspace. Wait for the app to become healthy, then complete CloudCLI's first-use account setup. Coder sign-in and CloudCLI sign-in are separate. The module does not install or authenticate coding agents; set up your chosen agent in the workspace separately.

The integration pins the [CloudCLI registry module](https://registry.coder.com/modules/edd88-pixel/cloudcli) to `1.0.1` and CloudCLI to `1.35.0`. It requires Node.js 22 or newer and npm, supplied by the current workspace image. The Coder deployment needs wildcard app URLs with TLS and WebSocket support. CloudCLI listens on loopback port `3001` and uses an owner-only subdomain app; **Project Sharing** for DDEV projects does not expose it.

Project discovery covers `/home/coder`. Session history belongs to this workspace; the app does not aggregate sessions from other Coder workspaces. Finding saved history does not guarantee attachment to an agent already running in another terminal. Verify resume behavior before using it to control an existing session.

CloudCLI stores its package, database and logs under `~/.coder-modules/edd88-pixel/cloudcli` on the persistent home volume. To disable it, turn off the switch and restart the workspace after active agents finish. The next start omits the app and its install/start scripts, while retaining saved data. Check `logs/install.log`, `logs/start.log` and `logs/cloudcli.log` in that directory if startup fails.

### Coding agents

Select **Claude Code**, **Codex CLI**, both, or neither. Claude is selected by default so existing remote-control and runner settings remain available on upgrade. Selecting Claude exposes its remote-control, permission and runner settings. Permission and capacity settings only take effect when their corresponding mode is enabled. All Claude settings disappear when Claude is deselected. The existing parameter names and types are retained. The base image still includes Claude even when its integrations are deselected.

Selecting Codex installs it through the [Codex registry module](https://registry.coder.com/modules/coder-labs/codex) (`5.5.0`, CLI `0.172.0`) and adds a **Codex** terminal app. The template installs Ubuntu's `bubblewrap` package before Codex and checks its sandbox after installation when skip-permissions is off. Wait for the Codex installation script to finish, then open the app and complete login and project trust yourself. The app starts in `/home/coder`, the same directory as Claude Remote. No DDEV project or separate project folder is required first. Use the terminal to work in another DDEV project. Codex runs on the workspace host, so use `ddev exec` for commands inside your project's container.

**Codex: show saved sessions on launch** appears only when Codex is selected. It opens the session picker; it does not attach to an already-running terminal process. Configure models and MCP tools inside Codex. The module preserves your Codex configuration and authentication instead of supplying API keys or replacing `config.toml`; enabling remote control may add a missing trust entry for its project folder. Installation logs are under `~/.coder-modules/coder-labs/codex/logs/`.

**Codex: dangerously skip permissions** defaults off and appears only when Codex is selected. When on, the **Codex** app button passes `--dangerously-bypass-approvals-and-sandbox`, including when opening saved sessions. Codex then relies on the workspace container for isolation and can access everything available to its user, including projects, databases, credentials and sudo. The startup sandbox probe is skipped in this mode. This does not change host AppArmor policy.

This switch also writes Full access and no-approval defaults to `/etc/codex/config.toml` inside the workspace before its agent starts. New desktop/SSH chats can inherit them; user/project configuration and explicit desktop choices can override them. Check the permissions control in a new remote chat after reconnecting; desktop adoption remains to be tested end to end. Turning the switch off or deselecting Codex removes only the template-owned defaults on restart and stops adding the terminal bypass flag. It preserves user configuration, independently managed system configuration and existing chat permissions. See [permission modes](codex-desktop.md#permission-modes).

**Codex: remote control** defaults off. When enabled, the template starts remote control after installation once you are signed in, and adds **Codex Pair**. Click it to start the service if necessary, register the workspace-named project at `/home/coder`, and generate a fresh pairing code. Enter that code in your controlling app; this route does not require local SSH configuration. Pairing never happens automatically during installation. Existing folder trust choices are preserved. Follow [Connect Codex Remote](codex-desktop.md).

Changing agent selections requires a workspace restart. Deselecting Codex removes its apps and installation pipeline while retaining its binary, configuration and saved sessions on the home volume. It does not revoke paired devices; manage those in Codex. Wait for active agents to finish before restarting. No task prompt is submitted by this integration. This does not add AgentAPI or change any downstream migration runner.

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
