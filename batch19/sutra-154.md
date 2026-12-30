<!-- claude-projects-attribution: {"github_login":"PatrikPavlin"} -->
## Problem and related issue

The chart can start two replicas but cannot place them. Both may land on one node, and draining it stops them together.

Closes #154

## Change and trade-offs

- New values `topologySpreadConstraints`, `affinity` and `tolerations`, passed to the pods as they are.
- `podDisruptionBudget.enabled` adds a budget with `maxUnavailable: 1` and the existing selector labels. A single replica can still be drained.
- All of them are off by default.
- The chart README has an example with two replicas in different zones, and a note on database connections.

The example uses `matchLabelKeys`, so that the old pods of a rollout do not count against the new ones. It needs Kubernetes 1.27, which the README says.

## Verification

- `helm lint deploy/helm/sutra`: passes, also with the example values.
- The default render is byte for byte the same as on `main`.
- Rendered with the README example: the selectors of the budget and of the spread rule are equal to the pod labels.
- `python3 scripts/check-docs.py`: 0 errors.
- Not run: I had no cluster, so I did not drain a node.

## Compatibility and rollout

Nothing changes until a value is set. Setting one of the placement values restarts the pods, the budget does not.

- [x] Regression coverage or explanation of why it is unnecessary
- [x] Documentation and changelog updated where relevant
- [x] Logs and fixtures contain no sensitive data

No regression test: the chart has none, `helm lint` runs in CI. The changelog line is under beta.6, which has no tag yet. If the release goes out first, I'll move it.
