"""Change each version on a temporary copy and check that the version checker names it."""
import re
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
FILES = [
    "scripts/check-versions.py",
    "deploy/helm/sutra/Chart.yaml",
    "compose.yaml",
    "mcp/server.json",
    "mcp/cmd/sutra-mcp/main.go",
    ".github/workflows/ci.yml",
    ".github/workflows/images.yml",
]
CURRENT = re.search(r"^version: (\S+)", (ROOT / FILES[1]).read_text(encoding="utf-8"), re.M)[1]
WRONG = "9.9.9-beta.1"


class CheckVersionsTest(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.root = Path(directory.name)
        for name in FILES:
            (self.root / name).parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(ROOT / name, self.root / name)

    def check(self):
        result = subprocess.run(
            [sys.executable, self.root / FILES[0]], capture_output=True, text=True
        )
        return result.returncode, result.stdout + result.stderr

    def test_the_repository_passes(self):
        code, output = self.check()
        self.assertEqual(code, 0, output)

    def test_each_wrong_version_is_named(self):
        places = 0
        for name in FILES[1:]:
            text = (ROOT / name).read_text(encoding="utf-8")
            for match in re.finditer(re.escape(CURRENT), text):
                line = text.count("\n", 0, match.start()) + 1
                if name.endswith("Chart.yaml") and text.splitlines()[line - 1].startswith("version:"):
                    continue  # The expected version itself, see the next test.
                places += 1
                with self.subTest(file=name, line=line):
                    changed = text[:match.start()] + WRONG + text[match.end():]
                    (self.root / name).write_text(changed, encoding="utf-8")
                    code, output = self.check()
                    self.assertEqual(code, 1, output)
                    self.assertIn(f"{name}:{line}: expected version {CURRENT}, found {WRONG}\n", output)
                    self.assertIn(", 1 errors", output)
            (self.root / name).write_text(text, encoding="utf-8")
        self.assertGreater(places, 15)

    def test_a_new_chart_version_names_every_other_place(self):
        chart = self.root / FILES[1]
        text = chart.read_text(encoding="utf-8")
        chart.write_text(text.replace(f"version: {CURRENT}", f"version: {WRONG}", 1), encoding="utf-8")
        code, output = self.check()
        self.assertEqual(code, 1, output)
        for name in FILES[1:]:
            self.assertRegex(output, rf"(?m)^{re.escape(name)}:\d+: expected version {WRONG}, found ")

    def test_the_previous_version_of_the_upgrade_test_may_differ(self):
        ci = self.root / ".github/workflows/ci.yml"
        text, changed = re.subn(
            r'("\$PREVIOUS_SERVER" version \| grep -Fx )\S+', r"\g<1>0.0.1",
            ci.read_text(encoding="utf-8"),
        )
        self.assertEqual(changed, 1)
        ci.write_text(text, encoding="utf-8")
        code, output = self.check()
        self.assertEqual(code, 0, output)

    def test_a_reworded_line_does_not_drop_out(self):
        main = self.root / "mcp/cmd/sutra-mcp/main.go"
        main.write_text("package main\n", encoding="utf-8")
        code, output = self.check()
        self.assertEqual(code, 1, output)
        self.assertIn("mcp/cmd/sutra-mcp/main.go: found no version", output)


if __name__ == "__main__":
    unittest.main()
