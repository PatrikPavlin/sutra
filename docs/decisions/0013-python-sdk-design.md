# 0013: How Python code using Sutra looks

**Status:** proposed · 2026-12-28 · [#254](https://github.com/debrajrout/sutra/issues/254)

## Context

[Decision 0012](0012-language-sdks.md) says Python workflows are normal `async` functions. It does not say how people define and start them. Those names are hard to change once people use them, so we agree on them before building the client ([#257](https://github.com/debrajrout/sutra/issues/257)).

## The example

This is a design. The package can't do this yet.

```python
import asyncio
from dataclasses import dataclass

import sutra_workflow as sutra


@dataclass
class Order:
    id: str
    amount: int


@sutra.activity(start_to_close=30, retry=sutra.RetryPolicy(max_attempts=5))
async def charge(order: Order) -> str:
    if order.amount > 1000:
        raise sutra.ApplicationError("CardDeclined", "over the limit", non_retryable=True)
    key = sutra.activity_info().idempotency_key  # the same on every attempt
    return f"receipt-{order.id}-{key[-1]}"


@sutra.activity(start_to_close=30)
def ship(order_id: str) -> str:  # a normal function runs in a thread
    return f"TRK-{order_id}"


@sutra.workflow
async def process_order(ctx: sutra.Context, order: Order) -> str:
    receipt = await ctx.activity(charge, order)
    try:
        async with asyncio.timeout(24 * 3600):  # a timer that survives restarts
            approver = await ctx.signal("approve", str)
    except TimeoutError:
        return "expired"
    tracking = await ctx.activity(ship, order.id)
    return f"{receipt} approved by {approver}, shipped {tracking}"


async def main() -> None:
    async with sutra.AsyncClient("http://localhost:7233", api_key="...") as client:
        worker = sutra.Worker(client, "orders", workflows=[process_order], activities=[charge, ship])
        running = asyncio.create_task(worker.run())

        run = await client.start(process_order, Order("42", 499), id="order-42", queue="orders")
        await run.signal("approve", "Asha")
        print(await run.result())

        running.cancel()


if __name__ == "__main__":
    asyncio.run(main())
```

## Decision

| Question | Choice | Why |
| --- | --- | --- |
| Async or normal client? | `AsyncClient` first, then `Client` with the same methods for normal code. The worker is async only. | Scripts and many web apps are not async. The two names let us add the second one without breaking the first. |
| How are functions registered? | `@sutra.activity` and `@sutra.workflow` mark a function. You give the worker a list of them. | Nothing is registered just by importing a file. A marked function can still be called directly, so a unit test needs no server. |
| How does a workflow reach Sutra? | Through `ctx`, its first argument. | It is easy to see which lines are saved steps. It is also how the Go SDK works. |
| How is an activity called? | `await ctx.activity(charge, order)`. The call starts it, and `await` waits for it. | Editors and type checkers know the input and the result. |
| What about a function in another language? | Use its name: `ctx.activity("Charge", order, returns=str, queue="go-orders")` | There is no function to import, so you say what comes back. |
| How many inputs? | One or none. Use a dataclass for several values. | The server stores one input. A new field with a default does not break running workflows. |
| Activities that are not `async`? | Allowed. They run in a thread. | Many Python libraries are not async. |
| How are times written? | Seconds or a `timedelta`. | Both are normal in Python. |
| Waiting inside a workflow? | `asyncio.sleep`, `asyncio.timeout` and `asyncio.gather` work, and their timers survive a restart. | People already know them. |
| Current time, IDs and small local values? | `ctx.now()`, `ctx.uuid()` and `ctx.save("name", fn)` | The value is saved once and stays the same after a restart. |

### Timeouts and retries

- Set them on the decorator. Change them for one call with the same names: `ctx.activity(ship, order.id, start_to_close=5)`.
- The names match Go and the HTTP API: `start_to_close`, `schedule_to_close`, `heartbeat_timeout`, `max_attempts`, `initial_interval`.
- The server does the retries, not the worker.

### Errors

Every error from the package is a `SutraError`.

| Where | What happens |
| --- | --- |
| Client call | `APIError` with `status`, `code` and `message`. Common ones have their own class, such as `AlreadyStartedError` and `NotFoundError`. |
| Waiting for a result | `WorkflowFailedError` with the final `status`, and the `type` and `message` of the error. |
| Inside an activity | Any exception is a failed attempt, and its class name is the error type. Raise `ApplicationError` to choose the type or to stop retries. |
| Inside a workflow | A failed activity raises `ActivityError`. If you don't catch it, the workflow fails with the same type. Raise `ApplicationError` to fail it yourself. |
| A bug in a workflow, such as a `KeyError` | The run stays open and the task is tried again, so a fixed deploy can finish it. Go does the same after a panic. |
| Cancel | The normal `asyncio.CancelledError`. |

## What we tried

A throwaway version ran this example against a real server on Python 3.11, 3.13, 3.14 and 3.15. We killed the worker while one workflow waited for the signal and another one slept. Both finished with the right result. `mypy` and `pyright` accepted the example and found all seven mistakes we made on purpose, such as a wrong input type.

It also showed three things to know before building workflows ([#266](https://github.com/debrajrout/sutra/issues/266)):

- **Replay a workflow on its own thread.** Since Python 3.14, one task can't run inside another. Inside the worker's own task, the workflow never started.
- **An error inside the event loop must fail the task.** Our first version only printed it, and the workflow looked stuck.
- **Some asyncio tools have no fixed order.** `asyncio.wait`, `asyncio.as_completed` with coroutines, and the cancel order in a failing `TaskGroup` can change between runs. The SDK must refuse them or replace them. `asyncio.gather` kept its order.

We have not tried the normal `Client`, cancel or child workflows.

## Alternatives rejected

- **Workflows as classes,** with methods for signals. Useful for big workflows, but more to learn for small ones.
- **No `ctx`,** with functions such as `sutra.run_activity()`. Shorter, but it hides which lines are saved steps, and it fails in a confusing way outside a workflow.
- **Registering on import.** Then what a worker runs depends on which files were loaded.
- **Only an async client.** Django views and small scripts would each need their own workaround.

## Still open

- How values become JSON and back: [#255](https://github.com/debrajrout/sutra/issues/255).
- How to catch unsafe workflow code: [#271](https://github.com/debrajrout/sutra/issues/271).
- Which HTTP library to use: [#257](https://github.com/debrajrout/sutra/issues/257). It should support async and normal code, and its types stay out of our public API, so we can change it later.

## See also

- [Decision 0012: Language SDKs](0012-language-sdks.md)
- [Worker protocol](../reference/worker-protocol.md)
- [Writing workflows in Go](../guides/writing-workflows.md)
