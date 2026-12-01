override_data {
  target = data.coder_parameter.coding_agents
  values = { value = "[]" }
}

mock_provider "coder" {
  mock_data "coder_workspace" {
    defaults = { start_count = 1, id = "mock-workspace-id", name = "test-workspace" }
  }
  mock_data "coder_workspace_owner" {
    defaults = { name = "testuser", email = "test@example.com" }
  }
  mock_data "coder_parameter" { defaults = { value = "" } }
}
mock_provider "docker" {}
override_data {
  target = data.coder_parameter.project_names
  values = { value = "migration" }
}
override_data {
  target = data.coder_parameter.vscode_extensions
  values = { value = "[]" }
}
override_data {
  target = module.claude_remote_control.data.coder_parameter.enable_claude_code[0]
  values = { value = "true" }
}
override_data {
  target = module.claude_remote_control.data.coder_parameter.claude_code_skip_permissions[0]
  values = { value = "true" }
}
run "migration_defaults" {
  command = plan
  assert {
    condition     = length(coder_app.ddev_web) == 1 && coder_app.ddev_web["migration"].share == "owner" && coder_app.storybook.share == "owner"
    error_message = "One migration project and private apps are required."
  }
  assert {
    condition     = data.coder_parameter.project_names.default == "migration" && !data.coder_parameter.project_names.mutable
    error_message = "Project name must default to migration and be immutable."
  }
  assert {
    condition     = module.claude_remote_control.app_count == 1 && strcontains(coder_agent.main.startup_script, "--dangerously-skip-permissions")
    error_message = "Claude remote control and skip prompts must default on."
  }
  assert {
    condition     = strcontains(coder_agent.main.startup_script, "CLAUDE_RUNNER_ENABLED=\"false\"")
    error_message = "Self-hosted runner must remain off."
  }
  assert {
    condition     = coder_agent.main.env.MIGRATION_SOURCE_URL == "" && coder_agent.main.env.MIGRATION_GIT_REPOSITORY == ""
    error_message = "Migration inputs must be optional."
  }
}

run "optional_codex_keeps_claude" {
  command = plan
  override_data {
    target = data.coder_parameter.coding_agents
    values = { value = "[\"codex\"]" }
  }
  assert {
    condition     = contains(local.selected_coding_agents, "claude") && module.claude_remote_control.enabled && length(module.codex) == 1
    error_message = "Optional Codex must not replace the Claude migration integration."
  }
  assert {
    condition     = local.coding_agent_directory == "/home/coder/migration" && local.required_coding_agents == ["claude"]
    error_message = "Codex must open the existing migration project while Claude remains required."
  }
}
run "sharing" {
  command = plan
  override_data {
    target = data.coder_parameter.project_sharing
    values = { value = "true" }
  }
  assert {
    condition     = coder_app.ddev_web["migration"].share == "public" && coder_app.storybook.share == "public" && coder_app.mailpit["migration"].share == "owner"
    error_message = "Only Drupal and Storybook should become public."
  }
}
run "optional_inputs_are_environment_only" {
  command = plan
  override_data {
    target = data.coder_parameter.migration_source_url
    values = { value = "https://example.com/?q='quoted'" }
  }
  override_data {
    target = data.coder_parameter.migration_git_repository
    values = { value = "git@example.com:team/output.git" }
  }
  assert {
    condition     = coder_agent.main.env.MIGRATION_SOURCE_URL == "https://example.com/?q='quoted'" && !strcontains(coder_agent.main.startup_script, "q='quoted'")
    error_message = "Optional inputs must not be interpolated into executable shell."
  }
}
run "stopped_workspace" {
  command = plan
  override_data {
    target = data.coder_workspace.me
    values = { start_count = 0, id = "mock-workspace-id", name = "test-workspace" }
  }
  assert {
    condition     = length(docker_container.workspace) == 0 && docker_volume.coder_dind_cache.name == "coder-testuser-test-workspace-dind-cache"
    error_message = "Stopping must remove compute while retaining the named Docker volume."
  }
}

run "base_and_extension_contract" {
  command = plan
  assert {
    condition     = coder_agent.main.dir == "/home/coder/migration" && coder_agent.main.env.MIGRATION_PROJECT_DIR == "/home/coder/migration" && coder_agent.main.env.CODER_PROJECT_NAMES == "migration"
    error_message = "The migration extension must preserve the project directory and Freeform environment."
  }
  assert {
    condition     = coder_app.migration_agent.slug == "migration-agent" && coder_app.migration_agent.command == "python3 ~/.local/bin/migration-session.py"
    error_message = "The existing dashboard-owned Migration Agent attachment must remain available."
  }
  assert {
    condition     = strcontains(coder_agent.main.startup_script, "~/.local/bin/migration-setup\n") && strcontains(coder_agent.main.startup_script, "Migration workspace ready") && !strcontains(coder_agent.main.startup_script, "Clone or create your project directory")
    error_message = "The extension must install and show migration instructions rather than generic setup instructions."
  }
  assert {
    condition     = can(regex("(?s)~/.local/bin/migration-setup\\n.*CLAUDE_CODE_ENABLED", coder_agent.main.startup_script))
    error_message = "Migration provisioning must finish before agents start."
  }
  assert {
    condition     = docker_volume.coder_linuxbrew.name == "coder-testuser-test-workspace-linuxbrew" && null_resource.workspace_cleanup.triggers.host_path == "/coder-workspaces/testuser-test-workspace"
    error_message = "Persistent paths and volume names must not change during the base transition."
  }
}

run "migration_launch_hook" {
  command = plan
  override_data {
    target = data.coder_parameter.start_building_ui
    values = { value = "true" }
  }
  assert {
    condition     = strcontains(coder_agent.main.startup_script, "base64 -d > /home/coder/.local/bin/claude-launch") && strcontains(coder_agent.main.startup_script, "SSH_AUTH_SOCK=/home/coder/.ssh-agent-relay/agent.sock /home/coder/.local/bin/claude-launch")
    error_message = "Opt-in migration launch must retain the shared SSH relay and custom launch hook."
  }
}

run "cloudcli_disabled_by_default" {
  command = plan
  assert {
    condition     = data.coder_parameter.enable_cloudcli.default == "false" && length(module.cloudcli) == 0
    error_message = "CloudCLI must be opt-in and create no install/start pipeline when disabled."
  }
}

run "cloudcli_enabled" {
  command = plan
  override_data {
    target = data.coder_parameter.enable_cloudcli
    values = { value = "true" }
  }
  assert {
    condition     = length(module.cloudcli) == 1 && contains(module.cloudcli[0].scripts, "edd88-pixel-cloudcli-start_script")
    error_message = "Enabling CloudCLI must attach its install/start pipeline to the running workspace."
  }
}

run "cloudcli_absent_when_stopped" {
  command = plan
  override_data {
    target = data.coder_parameter.enable_cloudcli
    values = { value = "true" }
  }
  override_data {
    target = data.coder_workspace.me
    values = { start_count = 0, id = "mock-workspace-id", name = "test-workspace" }
  }
  assert {
    condition     = length(module.cloudcli) == 0
    error_message = "A stopped workspace must not keep a CloudCLI app or startup scripts."
  }
}

run "memory_limit_uses_megabytes" {
  command = plan
  variables { memory = 8 }
  assert {
    condition     = docker_container.workspace[0].memory == 8192
    error_message = "The Docker provider expects MB: an 8 GiB workspace must request 8192 MB."
  }
}

run "team_sharing" {
  command = plan
  override_data {
    target = data.coder_parameter.project_sharing
    values = { value = "team" }
  }
  assert {
    condition     = coder_app.ddev_web["migration"].share == "authenticated" && coder_app.storybook.share == "authenticated" && coder_app.mailpit["migration"].share == "owner"
    error_message = "Team sharing must require sign-in for Drupal and Storybook while auxiliary apps stay private."
  }
}
