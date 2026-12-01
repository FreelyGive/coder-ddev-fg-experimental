locals {
  # Downstream templates can require an agent while offering the others as extras.
  required_coding_agents = []
  default_coding_agents  = ["claude"]
  coding_agent_options = {
    claude = "Claude Code"
    codex  = "Codex CLI"
  }
  selected_coding_agents = setunion(toset(jsondecode(data.coder_parameter.coding_agents.value)), toset(local.required_coding_agents))
  coding_agent_directory = "${local.workspace_home}/${data.coder_workspace.me.name}"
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

module "codex" {
  count         = contains(local.selected_coding_agents, "codex") ? data.coder_workspace.me.start_count : 0
  source        = "registry.coder.com/coder-labs/codex/coder"
  version       = "5.5.0"
  agent_id      = coder_agent.main.id
  workdir       = local.coding_agent_directory
  codex_version = "0.172.0"
  manage_config = false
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
    exec codex${try(data.coder_parameter.codex_resume[0].value == "true", false) ? " resume" : ""}
  EOT
}
