#!/usr/bin/env python3
"""Audit Freeform dependency versions and update selected CLI pins."""
import argparse
import json
from pathlib import Path
import re
import sys
from urllib.parse import urljoin
from urllib.request import Request, urlopen

ROOT = Path(__file__).resolve().parents[1]
TOOLS = {
    "codex": ("coding-agents.tf", "codex_version", "@openai/codex"),
    "cloudcli": ("template.tf", "cloudcli_version", "@cloudcli-ai/cloudcli"),
}
VERSION = r"(?:0|[1-9][0-9]*)(?:\.(?:0|[1-9][0-9]*)){2}"


def metadata(url):
    request = Request(url, headers={"Accept": "application/json", "User-Agent": "Terraform/1.9.8 Freeform-version-audit"})
    with urlopen(request, timeout=12) as response:
        return json.load(response)


def check(tool, apply):
    filename, setting, package = TOOLS[tool]
    source = ROOT / "freeform" / filename
    generated = ROOT / "canvas-migration" / filename
    content = source.read_text()
    matches = list(re.finditer(rf'^\s*{setting}\s*=\s*"({VERSION})"\s*$', content, re.MULTILINE))
    if len(matches) != 1:
        raise ValueError(f"Expected one stable {setting} pin in {source}")
    pin = matches[0]
    current = pin.group(1)
    release = metadata(f"https://registry.npmjs.org/{package}/latest")
    latest = release["version"]
    if release["name"] != package or not re.fullmatch(VERSION, latest):
        raise ValueError(f"Unexpected stable release metadata for {package}")
    print(f"{tool}: pinned {current}, latest stable {latest}")
    if not apply or latest == current:
        return
    if tuple(map(int, latest.split("."))) < tuple(map(int, current.split("."))):
        raise ValueError(f"Refusing to downgrade {tool}")
    if generated.read_text() != content:
        raise ValueError(f"Review differences between {source} and {generated} before updating")
    updated = content[:pin.start(1)] + latest + content[pin.end(1):]
    source.write_text(updated)
    generated.write_text(updated)
    print("Updated Freeform and its generated Canvas copy. Review the diff and run make test-templates.")


def stable_latest(versions):
    stable = [v for v in versions if re.fullmatch(VERSION, v)]
    if not stable:
        raise ValueError("no stable numbered release found")
    return max(stable, key=lambda v: tuple(map(int, v.split("."))))


def blocks(path, kind):
    # Source inventory for this repository's top-level HCL block formatting.
    # Unrecognized declarations are left visible for the skill's manual review.
    pattern = rf'^{kind}\s+"([^"]+)"\s*\{{(.*?)^\}}'
    return re.findall(pattern, path.read_text(), re.MULTILINE | re.DOTALL)


def attribute(body, key):
    match = re.search(rf'^\s*{key}\s*=\s*"([^"]+)"', body, re.MULTILINE)
    return match.group(1) if match else None


def module_release(source):
    registry, address = source.split("/", 1)
    origin = f"https://{registry}/"
    endpoint = urljoin(origin, metadata(origin + ".well-known/terraform.json")["modules.v1"])
    data = metadata(urljoin(endpoint.rstrip("/") + "/", address + "/versions"))
    return stable_latest(v["version"] for mod in data["modules"] for v in mod["versions"])


def audit():
    errors = []
    def inspect(label, lookup):
        try:
            print(f"{label} — {lookup()}")
        except (OSError, KeyError, TypeError, ValueError) as error:
            print(f"{label} — lookup unavailable ({error})")
            errors.append(label)

    for tool in TOOLS:
        try:
            check(tool, False)
        except (OSError, KeyError, TypeError, ValueError) as error:
            print(f"{tool} — lookup unavailable ({error})")
            errors.append(tool)

    print("\nTerraform modules (source pins and published releases)")
    freeform = ROOT / "freeform"
    for path in sorted([*freeform.glob("*.tf"), *(freeform / "modules").rglob("*.tf")]):
        for name, body in blocks(path, "module"):
            source = attribute(body, "source") or "unresolved source"
            label = f"{path.relative_to(ROOT)} [{name}] {source}"
            if source.startswith("registry.coder.com/"):
                inspect(f"{label}, declared {attribute(body, 'version')}", lambda: module_release(source))
            else:
                print(f"{label} — review owning source")

    print("\nTerraform providers (locked vs published; review constraints before upgrading)")
    for source, body in blocks(freeform / ".terraform.lock.hcl", "provider"):
        declared = attribute(body, "version")
        constraints = attribute(body, "constraints") or "see required_providers"
        label = f"{source}, locked {declared} ({constraints})"
        if source.startswith("registry.terraform.io/"):
            address = source.split("/", 1)[1]
            inspect(label, lambda: metadata(f"https://registry.terraform.io/v1/providers/{address}")["version"])
        else:
            print(f"{label} — review provider registry")

    dockerfile = (ROOT / "image/Dockerfile").read_text()
    print(f"\nWorkspace image tag from VERSION: {(ROOT / 'VERSION').read_text().strip()}")
    for base in re.findall(r"^FROM (.+)$", dockerfile, re.MULTILINE):
        print(f"Base image: {base}")
    if "claude-code@latest" in dockerfile:
        inspect("Claude Code (Homebrew cask at image build), published",
                lambda: metadata("https://formulae.brew.sh/api/cask/claude-code@latest.json")["version"])
        print("Installed version: check claude --version inside the target workspace.")
    print("Review image/Dockerfile and workspace startup scripts for build-time packages, installers and floating dependencies.")
    return 1 if errors else 0


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--update", choices=TOOLS, help="update only this tool's source pin")
    args = parser.parse_args()
    if not args.update:
        return audit()
    try:
        check(args.update, True)
    except (OSError, ValueError, KeyError) as error:
        sys.exit(str(error))


if __name__ == "__main__":
    sys.exit(main())
