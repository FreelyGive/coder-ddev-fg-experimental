import importlib.util
import json
from pathlib import Path
import tarfile
import tempfile
import unittest

spec = importlib.util.spec_from_file_location("package_template", Path(__file__).with_name("package-template.py"))
package = importlib.util.module_from_spec(spec)
spec.loader.exec_module(package)


class PackageTests(unittest.TestCase):
    def test_reproducible_self_contained_release(self):
        with tempfile.TemporaryDirectory() as directory:
            first = Path(directory) / "first.tar.gz"
            second = Path(directory) / "second.tar.gz"
            package.build("canvas-migration", first)
            package.build("canvas-migration", second)
            self.assertEqual(first.read_bytes(), second.read_bytes())
            with tarfile.open(first) as archive:
                files = {m.name: archive.extractfile(m).read() for m in archive.getmembers()}
                self.assertTrue(all(m.isfile() and m.mtime == 0 for m in archive.getmembers()))
            provenance = json.loads(files.pop("template-provenance.json"))
            self.assertEqual(provenance["sourceTreeSha256"], package.tree_digest(files))
            self.assertEqual(files["template.tf"], (package.ROOT / "freeform/template.tf").read_bytes())
            self.assertIn("migration_override.tf", files)
            self.assertEqual(files["codex-remote.py"], (package.ROOT / "freeform/codex-remote.py").read_bytes())
            self.assertEqual(files["codex-system-config.sh"], (package.ROOT / "freeform/codex-system-config.sh").read_bytes())
            self.assertIn(".terraform.lock.hcl", files)
            self.assertNotIn("release_override.tf.json", files)
            self.assertEqual(files["release_override.tf"].decode(),
                             'variable "image_version" {\n  default = ' + json.dumps(provenance["imageVersion"]) + '\n}\n')
            self.assertFalse(any(".terraform/" in p or ".tfstate" in p or p.startswith("tests/") for p in files))

    def test_generic_freeform_does_not_include_migration(self):
        files = package.collect("freeform")
        self.assertNotIn("migration_override.tf", files)
        self.assertNotIn("migration-setup.sh", files)


if __name__ == "__main__":
    unittest.main()
