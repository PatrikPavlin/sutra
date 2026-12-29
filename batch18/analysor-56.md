<!-- claude-projects-attribution: {"github_login":"PatrikPavlin"} -->
## Description

Each keystroke in the request search filtered the whole list in one go. With 5,000 requests of about 21,600 characters the page didn't react until that was done.

The search now runs in slices of about 10 ms. The browser handles input and paints between them, and a new keystroke stops the search that is still running. The last list stays until the new one is complete. Filters without a search text still apply at once.

Fixes #56

**Before and after**, production build in Chromium, 5,000 requests, typing three words at 120 ms per key, two runs each:

| | before | after |
|---|---|---|
| Key press to paint, median | 125 and 149 ms | 14 ms |
| Key press to paint, longest | 178 and 182 ms | 25 and 24 ms |
| Tasks over 50 ms | 21 | 0 |
| Complete list shown after | 74 to 127 ms | 99 to 187 ms |

The complete list comes up to about 60 ms later, because the browser gets its turn in between.

**Memory:** no text is kept, so memory use doesn't change. I also tried preparing the text of each request once. That took about 109 MB more on this capture and a key still took 84 ms to paint, so I dropped it.

**Results are the same:** both ways use the same check (`entryMatcher`, taken out of `filterEntries`), and seven searches on the large capture gave equal counts before and after.

## Type of change
- [x] Bug fix (non-breaking change which fixes an issue)

## How Has This Been Tested?

- New tests in `tests/unit/filter-in-slices.test.ts`: the same entries in the same order as `filterEntries`, control goes back between slices, a stopped search never answers, and an empty list.
- `npm run lint`, `check:theme`, `test:unit`, both type checks, `test:cli`, `test:mcp` and the six browser smoke tests pass.

- [x] Checked that no raw hex CSS colors were introduced

## Checklist:
- [x] My code follows the style guidelines of this project (SRP and Zero-Hex constraints)
- [x] I have performed a self-review of my own code
- [x] I have added a line to `CHANGELOG.md` under Unreleased
- [x] I have made corresponding changes to the documentation
- [x] My changes generate no new oxlint warnings
