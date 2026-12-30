<!-- claude-projects-attribution: {"github_login":"PatrikPavlin"} -->
## Problem and related issue

The chart had no way to choose a Kubernetes service account. On GKE the bucket access then has to go to the namespace's `default` account, which other pods use too.

Closes #153

## Change and trade-offs

- New values `serviceAccount.create`, `serviceAccount.name` and `serviceAccount.annotations`. With the defaults nothing changes.
- With `create` and no name, the account is called like the Deployment, for example `beta-sutra`.
- Annotations without `create` stop the render with an error, because the chart does not touch an account that exists already. Without that they would be ignored silently.
- `automountServiceAccountToken: false` stays on the pods and is set on the created account too.
- The chart README has a GKE example.

## Verification

- `helm lint deploy/helm/sutra` and `python3 scripts/check-docs.py`: pass.
- The default render is byte for byte the same as on `main`.
- Rendered with an existing name, with a created account and an annotation, and with a created account and a name: only the last two add a ServiceAccount, and the Deployment uses the right name each time.
- Not run: I only checked the rendered output, not GKE.

## Compatibility and rollout

Nothing changes until a value is set. Changing the account restarts the pods. A PostgreSQL-only install needs none of this.

- [x] Regression coverage or explanation of why it is unnecessary
- [x] Documentation and changelog updated where relevant
- [x] Logs and fixtures contain no sensitive data

No regression test: the chart has none, `helm lint` runs in CI. The changelog line is under beta.6, which has no tag yet. If the release goes out first, I'll move it.
