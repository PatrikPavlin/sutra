<!-- claude-projects-attribution: {"github_login":"PatrikPavlin"} -->
Closes #198.

Until now, every server setting had to go into the Secret that also holds the database password. The pod's 60-second stop time was fixed.

**What changes**

- `config` is a map of ordinary settings. Each entry becomes an environment variable of the server and overrides the same name in the Secret.
- Every value is rendered as a string, including numbers and booleans. Large numbers stay as written (`10000000`, not `1e+07`). A nested map or list stops the render with a clear message. A blank entry is left out.
- `terminationGracePeriodSeconds` is now a value, with 60 as the default.
- The chart README lists both values. It says that passwords and the bootstrap key belong in the Secret, that `on` and `off` need quotes in YAML, and that the stop time should be raised together with `SUTRA_SHUTDOWN_GRACE`.

**How I checked it**

- The default render is byte for byte the same as on `main`.
- `--set config.SUTRA_STICKY=on` renders `"on"`, and `--set config.SUTRA_DB_MAX_CONNS=40` renders `"40"`.
- A values file with numbers, booleans, quotes and `#` in the values parses back to the expected strings.
- Blank values, `~` and `null` are left out, and `""` stays an empty string. With only blank entries there is no `env` block.
- `helm lint deploy/helm/sutra`, `scripts/check-docs.py` and `scripts/check-settings.py` pass.

I did not install the chart in a cluster. The branch is rebased on `main` with #312 and #313.
