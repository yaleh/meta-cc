"""Regression checks for checkout-only Codex development configuration."""

import hashlib
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import tomllib
import unittest

REPO = Path(__file__).resolve().parents[2]


class CodexDevelopmentTest(unittest.TestCase):
    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory()
        self.addCleanup(self.temporary.cleanup)
        self.base = Path(self.temporary.name)
        self.root = self.base / 'checkout with "quotes"'
        self.script = self.root / "scripts/install/configure-codex-dev.py"
        self.script.parent.mkdir(parents=True)
        shutil.copyfile(REPO / "scripts/install/configure-codex-dev.py", self.script)
        self.config = self.root / ".codex/config.toml"
        self.home = self.base / "user"
        self.home.mkdir()
        self.user_files = [
            self.home / ".codex/config.toml",
            self.home / ".codex/plugins/cache/release/payload",
            self.home / ".local/share/meta-cc/bin/meta-cc-mcp",
        ]
        for path in self.user_files:
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text("formal installation sentinel\n")

    def run_configure(self, *extra):
        return subprocess.run(
            ["python3", str(self.script), *extra],
            cwd=self.script.parent,
            env={**os.environ, "HOME": str(self.home), "CODEX_HOME": str(self.home / ".codex")},
            capture_output=True, text=True, check=False,
        )

    def write_config(self, text):
        self.config.parent.mkdir(exist_ok=True)
        self.config.write_text(text)

    def test_checkout_paths_and_user_installation_isolation(self):
        before = {p: hashlib.sha256(p.read_bytes()).digest() for p in self.user_files}
        result = self.run_configure()
        self.assertEqual(result.returncode, 0, result.stderr)
        data = tomllib.loads(self.config.read_text())
        self.assertFalse(data["plugins"]["meta-cc@meta-cc-marketplace"]["enabled"])
        server = data["mcp_servers"]["meta-cc"]
        # The dev override is checkout-RELATIVE so a committed .codex/config.toml
        # never carries this machine's absolute checkout path.
        self.assertEqual(server["command"], "./plugin-src/bin/meta-cc-mcp")
        self.assertEqual(server["cwd"], ".")
        self.assertNotIn(str(self.root), self.config.read_text())
        self.assertEqual(server["args"], [])
        self.assertEqual(server["env"]["META_CC_HOST"], "codex")
        self.assertEqual(before, {p: hashlib.sha256(p.read_bytes()).digest() for p in self.user_files})

    def test_selfcheck_and_reversible_remove(self):
        self.assertEqual(self.run_configure().returncode, 0)
        configured = self.config.read_text()

        # --check is read-only and only passes when the staged binary exists.
        self.assertNotEqual(self.run_configure("--check").returncode, 0)
        binary = self.root / "plugin-src/bin/meta-cc-mcp"
        binary.parent.mkdir(parents=True)
        binary.write_text("#!/bin/sh\nexit 0\n")
        binary.chmod(0o755)
        self.assertEqual(self.run_configure("--check").returncode, 0)
        self.assertEqual(self.config.read_text(), configured)

        # --remove is the release-channel half: it deletes only the marked block.
        prefix = '# Personal setting\n[mcp_servers.other]\ncommand = "other"\n'
        self.config.write_text(prefix + self.config.read_text())
        self.assertEqual(self.run_configure("--remove").returncode, 0)
        self.assertEqual(self.config.read_text(), prefix)
        self.assertNotEqual(self.run_configure("--check").returncode, 0)

        # Switching back to dev restores the block around unrelated settings.
        self.assertEqual(self.run_configure().returncode, 0)
        self.assertTrue(self.config.read_text().startswith(prefix))

    def test_preserves_unrelated_settings_and_is_idempotent(self):
        prefix = '# Personal setting\n[mcp_servers.other]\ncommand = "other"\n'
        self.write_config(prefix)
        self.assertEqual(self.run_configure().returncode, 0)
        suffix = '\n[plugins."other@release"]\nenabled = true\n'
        self.config.write_text(self.config.read_text() + suffix)
        before = self.config.read_bytes()
        self.assertEqual(self.run_configure().returncode, 0)
        self.assertEqual(self.config.read_bytes(), before)
        self.assertTrue(self.config.read_text().startswith(prefix))
        self.assertTrue(self.config.read_text().endswith(suffix))

    def test_conflicting_or_invalid_config_is_not_overwritten(self):
        for text in [
            '[mcp_servers.meta-cc]\ncommand = "existing"\n',
            '[plugins."meta-cc@meta-cc-marketplace"]\nenabled = true\n',
            'invalid = [\n',
            '# BEGIN meta-cc Codex development\n',
        ]:
            with self.subTest(text=text):
                self.write_config(text)
                self.assertNotEqual(self.run_configure().returncode, 0)
                self.assertEqual(self.config.read_text(), text)

    def test_project_skills_resolve_to_canonical_sources(self):
        sources = REPO / "plugin-src/skills"
        for source in sources.iterdir():
            if (source / "SKILL.md").is_file():
                link = REPO / ".agents/skills" / source.name
                self.assertTrue(link.is_symlink(), str(link))
                self.assertEqual(link.resolve(), source.resolve())


if __name__ == "__main__":
    unittest.main()
