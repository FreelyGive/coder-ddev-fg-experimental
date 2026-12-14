data "coder_parameter" "enable_herdr_tui" {
  name         = "enable_herdr_tui"
  display_name = "Herdr TUI"
  description  = "Use the Herdr TUI terminal button or run herdr over SSH. Its sessions are separate from Herdr Core. Disabling leaves installed files in your home directory."
  type         = "bool"
  form_type    = "switch"
  default      = "false"
  mutable      = true
  order        = 32
}

data "coder_parameter" "enable_herdr_core" {
  name         = "enable_herdr_core"
  display_name = "Herdr Core"
  description  = "Run hc for the Herdr desktop and mobile apps. Each device needs SSH access to this workspace. No public port or phone tunnel is created. Disabling leaves installed files in your home directory."
  type         = "bool"
  form_type    = "switch"
  default      = "false"
  mutable      = true
  order        = 33
}

locals {
  herdr_tui_count  = try(tobool(data.coder_parameter.enable_herdr_tui.value), false) ? data.coder_workspace.me.start_count : 0
  herdr_core_count = try(tobool(data.coder_parameter.enable_herdr_core.value), false) ? data.coder_workspace.me.start_count : 0
  herdr_installer  = file("${path.module}/herdr-install.sh")
}

module "herdr_tui" {
  count    = local.herdr_tui_count
  source   = "registry.coder.com/gojnimer6553/herdr/coder"
  version  = "1.0.0"
  agent_id = coder_agent.main.id

  # The registry installer follows latest. Supply a verified release instead.
  install            = false
  pre_install_script = "#!/bin/bash\nset -- tui\n${local.herdr_installer}"
  tmux_session       = "freeform-herdr-tui"
}

resource "coder_app" "herdr_tui" {
  count        = local.herdr_tui_count
  agent_id     = coder_agent.main.id
  slug         = "herdr-tui"
  display_name = "Herdr TUI"
  icon         = "/icon/herdr.svg"
  command      = "exec \"$HOME/.local/bin/herdr\""
  share        = "owner"
  order        = 16
}

resource "coder_script" "herdr_core" {
  count        = local.herdr_core_count
  agent_id     = coder_agent.main.id
  display_name = "Start Herdr Core"
  icon         = "/icon/herdr.svg"
  run_on_start = true
  script       = "#!/bin/bash\nset -- core\n${local.herdr_installer}"
}

variable "herdr_portal_url" {
  type        = string
  default     = ""
  description = "Optional deployment-wide HTTPS origin for Connect Herdr. Configure only after installing the gateway."

  validation {
    condition     = var.herdr_portal_url == "" || can(regex("^https://[a-zA-Z0-9.-]+(:[0-9]+)?$", var.herdr_portal_url))
    error_message = "Use a bare HTTPS origin without credentials, path or trailing slash."
  }
}

resource "coder_app" "connect_herdr" {
  count        = var.herdr_portal_url == "" ? 0 : local.herdr_core_count
  agent_id     = coder_agent.main.id
  slug         = "connect-herdr"
  display_name = "Connect Herdr"
  icon         = "/icon/herdr.svg"
  url          = "${var.herdr_portal_url}/connect?workspace=${data.coder_workspace.me.id}"
  external     = true
  order        = 17
}
