<!-- claude-projects-attribution: {"github_login":"PatrikPavlin"} -->
## Problem and related issue

The console tests covered typical countdowns but not the exact points where the unit changes.

Closes #69

## Change and trade-offs

A table of cases for `formatCountdown`: one millisecond before and exactly at a minute, an hour and a day, plus 0, `NaN` and both infinities. Tests only.

## Verification

- `node --test tests/diagnostics.test.mjs` in `web`, Node 22.24: 11 pass.
- I changed each cutoff in `formatCountdown` by one step, and the rounding and the check for infinity. The new test caught each of the five.

## Compatibility and rollout

No effect on the console itself.

- [x] Regression coverage or explanation of why it is unnecessary
- [x] Documentation and changelog updated where relevant
- [x] Logs and fixtures contain no sensitive data

No changelog line, because nothing changes for users.
