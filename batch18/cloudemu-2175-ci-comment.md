The two red checks don't come from this change. `Real-user image (other)` stopped in `smoke-engines.sh`: the embedded Postgres could not be downloaded ("no version found matching 18.3.0"). `Real-user (Docker)` is red only because of that job. The same error failed the [nightly run on development](https://github.com/stackshy/cloudemu/actions/runs/52278492378) on 28 December, and the job has passed on other runs since.

`Real-user (gcp)`, which this PR repairs, passes. Could you re-run the failed jobs?
