data "coder_parameter" "start_building_ui" {
  name         = "start_building_ui"
  display_name = "Start a migration with /building-ui"
  description  = "Start Claude with the migration source on first login. Requires Claude remote control."
  type         = "bool"
  default      = "false"
  mutable      = false
  order        = 5
}

data "coder_parameter" "migration_source_url" {
  name         = "migration_source_url"
  display_name = "Migration source URL (optional)"
  description  = "Website to migrate. Exposed as MIGRATION_SOURCE_URL; leave blank so the agent can ask later."
  type         = "string"
  default      = ""
  mutable      = true
  order        = 3
}

data "coder_parameter" "migration_git_repository" {
  name         = "migration_git_repository"
  display_name = "Output Git repository (optional)"
  description  = "Destination hint, exposed as MIGRATION_GIT_REPOSITORY. Does not clone, change remotes or push."
  type         = "string"
  default      = ""
  mutable      = true
  order        = 4
}

resource "coder_app" "migration_setup" {
  agent_id     = coder_agent.main.id
  slug         = "migration-setup"
  display_name = "Migration setup log"
  command      = "tail -n 100 -F ~/.local/state/canvas-migration/setup.log"
  order        = 3
}

resource "coder_app" "storybook" {
  agent_id     = coder_agent.main.id
  slug         = "storybook"
  display_name = "Storybook"
  url          = "http://localhost:6005"
  subdomain    = true
  share        = local.project_share_level
  order        = 4
  healthcheck {
    url       = "http://localhost:6005/"
    interval  = 10
    threshold = 6
  }
}

resource "coder_app" "migration_agent" {
  agent_id     = coder_agent.main.id
  slug         = "migration-agent"
  display_name = "Migration Agent"
  command      = "python3 ~/.local/bin/migration-session.py"
  order        = 5
}
