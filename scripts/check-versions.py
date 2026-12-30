"""Check that every file a release touches names the version in the Helm chart."""
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CHART = "deploy/helm/sutra/Chart.yaml"
CI = ".github/workflows/ci.yml"
IMAGES = ".github/workflows/images.yml"

# Where each file names the version. The group is the version. A pattern that finds nothing is an
# error, so a reworded line cannot drop out of the check.
# The lookahead skips the user and password of a database URL, sutra:password@host.
IMAGE_TAG = r"\bsutra(?:-hello|-postgres)?:([\w.-]+)(?![\w.@-])"
PLACES = [
    (CHART, r"^version: *\"?([^\"\s]+)"),
    (CHART, r"^appVersion: *\"?([^\"\s]+)"),
    ("compose.yaml", IMAGE_TAG),
    ("compose.yaml", r"\bVERSION: *\"?([\w.-]+)"),
    ("mcp/server.json", r'"version": *"([^"]*)"'),
    ("mcp/server.json", r'/sutra-mcp:([^"]*)"'),
    ("mcp/cmd/sutra-mcp/main.go", r'Name: "sutra-mcp", Version: "([^"]*)"'),
    (CI, IMAGE_TAG),
    # The upgrade test starts from the previous release, so its version is a different one.
    (CI, r"^(?!.*\$PREVIOUS_SERVER).*\bgrep -Fx ([\w.-]+)"),
    (CI, r"\$image:([\w.-]+)"),
    (IMAGES, r"refs/tags/v([\w.-]+)"),
    (IMAGES, r"\bbundle=sutra-([\w.-]+)-linux-"),
    (IMAGES, r"\bgh release download v([\w.-]+)"),
    (IMAGES, IMAGE_TAG),
    (IMAGES, r'\bversion\)" = "([^"]*)"'),
    (IMAGES, r"\$name:([\w.-]+)"),
]


def find(path, pattern):
    """List the line number and version of each match in a file."""
    lines = (ROOT / path).read_text(encoding="utf-8").splitlines()
    return [(line_no, m[1]) for line_no, line in enumerate(lines, 1) for m in re.finditer(pattern, line)]


chart_version = find(*PLACES[0])
if not chart_version:
    sys.exit(f"{CHART}: no version found")
expected = chart_version[0][1]

checked = errors = 0
for path, pattern in PLACES:
    places = find(path, pattern)
    if not places:
        print(f"{path}: found no version with {pattern}, update scripts/check-versions.py")
        errors += 1
    for line_no, found in places:
        checked += 1
        if found != expected:
            print(f"{path}:{line_no}: expected version {expected}, found {found}")
            errors += 1
print(f"Checked {checked} places for version {expected}, {errors} errors")
sys.exit(bool(errors))
