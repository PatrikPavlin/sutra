# Workflow benchmarks and recovery tests

**17,634,892 workflows completed so far**, in our load, recovery and endurance runs, failed ones included. That includes a [48-hour run](testing/results/2026-12-29-vm-endurance.md) that finished all 1,728,000 of its workflows, on the [seventh attempt](../benchmarks/results/endurance/report.md).

The rest of this page covers the Mac and Windows trials of 14 and 15 December 2026, which completed 10,605,650 workflows in 1,161 phases. These were independent local trials with different builds, workloads and database resets. Use the paced tests to choose a starting load for your own evaluation.

## What happened during failures?

| Failure injected | Result | What the test measured |
| --- | --- | --- |
| Stop all four Mac workers | 36 of 36 drills passed | All 600 activities reached their second attempt in 3.5 seconds at the median and 4.7 seconds in the slowest drill. |
| Restart the Windows test server | 4,000 of 4,000 completed | 34 activity retries. No lost, stuck or failed workflows in this trial. |
| Restart PostgreSQL on Windows | 4,000 of 4,000 completed | 29 activity retries. No lost, stuck or failed workflows in this trial. |

The Mac timer ends when work resumes. Windows counts workflow completions. Neither metric guarantees that an external provider processes an action only once. [Test a worker restart](guides/recovery.md) or [protect a carrier request](guides/shipping.md).

## How much load should I start with?

On a Ryzen 5 5600H laptop with 5.79 GiB shared across Docker containers, two 30-minute Windows trials sustained 24 three-activity workflows per second. The 99th percentile completion times were 827 ms and 145 ms. Workers restarted between trials.

| Offered rate in 45-second steps | Measured completions/s in second half | p99 | Result |
| --- | ---: | ---: | --- |
| 20/s | 20.00 | 77 ms | Passed |
| 30/s | 30.04 | 86 ms | Passed |
| 40/s | 32.26 | 3.07 s | Missed target |
| 50/s | 33.62 | 3.57 s | Missed target |

The following chart compares unpaced Windows batches. Larger batches increased queueing and reduced throughput. Timer wake schedules and worker counts also changed.

![Median workflows per second for standard and large batches. Three activities dropped from 53 to 39 and timer workflows from 104 to 89.](benchmark-throughput.svg)

## Limits of the evidence

- Mac completed 5,253,000 workflows, including 564,000 in nine phases that missed steady-load checks.
- Windows completed 5,352,650 workflows. Three unsuccessful parking probes are excluded. Parking 100,000 timers did not establish an active throughput of 100/s.
- The planned 48-hour Windows test ended early. The total of 117,251,164 recorded history events covers 992 phases. The other 169 had no explicit event count.

## Reproduce and compare

From the repository root, run `python benchmarks/combined.py` to recompute totals from archived data. See the [combined report](../benchmarks/results/2026-12-14-15/report.md) and [test instructions](../benchmarks/README.md).

For a new deployment, record worker count, database resources and payload size. Increase the arrival rate in steps. Track [queue age, retries and latency](reference/metrics.md) and allow the backlog to drain between trials. Repeat with a worker restart and compare the final run IDs with accepted requests.
