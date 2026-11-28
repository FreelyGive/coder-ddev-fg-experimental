import contextlib
import importlib.util
import io
from pathlib import Path
from types import SimpleNamespace
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location('session', Path(__file__).resolve().parents[1]/'migration-session.py')
session = importlib.util.module_from_spec(spec)
spec.loader.exec_module(session)

class SessionButton(unittest.TestCase):
    def run_button(self, names, choices):
        with patch.object(session.subprocess, 'run', return_value=SimpleNamespace(stdout=names)), patch.object(session.os, 'execvp') as attach, patch('builtins.input', side_effect=choices), contextlib.redirect_stdout(io.StringIO()) as output:
            session.main()
            return attach.call_args, output.getvalue()

    def test_no_migration_does_not_start_anything(self):
        call, output = self.run_button('workspace-default\n', [''])
        self.assertIsNone(call)
        self.assertIn('No migration session', output)

    def test_one_migration_attaches_exact_session(self):
        call, _ = self.run_button('workspace-default\ndashboard-migration-2\n', [])
        self.assertEqual(call.args, ('tmux', ['tmux','attach-session','-t','=dashboard-migration-2']))

    def test_multiple_sessions_require_valid_selection(self):
        call, _ = self.run_button('dashboard-migration-1\ndashboard-migration-2\n', ['bad','0','3','2'])
        self.assertEqual(call.args[1][-1], '=dashboard-migration-2')

    def test_cancel_does_not_attach(self):
        call, _ = self.run_button('dashboard-migration-1\ndashboard-migration-2\n', [''])
        self.assertIsNone(call)
