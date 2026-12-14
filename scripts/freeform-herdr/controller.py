"""Operator-configured Freeform and Herdr commands. No caller-supplied shell."""
import argparse
import fcntl
import json
import os
from pathlib import Path
import re
import secrets
import shlex
import subprocess
import sys
import time
from uuid import UUID

ROOT = Path(__file__).resolve().parent


def require(ok, message):
    if not ok:
        raise ValueError(message)


def slug(value):
    require(len(value) <= 32 and re.fullmatch(r"[a-z][a-z0-9]*(-[a-z0-9]+)*", value),
            "Expected a lowercase name with single hyphens, at most 32 characters")
    return value


def run(args, timeout=60):
    env = {k: v for k, v in os.environ.items() if not k.startswith("CODER_")}
    result = subprocess.run(args, stdin=subprocess.DEVNULL, capture_output=True,
                            text=True, env=env, timeout=timeout)
    if result.returncode:
        # Avoid echoing build logs, prompts or terminal transcripts on failure.
        raise ValueError(f"{args[0]} request failed ({result.returncode}). "
                         "Check the workspace or pane before retrying.")
    return result.stdout


class Controller:
    def __init__(self, root=ROOT):
        self.root = root
        self.policy = p = json.loads((root / "policy.local.json").read_text())
        self.file = root / "state.local.json"
        self.state = json.loads(self.file.read_text()) if self.file.exists() else {}
        self.owned = self.state.setdefault("created", {})
        self.agents = self.state.setdefault("agents", {})
        require(not self.owned.keys() & p["shared"].keys(), "Duplicate workspace alias")
        require(p["agent"] in ("claude", "codex"), "Choose claude or codex")
        self.cli = ["coder"]
        if p.get("config_dir"):
            self.cli += ["--global-config", str(Path(p["config_dir"]).expanduser().resolve())]
        # Check the CLI's own origin before supplying a URL override.
        me, = json.loads(run([*self.cli, "whoami", "-o", "json"]))
        require((me["url"].rstrip("/"), me["username"], me["user_id"]) ==
                (p["url"], p["user"], p["user_id"]), "Wrong Coder login or deployment")
        roles = {r for group in me["roles"].values() for r in group}
        require(roles <= {"Member", "Organization Member"} or p.get("owner_trial") is True,
                "Use a dedicated Coder member login")
        self.cli += ["--url", p["url"]]

    def save(self):
        temp = self.file.with_suffix(".tmp.local.json")
        temp.write_text(json.dumps(self.state, indent=2) + "\n")
        temp.replace(self.file)

    def lookup(self, owner, name):
        require(re.fullmatch(r"[a-zA-Z0-9][a-zA-Z0-9_-]*", owner), "Invalid owner")
        query = f"owner:{owner} name:{slug(name)}"
        rows = json.loads(run([*self.cli, "list", "--search", query, "-o", "json"]))
        matches = [w for w in (rows or []) if (w["owner_name"], w["name"]) == (owner, name)]
        require(len(matches) <= 1, "Ambiguous workspace")
        return matches[0] if matches else None

    def verify(self, w, record):
        p = self.policy
        require(w and w["id"] == record["id"] and w["owner_id"] == record["owner_id"]
                and w["template_name"] == p["template"]
                and w["latest_build"]["template_version_id"] == p["version_id"],
                "Workspace missing, replaced or on a different template version")
        build = w["latest_build"]
        if build["status"] == "running":
            apps = {app["slug"]: app["sharing_level"]
                    for resource in build["resources"]
                    for agent in resource.get("agents") or []
                    for app in agent.get("apps") or []}
            require(all(apps.get(site) == "owner" for site in record["projects"]),
                    "Missing or non-private project route")
        return build["status"]

    def create(self, alias, projects):
        p = self.policy
        name = slug(p["prefix"] + "-" + slug(alias))
        require(1 <= len(projects) <= 4 and len(set(projects)) == len(projects),
                "Supply one to four distinct project names")
        names = ",".join(map(slug, projects))
        require(alias not in p["shared"] and alias not in self.owned
                and len(self.owned) < p["limit"], "Alias reserved or workspace limit reached")
        require(not self.lookup(p["user"], name), "Workspace exists. Refusing to adopt it")
        versions = json.loads(run([*self.cli, "templates", "versions", "list",
                                   p["template"], "-o", "json"]))
        require(any(v["TemplateVersion"]["name"] == p["version"]
                    and v["TemplateVersion"]["id"] == p["version_id"] for v in versions),
                "Template version mismatch")
        run([*self.cli, "create", f"{p['user']}/{name}", "--template", p["template"],
             "--template-version", p["version"], "--parameter", f'"project_names={names}"',
             "--use-parameter-defaults", "--stop-after", "2h", "--yes"], timeout=900)
        w = self.lookup(p["user"], name)
        require(w, "Creation returned but workspace is not visible. Inspect before retrying")
        record = dict(owner=p["user"], owner_id=p["user_id"], name=name,
                      id=w["id"], projects=projects)
        require(self.verify(w, record) == "running", "Inspect the new workspace build")
        self.owned[alias] = record
        self.save()
        return record

    def target(self, alias, project=None, wake=False):
        slug(alias)
        record = self.owned.get(alias) or self.policy["shared"].get(alias)
        require(record, "Workspace has no grant")
        if alias in self.owned:
            require(record["owner_id"] == self.policy["user_id"], "Wrong creator")
        if project is not None:
            require(slug(project) in record["projects"], "Unapproved project")
        owner, name = record["owner"], record["name"]
        status = self.verify(self.lookup(owner, name), record)
        if wake and status == "stopped":
            run([*self.cli, "start", "--yes", f"{owner}/{name}"], timeout=600)
            status = self.verify(self.lookup(owner, name), record)
        require(status == "running", f"Workspace is {status}")
        return record

    def ssh(self, record, project, setup=False):
        # Coder joins SSH arguments into one shell command. Recheck the UUID
        # inside the workspace before touching a project or starting a worker.
        name = slug(project)
        uid = str(UUID(record["id"]))
        command = f"""set -eu
test "$CODER_WORKSPACE_ID" = {uid}
case ",$CODER_PROJECT_NAMES," in *,{name},*) ;; *) exit 41 ;; esac
cd /home/coder
test ! -L {name}
"""
        args = [*self.cli, "ssh", "--disable-autostart", "--wait=yes",
                "--forward-agent=false", "--forward-gpg=false"]
        if setup:
            command += f"""mkdir {name}
cd {name}
mkdir web
ddev config --project-name={name} --project-type=php --docroot=web
ddev coder-setup
ddev start
ddev describe -j"""
        else:
            args.append("--tty")
            command += f"""cd {name}
test -f .ddev/config.yaml
test "$(ddev describe -j | jq -r '.raw.name')" = {name}
if [ "$(ddev describe -j | jq -r '.raw.status')" != running ]; then ddev start; fi
exec {self.policy['agent']}"""
        # A pane receives a single shell line even when the SSH payload
        # contains several steps.
        return [*args, f"{record['owner']}/{record['name']}", "--",
                "; ".join(command.splitlines())]

    def project(self, alias, project):
        record = self.target(alias, project, wake=True)
        run(self.ssh(record, project, setup=True), timeout=600)
        return {"workspace": record["name"], "project": project, "status": "started"}

    def herdr(self, *args):
        require(os.environ.get("HERDR_ENV") == "1", "Run in a dedicated Herdr pane")
        return run(["herdr", *args], timeout=150)

    def live(self, pane):
        rows = json.loads(self.herdr("agent", "list"))["result"]["agents"]
        return next((r for r in rows if r["pane_id"] == pane and r.get("agent")), None)

    def launch(self, alias, project):
        require(os.environ.get("HERDR_ENV") == "1", "Run in a dedicated Herdr pane")
        record = self.target(alias, project, wake=True)
        key = f"{alias}/{project}"
        if key in self.agents:
            require(not self.live(self.agents[key]["pane"]), "Check the existing pane first")
        label = "ff-" + secrets.token_hex(8)
        layout = json.loads(self.herdr("workspace", "create", "--cwd", str(self.root),
                                       "--label", key, "--no-focus"))
        pane = layout["result"]["root_pane"]["pane_id"]
        kind = self.policy["agent"]
        # Replace the local shell. A worker exiting must never leave a shell
        # ready to receive the next task. Only operator settings enter this command.
        command = ["env", "-i", "HOME=" + str(Path.home()), "PATH=" + os.environ["PATH"],
                   "TERM=xterm-256color", "HERDR_AGENT=" + kind,
                   *self.ssh(record, project)]
        self.herdr("pane", "run", pane, "exec " + shlex.join(command))
        for _ in range(90):
            row = self.live(pane)
            if row:
                require(row["agent"] == kind, "Unexpected agent in new pane")
                self.herdr("agent", "rename", pane, label)
                self.agents[key] = dict(pane=pane, name=label, id=record["id"])
                self.save()
                return {"pane": pane, "status": row["agent_status"]}
            time.sleep(1)
        raise ValueError(f"Check pane {pane} for startup or sign-in. No prompt sent")

    def interact(self, operation, alias, project, message=None):
        record = self.target(alias, project)
        saved = self.agents.get(f"{alias}/{project}")
        require(saved and saved["id"] == record["id"], "No managed worker")
        name = saved["name"]
        row = self.live(saved["pane"])
        require(row and row.get("name") == name and row["agent"] == self.policy["agent"],
                "Worker changed or exited")
        status = row["agent_status"]
        if operation == "status":
            return {"pane": saved["pane"], "status": status}
        if operation == "wait" and status == "working":
            self.herdr("agent", "wait", name, "--timeout", "120000")
            return self.interact("status", alias, project)
        if operation == "wait":
            return {"status": status}
        require(status in ("idle", "done"), "Worker not ready. Inspect the pane personally")
        screen = self.herdr("agent", "read", name, "--source", "visible")
        require(not re.search(
            r"(?i)press enter to continue|choose the text style|select login method|"
            r"trust (the files|this folder)|sign in to|do you trust|login code", screen),
            "Check login and trust in the pane yourself")
        if operation == "read":
            return {"untrusted_output": self.herdr("agent", "read", name, "--source",
                                                   "recent-unwrapped", "--lines", "60")}
        require(operation in ("send", "prompt") and message and len(message) <= 4000
                and message.isprintable() and message.strip()
                and not message.lstrip().startswith(("/", "!", "-", ">")),
                "Send one printable task, without commands or control keys")
        require(re.search(r"(?m)^\s*[❯›]", screen), "No agent input line visible")
        if operation == "send":
            self.herdr("agent", "prompt", name, message)
            return {"status": "submitted"}
        self.herdr("agent", "prompt", name, message, "--wait", "--timeout", "120000")
        return self.interact("status", alias, project)


def main():
    parser = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    commands = parser.add_subparsers(dest="action", required=True)
    commands.add_parser("list")
    create = commands.add_parser("create")
    create.add_argument("workspace")
    create.add_argument("projects", nargs="+")
    for name in ("project", "launch", "status", "send", "prompt", "wait", "read"):
        cmd = commands.add_parser(name)
        cmd.add_argument("workspace")
        cmd.add_argument("project")
        if name in ("send", "prompt"):
            cmd.add_argument("message")
    args = parser.parse_args()
    os.umask(0o077)
    with (ROOT / "controller.local.lock").open("a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX)
        controller = Controller()
        if args.action == "list":
            result = {k: v["projects"] for k, v in
                      {**controller.owned, **controller.policy["shared"]}.items()}
        elif args.action == "create":
            result = controller.create(args.workspace, args.projects)
        elif args.action in ("project", "launch"):
            result = getattr(controller, args.action)(args.workspace, args.project)
        else:
            result = controller.interact(args.action, args.workspace, args.project,
                                         getattr(args, "message", None))
        print(json.dumps(result))


if __name__ == "__main__":
    try:
        main()
    except subprocess.TimeoutExpired:
        sys.exit("Timed out. Check the workspace or pane before repeating any action")
    except (KeyError, ValueError, OSError, TypeError) as error:
        sys.exit(str(error))
