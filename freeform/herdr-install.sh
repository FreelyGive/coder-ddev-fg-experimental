#!/usr/bin/env bash
set -euo pipefail
umask 077

arch=$(uname -m)
case "$1:$arch" in
  tui:x86_64) sha=14d9e8bc8b4a9e0118d77c32266f76d461f09b40342eb23752960bd89f59929d ;;
  tui:aarch64) sha=17d7536f2da50859523680ef279dffcac8e4a235f4e46fe8da6c2ec44141897c ;;
  core:x86_64) sha=c2779a183d8dae5183e08a3492b7fcb24e95d5da26386428365a884a9c02066d ;;
  core:aarch64) sha=7ea2d4a3ed1d5b8b93331f72666aabf6e219dc73c1791a84ab4ff4a6ef93483d ;;
  *) echo "Unsupported Herdr selection or architecture: $1 $arch" >&2; exit 1 ;;
esac

if [[ $1 == tui ]]; then
  name=herdr
  version=0.9.5
  url="https://github.com/herdrdev/herdr/releases/download/v$version/herdr-linux-$arch"
else
  name=herdr-core
  version=0.1.23
  url="https://releases.herdr.dev/core/$version/herdr-core-linux-$arch.tar.gz"
fi

bin="$HOME/.local/bin"
dir="$HOME/.local/lib/freeform-herdr/$name"
mkdir -p "$bin" "$dir"
link_command() {
  local target="$bin/$1"
  if [[ -L $target && $(readlink "$target") == "$dir/$name" ]]; then
    return
  fi
  if [[ -e $target || -L $target ]]; then
    echo "Refusing to replace existing $target. Review it before enabling Herdr." >&2
    exit 1
  fi
  ln -s "$dir/$name" "$target"
}

# Verify the cached download on every start, including after a template upgrade.
cd "$dir"
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
if ! echo "$sha  download" | sha256sum --check --status 2>/dev/null; then
  curl -fsSL --proto '=https' --proto-redir '=https' --retry 2 --max-time 90 "$url" -o "$stage/download"
  echo "$sha  $stage/download" | sha256sum --check
  mv -f "$stage/download" download
fi

if [[ $1 == core ]]; then
  tar -xOzf download herdr-core > "$stage/$name"
else
  cp download "$stage/$name"
fi
chmod 700 "$stage/$name"
"$stage/$name" --version
mv -f "$stage/$name" "$name"
link_command "$name"
if [[ $1 == core ]]; then
  link_command hc
  cd "$HOME"
  "$bin/hc" server start
fi
