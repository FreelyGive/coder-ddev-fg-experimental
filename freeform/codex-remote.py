#!/usr/bin/env python3
"""Start Codex Remote and register this workspace; pair only on a user click."""
import argparse
import json
import os
import socket
import time
from pathlib import Path
import subprocess
import uuid


class RpcError(RuntimeError):
    pass


class Client:
    """Use WebSocket over the daemon's private Unix socket, with no TCP listener."""

    def __enter__(self):
        import websocket

        codex_directory = Path(os.environ.get("CODEX_HOME", str(Path.home() / ".codex")))
        path = codex_directory / "app-server-control/app-server-control.sock"
        connection = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
        connection.settimeout(20)
        self.connection = None
        self.deadline = time.monotonic() + 60
        self.sequence = 0
        try:
            connection.connect(str(path))
            self.connection = websocket.create_connection(
                "ws://localhost/", socket=connection, timeout=20, suppress_origin=True,
            )
            self.call("initialize", {
                "clientInfo": {"name": "ddev_freeform_setup", "version": "1"},
                "capabilities": {"experimentalApi": True},
            })
            self.connection.send(json.dumps({"method": "initialized"}))
        except Exception as error:
            self.__exit__(None, None, None)
            connection.close()
            raise RpcError("Cannot connect to the Codex project service") from error
        return self

    def __exit__(self, *_):
        # Closing this client leaves the daemon and existing chats running.
        if self.connection is not None:
            try:
                self.connection.close(timeout=1)
            except OSError:
                pass

    def call(self, method, params):
        import websocket

        self.sequence += 1
        request_id = self.sequence
        try:
            self.connection.send(json.dumps({"id": request_id, "method": method, "params": params}))
        except websocket.WebSocketException as error:
            raise RpcError("Codex project request failed") from error
        while True:
            remaining = self.deadline - time.monotonic()
            if remaining <= 0:
                raise RpcError("Project setup timed out")
            self.connection.settimeout(min(20, remaining))
            try:
                raw = self.connection.recv()
            except websocket.WebSocketException as error:
                raise RpcError("Codex project connection failed") from error
            if not raw:
                raise RpcError("Codex project connection closed")
            message = json.loads(raw)
            if message.get("id") != request_id or "method" in message:
                continue
            if "error" in message:
                # Do not log full protocol responses or config contents.
                raise RpcError(f"{method} failed ({message['error'].get('code')})")
            return message["result"]


def ensure_project(client, name, directory, workspace_id):
    root = str(Path(directory).resolve(strict=True))
    cursor = None
    for _ in range(100):
        page = client.call("project/list", {"limit": 100, "cursor": cursor})
        for project in page["data"]:
            if any(item["path"] == root for item in project["roots"]):
                ensure_trust(client, root)
                return project, False
        cursor = page.get("nextCursor")
        if not cursor:
            break
    else:
        raise RpcError("Project list exceeded the setup limit")
    result = client.call("project/create", {
        "idempotencyKey": str(uuid.uuid5(uuid.NAMESPACE_URL, f"ddev-freeform:{workspace_id}:{root}")),
        "name": name, "roots": [{"path": root}],
    })
    ensure_trust(client, root)
    return result["project"], True


def ensure_trust(client, root):
    result = client.call("config/read", {"includeLayers": False, "cwd": root})
    existing = (result["config"].get("projects") or {}).get(root, {}).get("trust_level")
    if existing is None:
        client.call("config/value/write", {
            "keyPath": f"projects.{json.dumps(root)}.trust_level",
            "value": "trusted", "mergeStrategy": "upsert",
        })
    elif existing != "trusted":
        print("Existing folder trust choice retained. Confirm trust in Codex if prompted.")


def register(name, directory, workspace_id):
    with Client() as client:
        project, created = ensure_project(client, name, directory, workspace_id)
        print(f"Remote project {'created' if created else 'reused'}: {project['name']} ({directory})")


def quiet_command(*arguments, directory):
    return subprocess.run(
        ["codex", *arguments], cwd=directory, stdin=subprocess.DEVNULL,
        stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, timeout=45,
    ).returncode == 0


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("mode", choices=["start", "pair"])
    parser.add_argument("name")
    parser.add_argument("directory")
    parser.add_argument("workspace_id")
    args = parser.parse_args()
    # Startup must not fail the whole workspace while login is still pending.
    failure_status = 1 if args.mode == "pair" else 0
    if not Path(args.directory).is_dir():
        print(f"Project folder is not ready: {args.directory}. Reopen Codex Pair after setup finishes.")
        return failure_status
    try:
        if not quiet_command("login", "status", directory=args.directory):
            print("Sign in first: run codex login in the workspace terminal, then open Codex Pair.")
            return failure_status
        if not quiet_command("remote-control", "start", directory=args.directory):
            print("Remote control could not start. Run codex remote-control start in the workspace terminal for details.")
            return failure_status
    except (OSError, subprocess.TimeoutExpired):
        print("Codex is not ready. Wait for installation, then reopen Codex Pair.")
        return failure_status
    try:
        register(args.name, args.directory, args.workspace_id)
    except (RpcError, OSError, ImportError, ValueError, KeyError, TypeError):
        print(f"Automatic project setup unavailable. Add remote project {args.name!r} with folder {args.directory} in the app.")
    if args.mode == "pair":
        print("Enter the following short-lived code in your controlling app. Reopen Codex Pair if it expires.", flush=True)
        # Pairing codes go only to this user-opened terminal, never startup logs.
        try:
            return subprocess.run(["codex", "remote-control", "pair"], cwd=args.directory, timeout=45).returncode
        except (OSError, subprocess.TimeoutExpired):
            print("Pairing did not complete. Reopen Codex Pair to retry.")
            return 1
    print("Codex remote control started. Open Codex Pair when you need to connect a device.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
