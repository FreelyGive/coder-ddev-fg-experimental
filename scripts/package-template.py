#!/usr/bin/env python3
"""Build a deterministic, self-contained template archive without runtime state."""
import argparse
import gzip
import hashlib
import io
import json
from pathlib import Path
import subprocess
import tarfile


ROOT = Path(__file__).resolve().parent.parent
REPOSITORY = "https://github.com/FreelyGive/coder-ddev-fg-experimental.git"
COMMON = ["template.tf", "coding-agents.tf", "codex-system-config.sh", "codex-remote.py", "vscode-extensions.tf", "bashrc-symlink-guard.sh",
          "ssh-agent-setup.sh", "mkcert-setup.sh", ".terraform.lock.hcl", "README.md"]
MIGRATION = ["migration.tf", "migration_override.tf", "migration-setup.sh",
             "migration-session.py", "start-building-ui.sh", "MAINTAINERS.md"]
MODULES = ["claude-remote-control", "claude-self-hosted-runner", "docker-daemon"]


def tree_digest(files):
    digest = hashlib.sha256()
    for name, content in sorted(files.items()):
        digest.update((hashlib.sha256(content).hexdigest() + "  " + name + "\n").encode())
    return digest.hexdigest()


def collect(template):
    directory = ROOT / template
    if template == "canvas-migration" and (directory / "template.tf").read_bytes() != (ROOT / "freeform/template.tf").read_bytes():
        raise ValueError("Canvas base differs from Freeform; run make sync-shared.")
    if template == "canvas-migration" and (directory / "coding-agents.tf").read_bytes() != (ROOT / "freeform/coding-agents.tf").read_bytes():
        raise ValueError("Canvas coding agents differ from Freeform; run make sync-shared.")
    if template == "canvas-migration" and (directory / "codex-system-config.sh").read_bytes() != (ROOT / "freeform/codex-system-config.sh").read_bytes():
        raise ValueError("Canvas Codex defaults helper differs from Freeform; run make sync-shared.")
    if template == "canvas-migration" and (directory / "codex-remote.py").read_bytes() != (ROOT / "freeform/codex-remote.py").read_bytes():
        raise ValueError("Canvas Codex remote helper differs from Freeform; run make sync-shared.")
    paths = [directory / name for name in COMMON + (MIGRATION if template == "canvas-migration" else [])]
    for module in MODULES:
        canonical = ROOT / "modules" / module
        vendored = directory / "modules" / module
        expected = {p.relative_to(canonical) for p in canonical.rglob("*") if p.is_file()}
        actual = {p.relative_to(vendored) for p in vendored.rglob("*") if p.is_file()}
        if expected != actual:
            raise ValueError("Module file list differs; run make sync-shared: " + module)
        for name in sorted(expected):
            if (canonical / name).read_bytes() != (vendored / name).read_bytes():
                raise ValueError("Module differs; run make sync-shared: " + module)
            paths.append(vendored / name)
    for name in ["vscode-extensions.tf", "bashrc-symlink-guard.sh", "ssh-agent-setup.sh", "mkcert-setup.sh"]:
        if (directory / name).read_bytes() != (ROOT / "shared" / name).read_bytes():
            raise ValueError("Shared asset differs; run make sync-shared: " + name)
    files = {}
    for path in paths:
        if path.is_symlink() or any(part.is_symlink() for part in path.parents if part != ROOT.parent):
            raise ValueError("Template assets must not be symlinks: " + str(path))
        if path.suffix in {".tfstate", ".pem", ".key", ".pyc"} or path.name == ".env":
            raise ValueError("Runtime file in template assets: " + str(path))
        files[path.relative_to(directory).as_posix()] = path.read_bytes()
    return files


def build(template, output):
    files = collect(template)
    image_version = (ROOT / "VERSION").read_text().strip()
    # Coder's dynamic-parameter parser merges HCL overrides, but skips JSON overrides.
    files["release_override.tf"] = ('variable "image_version" {\n  default = ' + json.dumps(image_version) + '\n}\n').encode()
    base = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=ROOT, text=True).strip()
    dirty = subprocess.check_output(["git", "status", "--porcelain", "--", template, "freeform", "modules", "shared", "VERSION", "scripts/package-template.py"], cwd=ROOT, text=True).strip()
    provenance = {
        "schemaVersion": 1,
        "repository": REPOSITORY,
        "sourceCommit": None if dirty else base,
        "sourceBaseCommit": base,
        "sourceTreeSha256": tree_digest(files),
        "template": template,
        "freeformBaseSha256": hashlib.sha256(files["template.tf"]).hexdigest(),
        "imageVersion": image_version,
        "validation": "Local package; Coder runtime validation and promotion are separate.",
    }
    files["template-provenance.json"] = (json.dumps(provenance, indent=2) + "\n").encode()
    output = Path(output)
    # Fixed metadata makes the same bytes reproducible across machines and runs.
    with output.open("wb") as raw:
        with gzip.GzipFile(fileobj=raw, mode="wb", filename="", mtime=0) as compressed:
            with tarfile.open(fileobj=compressed, mode="w", format=tarfile.USTAR_FORMAT) as archive:
                for name, content in sorted(files.items()):
                    info = tarfile.TarInfo(name)
                    info.size = len(content)
                    info.mode = 0o644
                    archive.addfile(info, io.BytesIO(content))
    return provenance


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("template", choices=["freeform", "canvas-migration"])
    parser.add_argument("output", help="Output .tar.gz path (outside the template directory)")
    args = parser.parse_args()
    target = Path(args.output).resolve()
    if target.is_relative_to(ROOT / args.template):
        parser.error("The archive must be outside the source template directory.")
    try:
        print(json.dumps(build(args.template, target), indent=2))
    except (ValueError, OSError) as error:
        parser.exit(1, str(error) + "\n")
