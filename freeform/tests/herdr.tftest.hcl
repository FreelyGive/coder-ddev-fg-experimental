mock_provider "coder" {
  mock_data "coder_workspace" {
    defaults = { start_count = 1, name = "demo", id = "test-id" }
  }
  mock_data "coder_parameter" {
    defaults = { value = "[]" }
  }
}
mock_provider "docker" {}

run "herdr_off" {
  command = plan
  assert {
    condition     = length(module.herdr_tui) == 0 && length(coder_app.herdr_tui) == 0 && length(coder_script.herdr_core) == 0
    error_message = "Herdr resources do not match the off selection."
  }
  assert {
    condition     = data.coder_parameter.enable_herdr_tui.default == "false" && data.coder_parameter.enable_herdr_core.default == "false"
    error_message = "Both runtimes must be opt-in."
  }
}

run "herdr_tui_only" {
  command = plan
  override_data {
    target = data.coder_parameter.enable_herdr_tui
    values = { value = "true" }
  }
  assert {
    condition     = length(module.herdr_tui) == 1 && length(coder_app.herdr_tui) == 1 && length(coder_script.herdr_core) == 0
    error_message = "Herdr resources do not match the tui_only selection."
  }
}

run "herdr_core_only" {
  command = plan
  override_data {
    target = data.coder_parameter.enable_herdr_core
    values = { value = "true" }
  }
  assert {
    condition     = length(module.herdr_tui) == 0 && length(coder_app.herdr_tui) == 0 && length(coder_script.herdr_core) == 1 && length(coder_app.connect_herdr) == 0
    error_message = "Herdr resources do not match the core_only selection."
  }
}

run "herdr_both" {
  command = plan
  override_data {
    target = data.coder_parameter.enable_herdr_tui
    values = { value = "true" }
  }
  override_data {
    target = data.coder_parameter.enable_herdr_core
    values = { value = "true" }
  }
  assert {
    condition     = length(module.herdr_tui) == 1 && length(coder_app.herdr_tui) == 1 && length(coder_script.herdr_core) == 1
    error_message = "Herdr resources do not match the both selection."
  }
  assert {
    condition     = coder_app.herdr_tui[0].share == "owner" && strcontains(coder_app.herdr_tui[0].command, "/herdr") && strcontains(coder_script.herdr_core[0].script, "set -- core")
    error_message = "The TUI needs its own owner terminal and Core must select its own installer mode."
  }
}

run "herdr_stopped" {
  command = plan
  override_data {
    target = data.coder_workspace.me
    values = { start_count = 0, name = "demo", id = "test-id" }
  }
  override_data {
    target = data.coder_parameter.enable_herdr_tui
    values = { value = "true" }
  }
  override_data {
    target = data.coder_parameter.enable_herdr_core
    values = { value = "true" }
  }
  assert {
    condition     = length(module.herdr_tui) == 0 && length(coder_app.herdr_tui) == 0 && length(coder_script.herdr_core) == 0
    error_message = "Herdr resources do not match the stopped selection."
  }
}

run "connect_herdr" {
  command = plan
  variables {
    herdr_portal_url = "https://connect.example.org"
  }
  override_data {
    target = data.coder_parameter.enable_herdr_core
    values = { value = "true" }
  }
  assert {
    condition     = length(coder_app.connect_herdr) == 1 && coder_app.connect_herdr[0].external && coder_app.connect_herdr[0].url == "https://connect.example.org/connect?workspace=test-id"
    error_message = "Connect Herdr must point to the configured portal and the immutable workspace ID."
  }
}

run "connect_herdr_without_core" {
  command = plan
  variables {
    herdr_portal_url = "https://connect.example.org"
  }
  assert {
    condition     = length(coder_app.connect_herdr) == 0
    error_message = "Only Core workspaces should offer Connect Herdr."
  }
}
