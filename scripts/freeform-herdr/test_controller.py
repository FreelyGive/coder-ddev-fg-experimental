import json
import os
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import controller as api


class ControllerTest(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        self.policy = dict(url="https://example.test", user="member", user_id="u",
                           template="freeform", version="1", version_id="v",
                           prefix="trial", limit=1, agent="claude", shared={})
        self.me = dict(url=self.policy["url"], username="member", user_id="u", roles={})
        self.app = dict(slug="one", sharing_level="owner")
        resources = [dict(agents=[dict(apps=[self.app, dict(slug="two", sharing_level="owner")])])]
        self.build = dict(status="running", template_version_id="v", resources=resources)
        self.ws = dict(id="af291cdc-79f5-49c3-a589-0db00265b91a", owner_name="member",
                       owner_id="u", name="trial-dev", template_name="freeform",
                       latest_build=self.build)
        self.record = dict(owner="member", owner_id="u", name="trial-dev",
                           id=self.ws["id"], projects=["one", "two"])
        self.run = self.enterContext(patch.object(api, "run", return_value=json.dumps([self.me])))
        self.controller = self.load()
        self.controller.owned["dev"] = self.record
        self.lookup = self.enterContext(patch.object(self.controller, "lookup", return_value=self.ws))

    def load(self):
        (self.root / "policy.local.json").write_text(json.dumps(self.policy))
        return api.Controller(self.root)

    def test_wrong_origin_account_or_privileges(self):
        for change in [dict(url="https://other.test"), dict(user_id="other"),
                       dict(roles={"*": ["Owner"]}), dict(roles={"org": ["Administrator"]})]:
            self.run.return_value = json.dumps([{**self.me, **change}])
            with self.assertRaises(ValueError):
                self.load()

    def test_create_uses_one_csv_parameter_and_saves_uuid(self):
        self.controller.owned.clear()
        self.lookup.side_effect = [None, self.ws]
        self.run.side_effect = [json.dumps([dict(TemplateVersion=dict(name="1", id="v"))]), ""]
        self.controller.create("dev", ["one", "two"])
        self.assertIn('"project_names=one,two"', self.run.call_args.args[0])
        self.run.side_effect = None
        self.assertEqual(self.load().owned["dev"], self.record)
        with self.assertRaises(ValueError):
            self.controller.create("next", ["three"])

    def test_no_adoption_or_arbitrary_workspace(self):
        self.controller.owned.clear()
        with self.assertRaises(ValueError):
            self.controller.create("dev", ["one"])
        with self.assertRaises(ValueError):
            self.controller.target("dev", "one")
        self.lookup.assert_called_once()

    def test_explicit_share_revocation(self):
        self.controller.owned.clear()
        self.policy["shared"]["shared"] = dict(self.record, owner="other", owner_id="x")
        self.controller.policy["shared"] = self.policy["shared"]
        self.ws.update(owner_name="other", owner_id="x")
        self.controller.target("shared", "one")
        self.controller.policy["shared"].clear()
        with self.assertRaises(ValueError):
            self.controller.target("shared", "one")

    def test_replaced_workspace_wrong_owner_or_version(self):
        for change in [dict(id="new"), dict(owner_id="new"), dict(template_name="another"),
                       dict(latest_build=dict(self.build, template_version_id="other"))]:
            self.lookup.return_value = dict(self.ws, **change)
            with self.assertRaises(ValueError):
                self.controller.project("dev", "one")

    def test_private_routes_required(self):
        self.app["sharing_level"] = "authenticated"
        with self.assertRaises(ValueError):
            self.controller.target("dev", "one")

    def test_invalid_or_unreserved_projects(self):
        for project in ("", "../one", "three", "one;id", "--flag", "one\ntwo"):
            with self.assertRaises(ValueError):
                self.controller.project("dev", project)
        self.lookup.assert_not_called()

    def test_ssh_checks_uuid_and_never_overwrites(self):
        self.controller.project("dev", "one")
        args = self.run.call_args.args[0]
        self.assertIn("--disable-autostart", args)
        self.assertIn("--forward-agent=false", args)
        self.assertIn("member/trial-dev", args)
        self.assertIn(self.ws["id"], args[-1])
        self.assertIn("mkdir one;", args[-1])
        self.assertIn("ddev coder-setup", args[-1])
        self.assertNotIn("mkdir -p", args[-1])

    def test_no_herdr_no_wake(self):
        with patch.dict(os.environ, HERDR_ENV=""):
            with self.assertRaises(ValueError):
                self.controller.launch("dev", "one")
        self.lookup.assert_not_called()

    def worker(self):
        self.controller.agents["dev/one"] = dict(id=self.ws["id"], pane="w7:p3", name="ff-test")
        self.row = dict(name="ff-test", pane_id="w7:p3", agent="claude", agent_status="idle")
        self.herdr = self.enterContext(patch.object(self.controller, "herdr"))
        self.screen = "❯ "
        def respond(group, action, *args):
            if action == "list":
                return json.dumps(dict(result=dict(agents=[self.row])))
            if action == "read":
                return self.screen if "visible" in args else "RESULT ok"
            if action == "prompt":
                self.row["agent_status"] = "done"
        self.herdr.side_effect = respond

    def test_launch_gets_returned_pane_and_replaces_shell(self):
        with patch.dict(os.environ, HERDR_ENV="1"), patch.object(self.controller, "herdr") as h:
            h.side_effect = [json.dumps(dict(result=dict(root_pane=dict(pane_id="w7:p3")))),
                             "", json.dumps(dict(result=dict(agents=[
                                 dict(pane_id="w7:p3", agent="claude", agent_status="blocked")]))), ""]
            self.assertEqual(self.controller.launch("dev", "one")["status"], "blocked")
            command = h.call_args_list[1].args
            self.assertEqual(command[:3], ("pane", "run", "w7:p3"))
            self.assertTrue(command[3].startswith("exec env -i "))
            self.assertIn("--tty", command[3])
            self.assertEqual(h.call_args.args[:3], ("agent", "rename", "w7:p3"))

    def test_replaced_or_busy_worker_receives_nothing(self):
        self.worker()
        for change in [dict(agent_status="blocked"), dict(agent_status="working"),
                       dict(agent_status="unknown"), dict(name="different"), dict(agent="codex")]:
            with patch.dict(self.row, change), self.assertRaises(ValueError):
                self.controller.interact("prompt", "dev", "one", "go")
        self.assertTrue(all(call.args == ("agent", "list") for call in self.herdr.call_args_list))

    def test_no_keys_commands_or_setup(self):
        self.worker()
        for text in ("!echo x", "/exit", "a\nb", "x\x1b", "--help"):
            with self.assertRaises(ValueError):
                self.controller.interact("prompt", "dev", "one", text)
        self.screen = "❯ Do you trust this folder?"
        with self.assertRaises(ValueError):
            self.controller.interact("prompt", "dev", "one", "task")
        self.assertNotIn("prompt", [c.args[1] for c in self.herdr.call_args_list])

    def test_task_reply(self):
        self.worker()
        result = self.controller.interact("prompt", "dev", "one", "report status")
        self.assertEqual(result["status"], "done")
        self.herdr.assert_any_call("agent", "prompt", "ff-test", "report status",
                                   "--wait", "--timeout", "120000")
        self.assertEqual(self.controller.interact("read", "dev", "one"),
                         {"untrusted_output": "RESULT ok"})

    def test_concurrent_submit_does_not_wait_or_claim_completion(self):
        self.worker()
        self.assertEqual(self.controller.interact("send", "dev", "one", "inspect"),
                         {"status": "submitted"})
        self.herdr.assert_called_with("agent", "prompt", "ff-test", "inspect")

    def test_wait_checks_identity_again(self):
        self.worker()
        self.row["agent_status"] = "working"
        self.herdr.side_effect = [
            json.dumps(dict(result=dict(agents=[self.row]))), "",
            json.dumps(dict(result=dict(agents=[dict(self.row, name="replacement")])))]
        with self.assertRaises(ValueError):
            self.controller.interact("wait", "dev", "one")

    def test_wake_revalidates_workspace(self):
        self.lookup.side_effect = [
            dict(self.ws, latest_build=dict(self.build, status="stopped")),
            dict(self.ws, id="replacement")]
        with self.assertRaises(ValueError):
            self.controller.project("dev", "one")
        self.assertIn("start", self.run.call_args.args[0])
