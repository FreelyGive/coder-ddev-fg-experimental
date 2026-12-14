# Coordinate Freeform workers with Herdr

This experimental client runs on your computer. It uses the existing Freeform template. It changes no template defaults and installs no service in Coder. It follows [Ivan's orchestrator](https://ivanboring.github.io/marcus-drupal-dev-setup/orchestrator.html) and adds workspace creation and private DDEV project setup.

For the independent Core runtime, see [Herdr Core over Coder SSH](gateway/README.md). It covers the Desktop SSH alias and a loopback-only prototype for the phone connection. It runs separately from the TUI controller below.

## Architecture

A local Claude Code session uses one MCP tool, `coordinate`. The launcher requests restricted mode, no built-in tools, no slash commands, only this MCP server and denial of unapproved tool calls. The tool calls the same controller you can run by hand. It accepts workspace aliases and project names. It has no arbitrary SSH, keypress, permission approval, sharing, deletion or template management operation.

Each worker has its own local Herdr workspace. Its pane runs an interactive Coder SSH connection to the selected project directory on the **workspace host**. Claude Code or Codex there can use DDEV. It can also access other projects, Docker, Git credentials and other resources available to that host user. A project directory is no security boundary. Use separate Coder workspaces for separate trust levels.

The controller gives each worker a random Herdr name and checks its pane, kind and workspace identity on subsequent calls. Workers return summaries and questions in their terminal output. The coordinator waits and reads their replies through Herdr. Workers get no control socket back to the controller. This is a pull model. There is no background notification service.

## Permissions

Use a dedicated non-admin Coder member with access to the reviewed template, a quota and no valuable Git credentials. Prefer a separate OS user or controller machine for unattended operation. The local policy and agent permissions cannot constrain a process with direct access to your computer's Coder login. The controller itself and its files must remain trusted. Never put them in a worker checkout.

Let this member own new workspaces. Give your human account **Use** access where needed. For the reverse direction, grant the member **Use** on a selected workspace and add its immutable IDs to the local policy. Coder's [workspace sharing guide](https://coder.com/docs/workspaces/shared-workspaces) explains start/stop rights and the risk of using the owner's Git credentials. Only share trusted environments. A Freeform public site link grants no SSH access.

To revoke access, remove the local entry, end any live worker, remove its Coder grant and restart the workspace. Revoking a local entry stops new controller requests. It cannot cancel a running process. Keep the controller login, state and pane transcripts private. Never paste credentials into a prompt.

## Prerequisites

- A trusted Mac or Linux computer with the [Coder CLI](https://coder.com/docs/reference/cli), [Herdr](https://herdr.dev/tui/docs/cli-reference/), Python 3.11+, uv and a [Claude Code CLI](https://code.claude.com/docs/en/cli-reference) supporting the flags in `orchestrate.py`.
- A Freeform version with private project routes, DDEV, jq, `CODER_WORKSPACE_ID`, `CODER_PROJECT_NAMES` and your worker CLI available over SSH. Review its defaults before allowing creation. The helper uses those defaults except for project names and a requested two-hour stop timer. Use Claude for the standard setup. Codex requires a version or environment where it is already installed.
- Complete sign-in yourself. No token or password belongs in the policy. Keep a separate CLI profile for the dedicated member. For example, run the following as the operator, replacing the sample origin.

```bash
coder --global-config "$HOME/.config/freeform-member" login https://coder.example.org
coder --global-config "$HOME/.config/freeform-member" whoami -o json
coder --global-config "$HOME/.config/freeform-member" templates versions list freeform -o json
```

## Configure the controller

In this directory create a private `policy.local.json` from the following example. Fill in the username and user UUID from `whoami` and the selected version name and UUID from `TemplateVersion`. Omit `config_dir` for your default profile. Keep each controller in a separate trusted directory. Use a unique lowercase prefix.

```json
{
  "url": "https://coder.example.org",
  "user": "worker",
  "user_id": "replace-with-user-uuid",
  "config_dir": "~/.config/freeform-member",
  "template": "freeform",
  "version": "replace-with-version-name",
  "version_id": "replace-with-version-uuid",
  "agent": "claude",
  "prefix": "trial",
  "limit": 2,
  "shared": {}
}
```

Only for a supervised disposable test, `"owner_trial": true` relaxes the role check. This leaves the operator's existing Coder privileges intact. Never rely on that option for isolation. Removing it restores the role check.

To allow an existing workspace, verify the owner, template version, workspace UUID and private project routes in Coder. Add an entry under `shared` such as the following. A separate Coder grant is required when the account lacks access.

```json
{
  "review": {
    "name": "review-site",
    "owner": "colleague",
    "owner_id": "replace-with-owner-uuid",
    "id": "replace-with-workspace-uuid",
    "projects": ["example"]
  }
}
```

The policy covers a single template version. For an existing project the directory must be `/home/coder/<project>`. A project name must already be reserved in Freeform. Changes to registered names or template versions require operator review. The helper never updates an existing workspace's parameters.

## Start a trial

Run `herdr --session freeform-trial`. In its local pane, change to this directory and run the following.

```bash
uv run orchestrate.py
```

Ask the coordinator to list its grants. For a fresh example ask “Create workspace demo with project names alpha and beta, set up alpha, and launch its worker. Ask it to report its working directory without changing files.” Complete trust and sign-in personally in the worker pane. Verify that the coordinator has only the intended MCP tool before using real work. Never enable bypass permissions.

For a manual trial you can use the same operations in a Herdr pane. Choose either the manual example or the natural language request to avoid duplicate creation.

```bash
python3 controller.py list
python3 controller.py create demo alpha beta
python3 controller.py project demo alpha
python3 controller.py launch demo alpha
python3 controller.py status demo alpha
python3 controller.py prompt demo alpha "Report your current directory. End with RESULT and the directory."
python3 controller.py read demo alpha
```

Use `project demo beta` later to create the second empty PHP site. A project is scaffolding with a web directory, DDEV configuration and Freeform routing. No CMS or repository is installed. Existing directories are never overwritten. Use `launch` directly for an existing configured site.

For parallel tasks, use `send` instead of `prompt` for each worker, confirm activity and then use `wait` and `read`. A blocked or unknown screen needs human inspection. Never repeat a timed-out task without checking. A workspace stop ends SSH. Launch a new worker after checking the old pane. The helper can start a stopped workspace and site. Chat recovery depends on the worker CLI.

## Verification and recovery

Run `python3 -B -m unittest -v` here. These tests use simulated Coder and Herdr responses. For live acceptance, check actual private app access, two distinct site replies, a blocked prompt, a disconnected pane and restart persistence. Verify a second account cannot reach an unshared workspace before unattended use.

The ignored `state.local.json` records successful creation and worker mappings. The workspace limit counts those records, including stopped workspaces. A failed creation or timeout can leave a workspace or partial project behind. Reconcile in Coder before retrying. No name-based adoption or automatic cleanup occurs. Review the exact IDs and data before retiring any resources or removing stale local records.
