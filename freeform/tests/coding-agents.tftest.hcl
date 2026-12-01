mock_provider "coder" {
  mock_data "coder_workspace" {
    defaults = { start_count = 1, id = "test-workspace", name = "project", access_url = "https://coder.example.test" }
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
    condition     = length(module.codex) == 0 && length(coder_app.codex) == 0 && length(data.coder_parameter.codex_resume) == 0 && length(data.coder_parameter.codex_remote_control) == 0 && length(coder_app.codex_remote_control) == 0 && length(data.coder_parameter.codex_skip_permissions) == 0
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
  assert {
    condition     = length(coder_app.codex_remote_control) == 0 && data.coder_parameter.codex_remote_control[0].default == "false" && local.codex_remote_startup == ""
    error_message = "Remote control must remain opt-in, with no background startup by default."
  }
  assert {
    condition     = data.coder_parameter.codex_skip_permissions[0].default == "false" && !local.codex_skip_permissions && !strcontains(coder_app.codex[0].command, "--dangerously-bypass")
    error_message = "Codex must never bypass permissions unless explicitly selected."
  }
}

run "codex_skip_permissions" {
  command = plan
  override_data {
    target = data.coder_parameter.coding_agents
    values = { value = "[\"codex\"]" }
  }
  override_data {
    target = data.coder_parameter.codex_skip_permissions[0]
    values = { value = "true" }
  }
  assert {
    condition     = endswith(trimspace(coder_app.codex[0].command), "exec codex --dangerously-bypass-approvals-and-sandbox") && !module.claude_remote_control.enabled
    error_message = "The selected Codex launcher should receive the explicit bypass flag independently of Claude."
  }
}

run "codex_system_defaults_before_agent" {
  command = plan
  override_data {
    target = data.coder_parameter.coding_agents
    values = { value = "[\"codex\"]" }
  }
  override_data {
    target = data.coder_parameter.codex_skip_permissions[0]
    values = { value = "true" }
  }
  assert {
    condition     = startswith(local.codex_system_config_command, "printf '%s' '${filebase64("${path.module}/codex-system-config.sh")}' | base64 -d | sudo -n bash -s -- 'true'")
    error_message = "Opting in must supply the defaults helper with true for container startup."
  }
}

run "deselected_codex_cleans_system_defaults" {
  command = plan
  assert {
    condition     = startswith(local.codex_system_config_command, "printf '%s' '${filebase64("${path.module}/codex-system-config.sh")}' | base64 -d | sudo -n bash -s -- 'false'")
    error_message = "Deselecting Codex must remove template-owned defaults even though the installer no longer runs."
  }
}

run "codex_resume_skip_permissions" {
  command = plan
  override_data {
    target = data.coder_parameter.coding_agents
    values = { value = "[\"codex\"]" }
  }
  override_data {
    target = data.coder_parameter.codex_skip_permissions[0]
    values = { value = "true" }
  }
  override_data {
    target = data.coder_parameter.codex_resume[0]
    values = { value = "true" }
  }
  assert {
    condition     = endswith(trimspace(coder_app.codex[0].command), "exec codex resume --dangerously-bypass-approvals-and-sandbox")
    error_message = "The saved-session picker must honor the opt-in bypass flag too."
  }
}

run "codex_remote_control" {
  command = plan
  override_data {
    target = data.coder_parameter.coding_agents
    values = { value = "[\"codex\"]" }
  }
  override_data {
    target = data.coder_parameter.codex_remote_control[0]
    values = { value = "true" }
  }
  assert {
    condition     = length(coder_app.codex_remote_control) == 1 && coder_app.codex_remote_control[0].slug == "codex-pair" && strcontains(local.codex_remote_arguments, base64encode("project")) && strcontains(local.codex_remote_arguments, base64encode("/home/coder")) && local.coding_agent_directory == local.workspace_home && coder_agent.main.dir == local.workspace_home
    error_message = "Pairing must use this workspace name and the same home folder as Claude."
  }
  assert {
    condition     = length(module.codex[0].scripts) == 3
    error_message = "Codex must run prerequisites, CLI installation and the post-install checks/startup."
  }
}

run "remote_pairing_is_only_on_click" {
  command = plan
  override_data {
    target = data.coder_parameter.coding_agents
    values = { value = "[\"codex\"]" }
  }
  override_data {
    target = data.coder_parameter.codex_remote_control[0]
    values = { value = "true" }
  }
  assert {
    condition     = strcontains(local.codex_remote_startup, "python3 - start ") && !strcontains(local.codex_remote_startup, "python3 - pair ") && strcontains(coder_app.codex_remote_control[0].command, "python3 - pair ")
    error_message = "Startup must never generate pairing codes; only the user-opened button may pair."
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
  override_data {
    target = data.coder_parameter.codex_remote_control[0]
    values = { value = "true" }
  }
  assert {
    condition     = length(module.codex) == 0 && length(coder_app.codex) == 0 && length(data.coder_parameter.codex_resume) == 1 && length(coder_app.codex_remote_control) == 0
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
