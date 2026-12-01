mock_provider "coder" {
  mock_data "coder_workspace" {
    defaults = { start_count = 1, id = "test-workspace", name = "project" }
  }
  mock_data "coder_workspace_owner" {
    defaults = { name = "testuser" }
  }
  mock_data "coder_parameter" {
    defaults = { value = "[]" }
  }
}
mock_provider "docker" {}

run "no_integrations" {
  command = plan
  assert {
    condition     = length(module.codex) == 0 && length(coder_app.codex) == 0 && length(data.coder_parameter.codex_resume) == 0
    error_message = "Unselected Codex must have no installer, app or settings."
  }
  assert {
    condition     = !module.claude_remote_control.enabled && !module.claude_self_hosted_runner.enabled
    error_message = "Unselected Claude must not start remote control or a runner."
  }
}

run "codex_only" {
  command = plan
  override_data {
    target = data.coder_parameter.coding_agents
    values = { value = "[\"codex\"]" }
  }
  assert {
    condition     = length(module.codex) == 1 && length(coder_app.codex) == 1 && length(data.coder_parameter.codex_resume) == 1
    error_message = "Codex selection must provide installation, launcher and conditional settings."
  }
  assert {
    condition     = !module.claude_remote_control.enabled && !module.claude_self_hosted_runner.enabled && endswith(trimspace(coder_app.codex[0].command), "exec codex")
    error_message = "Codex-only must leave Claude integrations off and launch an interactive Codex session without a prompt."
  }
}

run "mixed_agents_preserve_claude" {
  command = plan
  override_data {
    target = data.coder_parameter.coding_agents
    values = { value = "[\"claude\",\"codex\"]" }
  }
  override_data {
    target = module.claude_remote_control.data.coder_parameter.enable_claude_code[0]
    values = { value = "true" }
  }
  override_data {
    target = module.claude_remote_control.data.coder_parameter.claude_code_skip_permissions[0]
    values = { value = "true" }
  }
  override_data {
    target = data.coder_parameter.codex_resume[0]
    values = { value = "true" }
  }
  assert {
    condition     = module.claude_remote_control.enabled && strcontains(module.claude_remote_control.startup_script, "--dangerously-skip-permissions") && length(module.codex) == 1
    error_message = "Selecting Codex alongside Claude must preserve the saved Claude flags."
  }
  assert {
    condition     = endswith(trimspace(coder_app.codex[0].command), "exec codex resume")
    error_message = "The optional Codex resume setting must open its session picker."
  }
}

run "stopped_codex" {
  command = plan
  override_data {
    target = data.coder_parameter.coding_agents
    values = { value = "[\"codex\"]" }
  }
  override_data {
    target = data.coder_workspace.me
    values = { start_count = 0, id = "test-workspace", name = "project" }
  }
  assert {
    condition     = length(module.codex) == 0 && length(coder_app.codex) == 0 && length(data.coder_parameter.codex_resume) == 1
    error_message = "A stopped workspace must retain settings but have no Codex installer or app."
  }
}

run "legacy_default" {
  command = plan
  assert {
    condition     = data.coder_parameter.coding_agents.default == "[\"claude\"]"
    error_message = "The new parameter must default to Claude for existing workspace upgrades."
  }
}

run "home_ready_before_agent" {
  command = plan
  assert {
    condition     = startswith(docker_container.workspace[0].command[2], "sudo chown coder:coder /home/coder && ")
    error_message = "The bind-mounted home must be writable before the agent launches concurrent module scripts."
  }
}
