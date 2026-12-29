<!-- claude-projects-attribution: {"github_login":"PatrikPavlin"} -->
## Description

`BM25Retriever(k=2)`, `MemoryRetriever(k=2)` and `FAISSRetriever(k=2)` returned 5 documents when `retrieve(query)` was called without `k`, because the method's own default of 5 always won.

`retrieve()` now has `k: int | None = None` in these three and uses the constructor's `k` when none is given. An explicit `k` still wins. The check for invalid values now runs on the `k` that is used, so `retrieve(query, k=0)` is refused as before, and a constructor value of 0 or less is refused too instead of being ignored.

Pipeline runs pass `k` themselves, so nothing changes for them.

## Type of Change

- [x] Bug fix (non-breaking change which fixes an issue)

## Related Issues

Closes #607

## How Has This Been Tested?

- New tests for all three retrievers: the constructor's `k`, an explicit `k`, and invalid values in both places. They fail on `main`.
- [x] Unit and contract tests: 3095 passed. 4 failed because they download a tokenizer or a model, which my network blocks. They don't touch this code. I didn't run the integration tests for this one.
- [x] Linter and formatter pass

## Checklist

- [x] My code follows the project's coding standards
- [x] I have performed a self-review of my own code
- [x] I have commented my code, particularly in hard-to-understand areas
- [x] I have added a changelog entry, `changelog.d/607.fixed.md`
- [x] My changes generate no new warnings
- [x] I have added tests that prove my fix is effective or that my feature works
