<!-- claude-projects-attribution: {"github_login":"PatrikPavlin"} -->
## Description

The duplicate check called two documents an exact copy when their embeddings were more than 99% similar. The embeddings only see the first 5,000 characters, so long documents with different endings were reported as "Exact duplicate" with low severity.

`is_exact` is now true only when the whole content of both documents is the same. Everything else over the threshold is a "Divergent duplicate" with medium severity. This also covers short texts that are very similar but not equal, such as "Refunds take 14 days." and "Refunds take 30 days.".

Which pairs are reported and the health score don't change.

## Type of Change

- [x] Bug fix (non-breaking change which fixes an issue)

## Related Issues

Closes #655

## How Has This Been Tested?

- New `tests/unit/test_corpus/test_duplicates.py` with fake embeddings, so no model is needed: equal content (short and long), endings that differ after 5,000 characters, a small difference in a short text, and the summary. The tests for different content fail on `main`.
- [x] Whole suite: 3220 passed. 8 tests failed because they download a model or a tokenizer, which my network blocks. 4 of them are the corpus integration tests, so please look at those in CI.
- [x] Linter and formatter pass

## Checklist

- [x] My code follows the project's coding standards
- [x] I have performed a self-review of my own code
- [x] I have commented my code, particularly in hard-to-understand areas
- [x] I have added a changelog entry, `changelog.d/655.fixed.md`
- [x] My changes generate no new warnings
- [x] I have added tests that prove my fix is effective or that my feature works
