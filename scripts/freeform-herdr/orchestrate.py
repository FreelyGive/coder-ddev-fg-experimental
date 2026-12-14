# /// script
# requires-python = ">=3.10"
# dependencies = ["mcp==1.30.0"]
# ///
"""Run the restricted Claude coordinator, or its single stdio MCP tool."""
import json
import os
from pathlib import Path
import subprocess
import sys
from typing import Literal

from mcp.server.fastmcp import FastMCP

ROOT = Path(__file__).resolve().parent
server = FastMCP("freeform")


@server.tool()
def coordinate(action: Literal["list", "create", "project", "launch", "status",
                               "send", "prompt", "wait", "read"], workspace: str = "",
               project: str = "", projects: list[str] | None = None,
               message: str = "") -> dict:
    """Use a workspace alias. create reserves projects. project creates one DDEV
    project. launch starts a worker. prompt sends one task and waits. send submits without waiting. status,
    wait and read address the same workspace and project. list shows grants."""
    args = [action]
    if action == "create":
        args.extend([workspace, *(projects or [])])
    elif action != "list":
        args.extend([workspace, project])
        if action in ("send", "prompt"):
            args.append(message)
    result = subprocess.run([sys.executable, "-I", str(ROOT / "controller.py"), *args],
                            stdin=subprocess.DEVNULL, text=True, capture_output=True)
    if result.returncode:
        return {"error": result.stderr.strip()[:500]}
    return json.loads(result.stdout)


def launch():
    if os.environ.get("HERDR_ENV") != "1":
        sys.exit("Start a dedicated Herdr session and run this in its local pane")
    config = {"mcpServers": {"freeform": {"command": sys.executable,
                                         "args": ["-I", str(Path(__file__).resolve()), "serve"]}}}
    os.chdir(ROOT)
    os.execvp("claude", ["claude", "--restricted", "--tools", "",
                        "--disable-slash-commands", "--strict-mcp-config",
                        "--mcp-config", json.dumps(config), "--permission-mode", "dontAsk",
                        "--allowedTools", "mcp__freeform__coordinate",
                        "--system-prompt", (ROOT / "SKILL.md").read_text()])


if __name__ == "__main__":
    if sys.argv[1:] == ["serve"]:
        server.run(transport="stdio")
    else:
        launch()
