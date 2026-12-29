<!-- claude-projects-attribution: {"github_login":"PatrikPavlin"} -->
## Description

Two locked repositories whose paths nest, such as `host/group/project` and `host/group/project/other`, were vendored into each other. `prs vendor sync` reported success, and then `prs vendor check` failed for the outer one ("contents do not match commit").

A repository which is not `host/owner/repo` now gets a folder of its own, as in the registry cache: `_nested/<name>-<hash>`. All URL forms of one repository (`https`, `git@`, with and without `.git`) still share one folder, and `host/owner/repo` stays where it was. A host which is really called `file` or `_nested` goes there too, so it can't mix with those folders.

**One thing to know:** a project which already vendors such a repository, for example from a GitLab subgroup, has to run `prs vendor sync` once and commit the result. Until then `prs vendor check` and `prs compile` stop with "Invalid vendor manifest path", and that message now names the command. I added this to the 2.0 upgrade guide. If you prefer a soft change, I can let the old folder count as long as nothing else lies in it.

## Related Issue

Fixes #1107

## Type of Change

- [x] Bug fix (non-breaking change that fixes an issue)
- [x] Documentation update

## Checklist

- [x] My code follows the project's coding standards
- [x] I have added tests that prove my fix/feature works
- [ ] All new and existing tests pass
- [x] I have updated the documentation accordingly

## Additional Notes

- A new integration test locks and vendors two real Git repositories, one inside the path of the other, then checks and compiles. On `main` it fails with the error from the issue.
- New unit tests cover the folder names: depth, URL forms, equal names in different groups, ports and unsafe characters.
- The vendor specs of the CLI pass. In the resolver suite 5432 tests pass and 4 fail because of my test environment: two need a user without root rights, and two are about links inside `.git`, which my Git setup refuses. None of them touches this change. I left the other packages to CI.
