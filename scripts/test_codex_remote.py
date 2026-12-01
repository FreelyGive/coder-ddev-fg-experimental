"""Check pairing lifecycle and idempotent project/trust setup without a login."""
import contextlib
import importlib.util
import io
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch, Mock


spec = importlib.util.spec_from_file_location(
    "codex_remote", Path(__file__).resolve().parents[1] / "freeform/codex-remote.py",
)
remote = importlib.util.module_from_spec(spec)
spec.loader.exec_module(remote)


class ProjectClient:
    def __init__(self, projects=None, trust=None):
        self.projects = projects or []
        self.trust = trust
        self.calls = []

    def call(self, method, params):
        self.calls.append((method, params))
        if method == "project/list":
            return {"data": self.projects}
        if method == "project/create":
            project = {"id": "project-id", "name": params["name"], "roots": params["roots"]}
            self.projects.append(project)
            return {"project": project}
        if method == "config/read":
            return {"config": {"projects": {params["cwd"]: {"trust_level": self.trust}}}}
        if method == "config/value/write":
            self.trust = params["value"]
            return {}
        raise AssertionError(method)


class ProjectTests(unittest.TestCase):
    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory()
        self.addCleanup(self.temporary.cleanup)
        self.root = str(Path(self.temporary.name).resolve())

    def test_create_name_root_and_trust_then_reuse(self):
        client = ProjectClient()
        project, created = remote.ensure_project(client, "workspace-name", self.root, "workspace-id")
        self.assertTrue(created)
        self.assertEqual(project["name"], "workspace-name")
        self.assertEqual(project["roots"], [{"path": self.root}])
        self.assertEqual(client.trust, "trusted")
        reused, created = remote.ensure_project(client, "workspace-name", self.root, "workspace-id")
        self.assertFalse(created)
        self.assertEqual(reused["id"], project["id"])
        self.assertEqual(sum(m == "project/create" for m, _ in client.calls), 1)
        self.assertEqual(sum(m == "config/value/write" for m, _ in client.calls), 1)

    def test_existing_name_and_explicit_untrusted_choice_are_preserved(self):
        client = ProjectClient([{"id": "manual", "name": "My project", "roots": [{"path": self.root}]}], "untrusted")
        with contextlib.redirect_stdout(io.StringIO()):
            project, created = remote.ensure_project(client, "workspace-name", self.root, "workspace-id")
        self.assertFalse(created)
        self.assertEqual(project["name"], "My project")
        self.assertFalse(any(m in ("project/create", "config/value/write") for m, _ in client.calls))

    def test_registration_key_is_stable_across_retries(self):
        keys = []
        for _ in range(2):
            client = ProjectClient()
            remote.ensure_project(client, "workspace-name", self.root, "workspace-id")
            keys.extend(p["idempotencyKey"] for m, p in client.calls if m == "project/create")
        self.assertEqual(keys[0], keys[1])

    def test_reuse_project_on_later_page(self):
        client = ProjectClient()
        original_call = client.call
        def call(method, params):
            if method == "project/list":
                if params.get("cursor") is None:
                    return {"data": [], "nextCursor": "next"}
                return {"data": [{"id": "manual", "name": "Existing", "roots": [{"path": self.root}]}]}
            return original_call(method, params)
        client.call = call
        _, created = remote.ensure_project(client, "workspace-name", self.root, "workspace-id")
        self.assertFalse(created)


class LifecycleTests(unittest.TestCase):
    def run_mode(self, mode, logged_in=True, project_error=None):
        with tempfile.TemporaryDirectory() as directory:
            with patch("sys.argv", ["codex-remote.py", mode, "workspace", directory, "workspace-id"]), \
                 patch.object(remote, "quiet_command", side_effect=[logged_in, True]) as quiet, \
                 patch.object(remote, "register", side_effect=project_error) as register, \
                 patch.object(remote.subprocess, "run", return_value=Mock(returncode=0)) as run, \
                 contextlib.redirect_stdout(io.StringIO()) as output:
                result = remote.main()
        return result, quiet, register, run, output.getvalue()

    def test_start_never_generates_pairing_code(self):
        result, quiet, register, run, _ = self.run_mode("start")
        self.assertEqual(result, 0)
        self.assertEqual(quiet.call_args_list[1].args, ("remote-control", "start"))
        register.assert_called_once()
        run.assert_not_called()

    def test_click_starts_and_pairs(self):
        result, quiet, register, run, _ = self.run_mode("pair")
        self.assertEqual(result, 0)
        self.assertEqual(quiet.call_args_list[1].args, ("remote-control", "start"))
        register.assert_called_once()
        run.assert_called_once()
        self.assertEqual(run.call_args.args[0], ["codex", "remote-control", "pair"])
        self.assertEqual(run.call_args.kwargs["timeout"], 45)

    def test_pending_login_defers_startup(self):
        result, quiet, register, run, output = self.run_mode("start", logged_in=False)
        self.assertEqual(result, 0)
        quiet.assert_called_once()
        self.assertEqual(quiet.call_args.args, ("login", "status"))
        register.assert_not_called()
        run.assert_not_called()
        self.assertIn("codex login", output)

    def test_project_failure_does_not_prevent_pairing(self):
        result, _, _, run, output = self.run_mode("pair", project_error=remote.RpcError("unsupported"))
        self.assertEqual(result, 0)
        self.assertIn("Add remote project", output)
        run.assert_called_once()


if __name__ == "__main__":
    unittest.main()
