<!-- claude-projects-attribution: {"github_login":"PatrikPavlin"} -->
## Description

- **Legend:** a line above the timeline names the color of each phase, straight from `TIMING_SEGMENTS`.
- **Sorting:** Start, Total and Wait buttons in the toolbar. Start is the default, as today. Total and Wait put the longest first, and equal rows stay in start order. A bar keeps its place on the timeline, only the rows move.
- On a narrow screen the toolbar and the legend wrap.

The chosen order isn't saved: it goes back to Start when you open the tab again.

Fixes #61

| Dark | Phone, light |
|---|---|
| ![Waterfall sorted by wait, dark theme](https://raw.githubusercontent.com/PatrikPavlin/analysor/pr-screenshots/wide-dark.png) | ![Waterfall on a phone, light theme](https://raw.githubusercontent.com/PatrikPavlin/analysor/pr-screenshots/phone-light.png) |

## Type of change
- [x] New feature (non-breaking change which adds functionality)

## How Has This Been Tested?

- Three new unit tests for `sortRows`: each order, equal rows, and that the capture itself stays as it was.
- Checked with the sample capture in Chromium at 1280 and 375 px, in both themes, with all three orders.
- `npm run lint`, `check:theme`, `test:unit`, the browser type check and the six browser smoke tests pass. I didn't run the CLI and MCP suites.

- [x] Checked that no raw hex CSS colors were introduced

## Checklist:
- [x] My code follows the style guidelines of this project (SRP and Zero-Hex constraints)
- [x] I have performed a self-review of my own code
- [x] I have added a line to `CHANGELOG.md` under Unreleased
- [x] I have made corresponding changes to the documentation
- [x] My changes generate no new oxlint warnings
