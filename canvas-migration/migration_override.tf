# Keep the base resource addresses so existing canvas-migration workspaces retain their state.
variable "image_version" {
  default = "v0.6"
}

data "coder_parameter" "project_names" {
  display_name = "DDEV project name"
  description  = "One Drupal CMS / Canvas / Storybook project per workspace. Fixed after creation."
  default      = "migration"
  mutable      = false
  validation {
    regex = "^[a-z][a-z0-9-]{0,39}$"
    error = "Use lowercase letters, digits and hyphens, starting with a letter (maximum 40 characters)."
  }
}

data "coder_parameter" "project_sharing" {
  description = "Choose private, signed-in Coder users, or public access for Drupal and Storybook. Drupal initially uses admin/admin; change that before sharing. Mailpit, xhgui and Adminer stay private. Takes effect on restart."
}

locals {
  required_coding_agents = ["claude"]
  default_coding_agents  = []
  coding_agent_directory = local.workspace_directory
  project_names          = [data.coder_parameter.project_names.value]
  workspace_directory    = "${local.workspace_home}/${local.project_names[0]}"
  extra_agent_environment = {
    MIGRATION_START_BUILDING_UI = data.coder_parameter.start_building_ui.value
    MIGRATION_SOURCE_URL        = data.coder_parameter.migration_source_url.value
    MIGRATION_GIT_REPOSITORY    = data.coder_parameter.migration_git_repository.value
    MIGRATION_PROJECT_DIR       = local.workspace_directory
  }
  before_agents_startup = <<-SETUP
    mkdir -p ~/.local/bin ~/.local/state/canvas-migration
    echo '${filebase64("${path.module}/migration-setup.sh")}' | base64 -d > ~/.local/bin/migration-setup
    echo '${filebase64("${path.module}/migration-session.py")}' | base64 -d > ~/.local/bin/migration-session.py
    chmod +x ~/.local/bin/migration-setup
    ~/.local/bin/migration-setup
  SETUP
  setup_complete        = <<-MESSAGE
    echo ""
    echo "=== Migration workspace ready ==="
    echo "Open Claude Code to complete your Claude login, then check /mcp."
    echo "Project: $HOME/$CODER_PROJECT_NAMES"
  MESSAGE
}

resource "coder_agent" "main" {
  # Override metadata blocks replace the base list, so retain the Coder stat entry.
  metadata {
    display_name = "Coder DDEV Single-Project"
    key          = "0"
    script       = "coder stat"
    interval     = 1
    timeout      = 1
  }
  metadata {
    display_name = "Migration setup"
    key          = "migration"
    script       = "cat ~/.local/state/canvas-migration/status 2>/dev/null || echo waiting"
    interval     = 10
    timeout      = 1
  }
}

resource "docker_volume" "coder_dind_cache" {
  lifecycle { ignore_changes = all }
}

resource "docker_volume" "coder_linuxbrew" {
  lifecycle { ignore_changes = all }
}

module "claude_remote_control" {
  default_enabled          = true
  default_skip_permissions = true
  project_directory        = local.workspace_directory
  launch_script            = data.coder_parameter.start_building_ui.value == "true" ? file("${path.module}/start-building-ui.sh") : ""
}

data "coder_parameter" "coding_agents" {
  display_name = "Additional coding agents"
  description  = "The migration dashboard uses Claude. Optionally install Codex for manual work in this workspace; it does not change the migration runner."
}

module "codex" {
  # Let migration-setup own project creation while module scripts run concurrently.
  workdir = null
}
