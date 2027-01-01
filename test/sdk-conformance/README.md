# Shared SDK tests

Every Sutra SDK must pass these tests, whatever language it's written in. They check that a worker makes the right decisions after a crash.

You don't need a server or Docker. Each test gives your worker a task, as JSON, and says what it must send back. The rules behind them are on the [worker protocol](../../docs/reference/worker-protocol.md) page.

These cases cover activities, timers, signals, saved values, terminal activity failures after a retry, timer cancellation, workflow cancellation with cleanup, versions, child results, continue-as-new and code that changed. Further cancellation cases are tracked in [#256](https://github.com/debrajrout/sutra/issues/256).

## Run them in your SDK

1. Write the [workflows](#the-workflows) below with your SDK.
2. For each file in `cases/`, take the tasks one by one. Give `receive` to your worker, as if it came from the server.
3. Compare what the worker wants to send with `complete` or `fail`.
4. Do the same with `wrong/`. Those files have a mistake in them, and your runner must find it.

**Use a fresh worker for every task.** Keep nothing from the task before. That's what a crash looks like.

The Go runner is [sdk/conformance_test.go](../../sdk/conformance_test.go). Run it with `go -C sdk test -run Conformance .`

## What's in a file

```json
{
  "about": "Two activities run at once, and the second one finishes first.",
  "workflow": "Race",
  "tasks": [
    {
      "about": "Start both.",
      "receive": { "task_number": 1, "run": {}, "steps": [], "signals": [] },
      "complete": { "commands": [], "seen_steps": [], "seen_signals": [] }
    }
  ]
}
```

(Shortened. Open a real file to see it all.)

| Field | Meaning |
|---|---|
| `workflow` | Which workflow to run. It's also in `receive.run.workflow_type` |
| `receive` | The reply to a workflow poll. Most were recorded from a real server, then IDs and times were replaced. Don't use the times for anything |
| `complete` | The worker must complete the task with this |
| `fail` | The worker must fail the task, with an error of this `type`. The message is up to you |
| `difference` | Only in `wrong/`: where your runner must find the mistake |

## How to compare

- **Commands** must be the same, in the same order.
- **A missing field** equals `null`, `0`, `""`, `false`, `{}` or `[]`. An extra field with any other value is a mistake.
- **`input` and `output`** are the user's data. Compare them exactly: `0`, `""` and `null` are all different. Only a missing one equals `null`.
- **`duration`** is compared by length. `"90s"` equals `"1m30s"`.
- **`seen_steps` and `seen_signals`** can be in any order. If one is missing, it means none.
- **A `name` on `consume_signal`** is allowed. Ignore it, like the server does.
- **`lease_token` and `task_number`** aren't in the files. Send them back as you got them.
- **Signal IDs** can be larger than 2^53. Read them as whole numbers, without rounding.

When something differs, show the file, the task and the first difference. For example, for `wrong/name.json`:

```text
commands[1].name: want "C", got "B"
```

For `wrong/`, check that your runner's first difference is at the place in `difference`. Check a command's `kind` first, then its other fields. If one side has more commands, the place is the first one without a partner, such as `commands[1]`. If one side completes the task and the other fails it, the place is `fail`.

## The workflows

Every activity uses the workflow's own queue and no other options. An activity without an input sends none.

### Greet

1. Run activity `Greet` with the workflow's input.
2. Return its result, or fail the workflow with the activity error. Server-owned retries do not reschedule the workflow call.

### Race

1. Start activity `A`, then activity `B`. Don't wait in between.
2. Each time one finishes, add its result to a list. If both are ready, `A` goes first.
3. After both, return the list.

### Branches

1. Start two branches that run at the same time.
2. The first branch runs activity `A1`, waits for it, then runs `A2` and waits for it.
3. The second branch does the same with `B1` and `B2`.
4. After both branches, return `"done"`.

### Nap

1. Sleep for 90 seconds.
2. Run activity `Wake` and return its result.

### Approval

1. Start a timer of 1 hour.
2. Wait for a signal named `approve` or for the timer, whichever is first. If both are ready, the signal wins.
3. If the signal won, receive it. The decision is its value. If the timer won, the decision is `"expired"`.
4. Run activity `Record` with the decision, and return its result. Don't cancel the timer.

### CancelTimer

1. Start a timer of 2 seconds in a cancellable scope.
2. Wait for a signal named `stop` outside that scope.
3. Cancel the scope. If the timer is already closed, do not send a cancel command.
4. Wait for a signal named `end`, then return `"done"`. On replay, the cancel must occur in the same round as it did originally.

### EarlyCancelTimer

Same as CancelTimer, except cancel the scope *before* waiting for `stop`. It must reject a recorded history that canceled in the later stop round.

### CancelWithCleanup

1. Sleep for 1 hour in the workflow context.
2. If sleep finishes normally, return `"slept"`.
3. If sleep returns an error, run activity `Cleanup` in a disconnected (non-canceled) context and wait for its result. If cleanup fails, return its error.
4. After successful cleanup, return the original cancellation error. Do not cancel the timer or schedule the cleanup again on replay. Close the workflow as canceled, not failed or completed.

### VersionAroundWait

1. Get the version named `before` for range -1 to 1.
2. Receive the signal named `go`.
3. Get the version named `after` for range -1 to 2.
4. Return the two versions as a list. The old worker waited for the signal without either version call. A cold upgraded worker replaying the wait uses -1 before the signal and records version 2 only after it.

### ChildLoop

1. Start child workflow `Double` with ID `child`, queue `q-child`, and the parent's integer input. Use the default parent-close policy.
2. Wait for the child's result. Double returns twice its integer input.
3. If the parent's input is less than 3, continue as new with the child's result as the new input. Otherwise return the result.
4. On replay, use the saved child result instead of starting the child again.

### Collect

1. Sleep for 90 seconds.
2. Receive a signal named `item`, three times.
3. Return the three values as a list, in the order they were received.

### Pick

1. Save a local value named `pick`. The code that makes it returns `7`.
2. Run activity `Use` with the saved value, and wait for it.
3. Return the saved value.

## Recorded cancellation and activity failures

The two `cancel-timer*` cases and `activity-retried-then-failed` come from a local Sutra server with PostgreSQL. For the timers, send `stop` either before or after the two seconds elapse, poll and complete the task, then send `end`. For the activity, fail attempt one with a retryable error, send `note` while attempt two is running, then fail that attempt with a non-retryable error. The server accepted the Go worker's replies.

`changed-cancel-round` uses the final poll from a separate run of older code that canceled *before* waiting for `stop`. The current `CancelTimer` must fail replay. No journal field was edited to manufacture the mismatch. The mirror case `changed-cancel-earlier` records cancellation after stop and replays it with EarlyCancelTimer, which cancels before stop.

`versions-around-wait` records a task from an old worker that waited for `go` without version calls, then a resumed task handled by VersionAroundWait. The upgraded worker must return [-1, 2] and send only the `after` marker.

`workflow-cancel-cleanup` comes from a real local Sutra server with PostgreSQL. Let the workflow start its timer, send a whole-workflow cancel request, then poll the workflow task. Complete the Cleanup activity successfully and poll once more. The server accepted all three cold-replayed completions and recorded a canceled run with one canceled timer and one completed cleanup activity.

## Recorded child results and continue-as-new

The `child-continue-as-new` and `child-complete` cases are consecutive runs of ChildLoop from a real local Sutra server with PostgreSQL. Start with input 2, and reply to the child task with 4. The parent must continue as new with 4. The new run starts the child again, receives 8, and completes with 8. Each parent task is replayed on a fresh worker. The two files are separate because task numbering restarts in the new run.

`changed-child-type` is the last poll from a separate real run using an old worker that started `OldDouble` rather than `Double`. The current ChildLoop rejects this history with `NonDeterminism`. No journal field was changed to create the mismatch.

## Add a case

1. Copy the file closest to what you need, and change it. Each task must follow from the one before it. The Go tests check that.
2. Say in `about` what a worker could get wrong there.
3. Run the Go tests. Then break that rule in the Go SDK for a moment, and check that your case fails.

If a rule changes, update the worker protocol page, these files and every SDK in the same pull request.
