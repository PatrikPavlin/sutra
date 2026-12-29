Both points are right, fixed in the last commit:

- **Upgrade guide:** it now says to update first, then run `prs vendor sync` with 2.0 and network access and commit the vendor directory. A sync with the old version would write the old folder, which 2.0 refuses.
- **Host name case:** `https://` hosts already come out in lower case, but `ssh://` hosts keep theirs, so `ssh://git@_NESTED/...` could reach the reserved folder. The comparison now ignores the case, with a test for `FILE` and `_NESTED`. Both tests fail without the change.
