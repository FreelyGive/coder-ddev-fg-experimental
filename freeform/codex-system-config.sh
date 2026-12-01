#!/usr/bin/env bash
# Run inside the workspace before the Coder agent starts, including on deselection.
set -euo pipefail

enabled=${1:?Expected true or false}
config_dir=${2:-/etc/codex}
case "$enabled" in
  true|false) ;;
  *) echo "Expected true or false" >&2; exit 1 ;;
esac
config="$config_dir/config.toml"
managed_content='# Managed by DDEV Freeform: Codex permission defaults.
default_permissions = ":danger-full-access"
approval_policy = "never"'

# Do not overwrite another administrator's configuration or follow symlinks.
if [ -L "$config_dir" ] || [ -L "$config" ]; then
  if [ "$enabled" = true ]; then
    echo "Refusing to manage symlinked Codex system configuration." >&2
    exit 1
  fi
  echo "Preserving independently managed Codex system configuration symlink."
  exit 0
fi
if [ -e "$config" ] && ! cmp -s "$config" <(printf '%s\n' "$managed_content"); then
  if [ "$enabled" = true ]; then
    echo "Codex system configuration already exists and is not template-owned; leaving it unchanged." >&2
    exit 1
  fi
  echo "Preserving independently managed Codex system configuration."
  exit 0
fi

if [ "$enabled" = true ]; then
  mkdir -p "$config_dir"
  temporary=$(mktemp "$config_dir/.freeform-config.XXXXXX")
  trap 'rm -f -- "$temporary"' EXIT
  printf '%s\n' "$managed_content" > "$temporary"
  chmod 0644 "$temporary"
  mv -f -- "$temporary" "$config"
  echo "Codex system defaults: full access, no approval prompts. User and client overrides still apply."
else
  rm -f -- "$config"
  echo "Template-managed Codex full-access defaults removed; user and chat settings are unchanged."
fi
