locals {
  # Downstream templates can require an agent while offering the others as extras.
  required_coding_agents = []
  default_coding_agents  = ["claude"]
  coding_agent_options = {
    claude = "Claude Code"
    codex  = "Codex CLI"
  }
  selected_coding_agents      = setunion(toset(jsondecode(data.coder_parameter.coding_agents.value)), toset(local.required_coding_agents))
  coding_agent_directory      = local.workspace_home
  codex_remote_enabled        = contains(local.selected_coding_agents, "codex") && try(tobool(data.coder_parameter.codex_remote_control[0].value), false)
  codex_skip_permissions      = contains(local.selected_coding_agents, "codex") && try(tobool(data.coder_parameter.codex_skip_permissions[0].value), false)
  codex_permission_flag       = local.codex_skip_permissions ? " --dangerously-bypass-approvals-and-sandbox" : ""
  codex_system_config_command = "printf '%s' '${filebase64("${path.module}/codex-system-config.sh")}' | base64 -d | sudo -n bash -s -- '${local.codex_skip_permissions}'"
  codex_remote_source         = "printf '%s' '${filebase64("${path.module}/codex-remote.py")}' | base64 -d"
  codex_remote_arguments      = "\"$(printf '%s' '${base64encode(data.coder_workspace.me.name)}' | base64 -d)\" \"$(printf '%s' '${base64encode(local.coding_agent_directory)}' | base64 -d)\" '${data.coder_workspace.me.id}'"
  codex_remote_startup        = local.codex_remote_enabled ? "${local.codex_remote_source} | python3 - start ${local.codex_remote_arguments}" : ""

}

data "coder_parameter" "coding_agents" {
  name         = "coding_agents"
  display_name = "Coding agents"
  description  = "Choose optional agent integrations. Claude is selected by default to preserve existing workspace settings. Removing an integration hides its apps and startup hooks; it does not uninstall binaries or delete saved data."
  type         = "list(string)"
  form_type    = "multi-select"
  default      = jsonencode(local.default_coding_agents)
  mutable      = true
  order        = 9
  dynamic "option" {
    for_each = { for key, label in local.coding_agent_options : key => label if !contains(local.required_coding_agents, key) }
    content {
      name  = option.value
      value = option.key
    }
  }
}

data "coder_parameter" "codex_resume" {
  count        = contains(local.selected_coding_agents, "codex") ? 1 : 0
  name         = "codex_resume"
  display_name = "Codex: show saved sessions on launch"
  description  = "Open the Codex session picker instead of starting a new conversation. This does not attach to an already-running process. Complete login and configure models/MCP inside Codex; your configuration is preserved."
  type         = "bool"
  form_type    = "switch"
  default      = "false"
  mutable      = true
  order        = 20
}

data "coder_parameter" "codex_remote_control" {
  count        = contains(local.selected_coding_agents, "codex") ? 1 : 0
  name         = "codex_remote_control"
  display_name = "Codex: remote control"
  description  = <<-EOT
    Start Codex remote control after installation and on workspace starts, once you have signed in. Add a **Codex Pair** button to start it if necessary and generate a fresh pairing code when you want to connect a device. Pairing codes are never generated during installation.

    Register a remote project named `${data.coder_workspace.me.name}` at `${local.coding_agent_directory}` and trust that folder unless you already made an explicit trust choice. Freeform uses `/home/coder`, the same starting directory as Claude Remote. Existing projects for that folder are reused. The project API is experimental; the button shows manual folder instructions if registration is unavailable.

    Sign in with `codex login` inside the workspace, then open **Codex Pair** and enter its code in your controlling app. No local SSH configuration is needed for this pairing route. Turning this off stops template-managed startup and hides the button on restart; it does not revoke paired devices or remove saved projects. Manage those in Codex itself. Permissions remain controlled by the separate skip-permissions switch.
  EOT
  type         = "bool"
  form_type    = "switch"
  default      = "false"
  mutable      = true
  order        = 21
}

data "coder_parameter" "codex_skip_permissions" {
  count        = contains(local.selected_coding_agents, "codex") ? 1 : 0
  name         = "codex_skip_permissions"
  display_name = "Codex: dangerously skip permissions"
  description  = <<-EOT
    Set workspace-wide Codex defaults to Full access with no approval prompts, and start the **Codex** terminal app with `--dangerously-bypass-approvals-and-sandbox`. This disables Codex approval prompts and its own sandbox, relying on the workspace container for isolation. Codex can access the projects, databases and credentials available to the workspace user, including its sudo access.

    Writes template-owned defaults to `/etc/codex/config.toml` inside this workspace before the agent starts. New desktop/SSH chats can inherit them; user/project configuration and explicit client choices take precedence. Check the desktop permission control after reconnecting. Turning this off or deselecting Codex removes only the template-owned defaults on restart and stops supplying the terminal bypass flag; saved settings and existing chats are unchanged. Existing independently managed system configuration is preserved; enabling this switch conflicts with it instead of overwriting it.
  EOT
  type         = "bool"
  form_type    = "switch"
  default      = "false"
  mutable      = true
  order        = 22
}

module "codex" {
  count               = contains(local.selected_coding_agents, "codex") ? data.coder_workspace.me.start_count : 0
  source              = "registry.coder.com/coder-labs/codex/coder"
  version             = "5.5.0"
  agent_id            = coder_agent.main.id
  workdir             = local.coding_agent_directory
  codex_version       = "0.172.0"
  manage_config       = false
  pre_install_script  = <<-EOT
    #!/usr/bin/env bash
    set -euo pipefail
    packages=()
    if ! command -v bwrap >/dev/null 2>&1; then
      packages+=(bubblewrap)
    fi
    if [ '${local.codex_remote_enabled}' = 'true' ] && ! python3 -c 'import websocket' >/dev/null 2>&1; then
      packages+=(python3-websocket)
    fi
    if [ "$${#packages[@]}" -gt 0 ]; then
      sudo -n apt-get -o DPkg::Lock::Timeout=120 update
      sudo -n env DEBIAN_FRONTEND=noninteractive apt-get -o DPkg::Lock::Timeout=120 install -y --no-install-recommends "$${packages[@]}"
    fi
    bwrap --version
  EOT
  post_install_script = <<-EOT
    #!/usr/bin/env bash
    set -euo pipefail
    export PATH="$HOME/.local/bin:$PATH"
    if [ '${local.codex_skip_permissions}' = 'true' ]; then
      echo "Codex full-access system defaults and terminal bypass are enabled."
      echo "Skipping the sandbox probe. Check effective desktop permissions; client and user overrides still apply."
    elif output=$(codex sandbox -- /usr/bin/true 2>&1); then
      echo "Codex sandbox check passed."
    else
      printf 'Codex sandbox check failed:\n%s\n' "$output"
      echo "Ask the Coder host administrator to check the bubblewrap AppArmor profile and user namespaces."
      echo "The opt-in skip-permissions switch uses workspace isolation instead; check that desktop chats inherit Full access or select it explicitly."
      echo "Codex remains installed for login and connection setup; sandboxed commands may fail."
    fi
    ${local.codex_remote_startup}
  EOT
}

resource "coder_app" "codex_remote_control" {
  count        = local.codex_remote_enabled ? data.coder_workspace.me.start_count : 0
  agent_id     = coder_agent.main.id
  slug         = "codex-pair"
  display_name = "Codex Pair"
  icon         = "/icon/openai.svg"
  order        = 14
  command      = <<-EOT
    #!/usr/bin/env bash
    export PATH="$HOME/.local/bin:$PATH"
    status=0
    ${local.codex_remote_source} | python3 - pair ${local.codex_remote_arguments} || status=$?
    printf '\nPress Enter to close. '
    read -r _
    exit "$status"
  EOT
}

resource "coder_app" "codex" {
  count        = contains(local.selected_coding_agents, "codex") ? data.coder_workspace.me.start_count : 0
  agent_id     = coder_agent.main.id
  slug         = "codex"
  display_name = "Codex"
  icon         = "/icon/openai.svg"
  order        = 13
  command      = <<-EOT
    #!/usr/bin/env bash
    set -e
    export PATH="$HOME/.local/bin:$PATH"
    cd -- "$(printf '%s' '${base64encode(local.coding_agent_directory)}' | base64 -d)"
    if ! command -v codex >/dev/null 2>&1; then
      echo "Codex is not installed yet. Check the Codex install log, then reopen this app."
      exit 1
    fi
    exec codex${try(data.coder_parameter.codex_resume[0].value == "true", false) ? " resume" : ""}${local.codex_permission_flag}
  EOT
}
