<!-- claude-projects-attribution: {"github_login":"PatrikPavlin"} -->
## Problem and related issue

A release version is typed by hand in seven files, and nothing checks that they agree. The MCP files were not in the checklist, and they stayed on beta.5 until #328.

Closes #156

## Change and trade-offs

- `scripts/check-versions.py` takes the version from the chart and compares it with `compose.yaml`, `mcp/server.json`, `mcp/cmd/sutra-mcp/main.go`, `ci.yml` and `images.yml`. An error names the file, the line, the expected and the found version.
- A line that is reworded so that the script no longer finds its version is an error too. Otherwise it would silently drop out of the check.
- The previous version in the upgrade test may differ. `compose.release.yaml` is left out.
- The script and its test run in the docs workflow. `RELEASING.md` names the command and the MCP files.

Not covered: names without the full version, such as `sutra-mcp:beta5` in CI or `SUTRA_BETA_6_SHA256`.

## Verification

- `python3 scripts/check-versions.py`: 19 places, 0 errors. On main before #328 it names the three beta.5 lines.
- `make test-python`: passes. The new test changes each place in turn on a temporary copy and checks the message.
- `python3 scripts/check-docs.py`: 0 errors.

## Compatibility and rollout

No effect on the server or the images.

- [x] Regression coverage or explanation of why it is unnecessary
- [x] Documentation and changelog updated where relevant
- [x] Logs and fixtures contain no sensitive data

No changelog line, because this is a check for maintainers.
