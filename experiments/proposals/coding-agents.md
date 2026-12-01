# Optional coding agents and conditional settings

## Contribution record

- Experiment: [EXP-02](../TRACKER.md#exp-02-optional-coding-agents-and-ide-launchers).
- Status: design draft only; no implementation or runtime validation yet.
- Feature branch and upstream base: not created or selected yet. Start from freshly fetched upstream when implementation begins and record the full base revision here.
- Integration target: `fg-experimental`, then a pinned package consumed by the existing Canvas Migration template.
- Dependencies: no intended dependency on CloudCLI or FG Canvas infrastructure. Confirm the dependency boundary during implementation.
- Upstream issue/discussion and PR: not opened.
- Proposed title: `feat(freeform): add selectable coding agents and conditional settings`.

## Agreed scope

Allow selection of Claude Code, Codex and OpenCode, including multiple agents in one workspace. Use the Coder Registry modules for their supported capabilities. Show settings only for selected agents, and show Claude runner settings only when its self-hosted mode is selected. Keep CloudCLI as a separate optional switch, default off. Gemini CLI and Antigravity are deferred at the user's request.

Do not assume the modules expose equivalent controls: the reviewed Codex module installs/configures the CLI and needs a launcher; the reviewed OpenCode module offers standalone CLI and AgentAPI/task-reporting paths. Select and pin the module versions after verifying their current interfaces and runtime prerequisites. Avoid exposing every module variable in the workspace form; provide the settings needed for the selected mode and document advanced configuration separately.

Preserve existing saved Claude settings and parameter names/types during upgrades. Do not force authentication secrets into workspace form fields or overwrite user-managed agent configuration. The user completes authentication. Adding tools to Freeform does not change which agent the dashboard uses for automated migrations; that is separate downstream work.

## Acceptance evidence required

- Verify module prerequisites against the workspace image and installation/startup ordering.
- Test no-agent, single-agent and mixed selections; an unselected new agent must not gain an install/start pipeline or app.
- Test conditional visibility in Coder's real form, including Claude mode-specific settings. Terraform mocks alone do not validate saved parameter compatibility or the rendered form.
- Test upgrades from existing Claude remote-control and self-hosted-runner configurations without changing parameter types in place or resetting their intended mode.
- Verify terminal launch, project directory, user sign-in, configuration persistence, stop/start behavior and a small MCP/project interaction for each new agent.
- Test plain Freeform independently, then the combined FG Canvas derivative. Record CloudCLI compatibility separately; installing an agent does not prove CloudCLI can control it.

## Draft upstream PR description

## Short Summary (TL;DR)

Proposed: let Freeform users select Claude Code, Codex and OpenCode, and show only the workspace settings relevant to their selected agents. Consume Coder Registry modules while preserving existing Claude workspace configurations.

## The Issue

Freeform's agent integration currently centers on Claude, and its settings lengthen the workspace form even when users want another agent. Users also need to run more than one agent in a workspace for comparison or different tasks.

## How This PR Solves The Issue

The planned change adds agent selection and conditional parameter sections, using each module's actual capabilities. Claude-specific remote-control and self-hosted-runner modes remain specific to Claude. CloudCLI remains independently optional. Final behavior, module versions and defaults must be filled in after implementation.

## Manual Testing Instructions

Pending implementation. Cover each agent, mixed selections, actual conditional form behavior, user authentication, configuration persistence and existing-workspace upgrades. Verify both plain Freeform and downstream integration before recording results.

## Automated Testing Overview

Pending implementation. Add meaningful coverage for selection-to-module wiring and conditional parameter states, while keeping real-provider/form and runtime checks explicit.

## Release/Deployment Notes

Pending implementation and compatibility checks. This proposal does not add Gemini CLI or Antigravity and does not switch the downstream migration runner away from Claude.

Developed with assistance from [Codex](https://openai.com/codex/).
