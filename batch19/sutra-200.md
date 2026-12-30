<!-- claude-projects-attribution: {"github_login":"PatrikPavlin"} -->
## Problem and related issue

The chart drops all capabilities and runs as a normal user, but the root filesystem of the container was still writable. Some clusters refuse such a pod.

Closes #200

## Change and trade-offs

`readOnlyRootFilesystem: true` in the container's security settings. No `emptyDir` at `/tmp`: nothing needed one in the test below, and the server code has no call that creates a file.

## Verification

- `helm lint deploy/helm/sutra` passes, and this is the only line that changes in the default render.
- I ran the server with `docker run --read-only --cap-drop ALL` against PostgreSQL 17 and the fake storage service from the development Compose file. Writing to `/tmp` inside the container failed, as it should. Then:
  - all 33 migrations finished and `/readyz` returned 200
  - the console page and its script loaded
  - the hello example completed
  - a workflow with a 300 KB input was stored in the bucket and read back in full
  - after a restart the server became healthy and the hello example completed again
- My image had the same Alpine 3.25 base, user, health check and server binary, but I put it together from a local build, because I could not run the project's Dockerfile where I tested. Archiving old runs and a real cluster are not tested.

## Compatibility and rollout

An upgrade restarts the pods. The Compose quickstart is unchanged.

- [x] Regression coverage or explanation of why it is unnecessary
- [x] Documentation and changelog updated where relevant
- [x] Logs and fixtures contain no sensitive data

No regression test: the chart has none, `helm lint` runs in CI. The changelog line is under beta.6, which has no tag yet. If the release goes out first, I'll move it.
