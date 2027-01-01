# Errors and retry behavior

Use this page to look up an exact error type or HTTP API error code. First check where the error appeared:

- A run's `error` describes why the run closed without completing successfully. A step's `error` describes a failed or canceled step. The [event history](../concepts/event-history.md) also records errors from individual attempts, including attempts that will retry.
- A run's `task_error` describes a failed workflow replay task, not a closed run. The run stays open while the worker tries again. `NonDeterminism` also sets `blocked` while the run is open.
- An HTTP reply carries an error `code` and `message`. The Go SDK exposes those as an `*APIError`. An API call failing does not, by itself, mean the workflow has failed.

The console and the [troubleshooting guide](../guides/troubleshooting.md) help locate the affected step, attempt, queue or run. Read the full message and status alongside the type. Remove API keys, customer data and internal addresses before sharing logs.

## Run, step and workflow task error types

These are the built-in types written by the server or Go SDK. Application code can add its own types using `sutra.NewError` or `sutra.NewNonRetryableError`; those are not limited to the list below. `WorkflowRun.Get` returns a `*WorkflowFailedError` for an unsuccessful run, and `errors.As` can inspect the underlying typed error.

**Activity retry** means the [activity's retry policy](../concepts/activities.md) decides: the failure must be retryable, its type must not be in `NonRetryableTypes`, and attempts and total time must remain. By default the server schedules retries after 1s, 2s, 4s and so on, capped at 100 times the initial interval, with no attempt limit. **Workflow task retry** means the server retries the task with backoff from 1s to 1 minute, while the run remains open. This is different from retrying a closed workflow; returning an error from a workflow closes the run and does not start a new one automatically.

| Error type | What happened | Retries? | What to do next |
|---|---|---|---|
| `ActivityResultRejected` | The server rejected an activity's result with HTTP 400. | Activity retry, subject to policy. | Check worker/server compatibility and the request and result shape. The activity may already have performed its side effects; keep them idempotent. |
| `ActivityResultTooLarge` | The server or proxy rejected a result with HTTP 413. | No; non-retryable. | Make the result smaller or pass a reference to it. Check the [payload limits](../concepts/payloads-and-gcs.md) before deliberately starting new work. |
| `BadInput` | The SDK could not decode typed workflow or activity input before calling the handler. | No; non-retryable activity failure or closed failed run. | Check the input JSON and registered Go type; correct the caller or worker. |
| `Canceled` | A run or step was canceled. | No for work that has actually closed as canceled. | Check who requested cancellation, whether it was cooperative and what cleanup or external side effects remain. Start new work only if intended. |
| `ChildAlreadyStarted` | A child ID already has an open run in this namespace. | No; the child step fails immediately. | Wait for the existing child or use a different ID if this really is different work. Handle the failed future in the parent. |
| `ChildWorkflowFailed` | A child closed without completing and had no specific stored error. | No automatic new child. | Inspect the child's run and history and handle the failed future. When the child has a stored error, that error is propagated instead. |
| `Error` | A plain Go error was returned instead of a typed Sutra error. | Activity retry if returned by an activity; no automatic new run if returned by a workflow. | Read the error message and diagnose the underlying operation. Return a typed non-retryable error for permanent activity failures. |
| `HeartbeatTimeout` | A running activity did not report a heartbeat before its deadline. | Activity retry, subject to policy. | Check worker health, networking and `RecordHeartbeat` calls. Resume from saved details and make external effects safe to retry. |
| `NonDeterminism` | Workflow code no longer matches the recorded journal during replay. | Workflow task retry; the run is marked blocked. | Restore compatible code, use [versioning](../concepts/versioning-and-blocked.md) and replay tests, and retry the workflow task after the fix. Do not edit its journal. |
| `Panic` | An activity or workflow handler panicked. | Activity retry or workflow task retry, depending on where it occurred. | Fix the cause of the panic. Read worker logs (which include activity panic stacks), not just the short stored message. |
| `ScheduleToCloseTimeout` | The activity reached its total deadline from scheduling, including queue time, attempts and backoff. | No; non-retryable. | Check queue delay and total activity timeout; shorten work or adjust the deadline if appropriate. |
| `StartToCloseTimeout` | An activity attempt exceeded its allowed execution time. | Activity retry, while total time remains. | Investigate slow work and dependencies, split long work or set an appropriate per-attempt timeout. |
| `Terminated` | A run was forcibly terminated, for example manually or by a schedule or parent-close policy. | No; the run is closed. | Check why it was terminated and any effects already made; termination does not guarantee cleanup. |
| `Unknown` | The failed step had no error details, or stored error details could not be decoded. | Depends on the actual status and failure; the type alone is insufficient. | Inspect the run, step status, history and worker logs. Preserve evidence of unexpected missing details. |
| `UnknownActivity` | A polling worker did not register the requested activity name on its queue. | Activity retry, subject to policy. | Register the exact activity name on the intended queue and deploy the correct worker. |
| `UnknownWorkflowType` | A polling worker did not register this workflow type. | Workflow task retry. | Register the workflow type on the intended queue; deploy a compatible worker. |
| `WorkerPanic` | An unexpected panic escaped the worker's task processing code. | Activity retry or workflow task retry, depending on the task. | Inspect worker logs and the SDK version. If it persists, report a small synthetic reproduction without private payloads. |
| `WorkflowExecutionTimeout` | The execution deadline expired, including any continue-as-new runs. | No; the run closes as timed out. | Review the timeout and run chain. Check existing effects before deliberately starting new work. |
| `WorkflowFailed` | The workflow failed without providing a specific stored error. | No; the run is closed as failed. | Inspect the workflow return path and event history. |
| `WorkflowRunTimeout` | The current run's deadline expired. | No; the run closes as timed out. | Review the run timeout and any steps it was waiting for. |

For details on activity attempts, deadlines and how canceled work differs from terminated work, see [activities](../concepts/activities.md), [timeouts and deadlines](../concepts/timeouts-and-deadlines.md) and [cancel, terminate and continue-as-new](../concepts/cancel-terminate-continue-as-new.md).

## HTTP API error codes

The standard error reply includes a `code` and `message`, for example `{"code":"NOT_FOUND","message":"workflow not found"}`. The Go SDK automatically retries HTTP 429, 499 and 5xx responses and transient transport failures within its retry budget and the caller's context. It stops if that context ends. It does not retry the other 4xx responses automatically. See the [HTTP API conventions](http-api.md#errors) for request formats and idempotency.

| Error code | HTTP status | What happened | Retries? | What to do next |
|---|---|---|---|---|
| `BAD_REQUEST` | 400 | Invalid path, query, JSON, missing field or unsupported option. | No. | Fix the request using the response message. |
| `UNAUTHENTICATED` | 401 | Missing, invalid or revoked API key. | No. | Check the key or call `GET /api/v1/whoami` with the intended key; do not retry with the same bad key. |
| `PERMISSION_DENIED` | 403 | The key's role or namespace does not allow this action. | No. | Use an authorized key with the correct role and namespace. |
| `NOT_FOUND` | 404 | The resource or required open run does not exist. | No. | Check the namespace and identifiers, including whether the run has closed or been archived. |
| `ALREADY_STARTED` | 409 | An open run already has the workflow ID, or the reuse policy refused the start. | No. | Check the existing run and reuse policy. Use the same request ID if reissuing a start whose reply was lost. |
| `CONFLICT` | 409 | A command conflicts with state already recorded, such as a duplicate sequence or mismatched workflow task number. | No. | Read the latest state and resolve the conflict; do not blindly repeat the stale command. |
| `LEASE_LOST` | 409 | A worker's lease is expired, no longer valid or the run is closed. | No; expected worker outcome. | Drop the stale result and stop working under the old lease. |
| `PAYLOAD_TOO_LARGE` | 413 | A payload exceeds `SUTRA_PAYLOAD_MAX`, or the request body is above its limit (payload limit plus 64 KB). | No. | Shrink the payload or send a reference; check server and proxy limits. |
| `NAMESPACE_START_RATE_LIMITED` | 429 | The namespace has reached its allowed start rate. | Yes, within the retry budget. | Respect `Retry-After`, reduce the start rate or ask the namespace administrator about the limit. |
| `NAMESPACE_OPEN_RUNS_LIMIT` | 429 | The namespace has too many open runs. | Yes, within the retry budget. | Let open runs finish or investigate stuck runs; ask the administrator about the limit if needed. |
| `NAMESPACE_STORAGE_LIMIT` | 429 | The namespace's measured storage usage exceeds its configured limit. | Yes, within the retry budget. | Investigate retention and payload storage with the administrator. The limit uses the last measured usage. |
| `CANCELED` | 499 | The server saw the request context end before it could reply. | Yes for a received 499 while the caller's context is still alive. | Check the caller's deadline, connection and server availability. If you reissue a write after a lost reply, keep its request ID. |
| `UNAVAILABLE` | 503 | A temporary server or database problem prevented the request. | Yes, with backoff. | Check readiness, database health and server logs if retries keep failing. |

The three namespace limits return a `*NamespaceLimitError` from the Go SDK when retries cannot get through within the budget. The SDK honors the server's requested retry delay. See [namespace limits](../concepts/namespace-limits.md) for what counts toward each limit and which starts it affects.

Two more codes can appear in Go SDK errors rather than in standard server replies: `HTTP_ERROR` means an HTTP error response had no Sutra code (for example an error from a proxy); retry behavior follows its HTTP status. `BAD_RESPONSE` means a payload staging response had an unexpected number of references; inspect worker logs and server/worker compatibility. Neither is a new stored workflow error type.
