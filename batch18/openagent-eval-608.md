<!-- claude-projects-attribution: {"github_login":"PatrikPavlin"} -->
## Description

`oaeval list` compared the stored timestamps as text. Reports with different UTC offsets came out in the wrong order, and a report with an unreadable date was shown as the newest.

The command now uses the same sort key as `ReportManager.list_reports()`: the moment in UTC, unreadable dates last. `--reverse` gives exactly the opposite order, also for reports made at the same moment.

The key is now used outside its module, so I renamed `_created_sort_key` to `created_sort_key`.

## Type of Change

- [x] Bug fix (non-breaking change which fixes an issue)

## Related Issues

Closes #608

## How Has This Been Tested?

- New test in `tests/unit/test_cli/test_list_sort.py`: mixed offsets, no offset, the same moment twice and an unreadable date, compared with `list_reports()`, also with `--reverse` and `--limit`. It fails on `main`.
- [x] Whole suite: 3216 passed. 8 tests failed because they download a model or a tokenizer, which my network blocks. They don't touch this code.
- [x] Linter and formatter pass

## Checklist

- [x] My code follows the project's coding standards
- [x] I have performed a self-review of my own code
- [x] I have commented my code, particularly in hard-to-understand areas
- [x] I have added a changelog entry, `changelog.d/608.fixed.md`
- [x] My changes generate no new warnings
- [x] I have added tests that prove my fix is effective or that my feature works
