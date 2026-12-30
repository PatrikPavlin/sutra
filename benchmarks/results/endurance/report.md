# Every endurance run, passed and failed

17 to 30 December 2026

**The seventh 48-hour attempt passed.** It completed all 1,728,000 workflows. The six before it did not, and they are all listed here. In every one of the seven, each workflow the server accepted was still in the database afterwards: **7,855,793 accepted, 0 missing.**

## The seven 48-hour attempts

Each attempt offered 10 workflows per second with three 200 ms activities each. Three servers, two workers and two PostgreSQL databases shared one machine.

| # | Started | Machine | Ran for | What happened | Completed | Accepted, then missing |
|---:|---|---|---:|---|---:|---:|
| 1 | 17 December | Laptop | 20.4 h | Ended early. It was keeping up at the last sample | 456,999 | 0 |
| 2 | 17 December | VM | 24.0 h | **Failed.** The queue grew from hour 7. After the database switch, new work waited behind it | 531,736 | 0 |
| 3 | 18 December | Laptop | 30.7 h | Ended early. It was keeping up at the last sample | 648,818 | 0 |
| 4 | 20 December | VM | 46.2 h | **Failed.** It fell behind after 43.5 hours. Storage measurement kept reading all history from a slow disk | 1,612,959 | 0 |
| 5 | 23 December | VM | 48 h | **Not a valid test.** At hour 25 a system update restarted the test script, which started attempt 6 on the same VM. 6,896 starts timed out and were never accepted | 1,721,104 | 0 |
| 6 | 24 December | VM | 24.0 h | **Failed.** It shared two CPUs with attempt 5 and never kept up | 95,574 | 0 |
| 7 | 27 December | VM | 48 h | **Passed** | 1,728,000 | 0 |

"Accepted" means that the client got a run ID back. For each attempt, we compared the client's log with the database, run ID by run ID.

What changed between the attempts:

- **After attempt 2:** queue metrics stopped reading all finished runs every 15 seconds. [Investigation](<../../../reports/Sutra VM endurance investigation.md>)
- **After attempt 4:** storage measurement reads each finished run once, and the servers share one schedule. [Report](../../../docs/testing/results/2026-12-22-vm-endurance-progress.md)
- **After attempt 6:** the test script refuses to start twice and pauses system updates.

[Full report of the run that passed](../../../docs/testing/results/2026-12-29-vm-endurance.md)

## 2-hour check before beta.6

On 30 December we ran [the build planned for beta.6](https://github.com/debrajrout/sutra/commit/fc92b2ef421c9be536a354b5f536a7de76910f9b) on the same VM at the same load.

- All 72,000 workflows and 216,000 activities finished. None was lost. Seven activities needed a second attempt.
- Workers were killed twice and servers four times. The primary database was killed once.
- The standby took over in 1.0 seconds. New work was finishing again within 7.
- 99% of start requests took 27 ms or less. The 17 that took over a second, 2.9 seconds at most, all came during the database switch.
- PostgreSQL logged no lock wait over 1 second and no statement over 2 seconds. The slow patches of the 48-hour run did not come back, so their cause is still open.

## Total so far

| Source | Workflows completed | Activities completed | Actions | History events |
|---|---:|---:|---:|---:|
| Mac | 5,253,000 | 16,251,600 | 22,764,600 | 67,553,746 |
| Windows | 5,352,650 | 7,733,250+ | 18,015,900+ | 49,697,418+ |
| Endurance | 7,029,242 | 21,881,342 | 29,993,421 | 87,615,327+ |
| **Total** | **17,634,892** | **45,866,192+** | **70,773,921+** | **204,866,491+** |

Run `python3 benchmarks/totals.py` to add it up again. [Data for each endurance run](runs.csv)

How we count:

- **Workflows** completed only. Unfinished ones from failed runs are left out.
- **Actions** are workflow starts, activity attempts, signals and timers, as in [Usage](../../../docs/concepts/usage.md#actions-and-other-metrics).
- **Activities, actions and events are lower bounds.** The Windows files do not record activities, signals or timers. We count only what a workflow must do to complete, and skip two small scenarios. 169 Windows phases and one 30-minute trial have no event count.
- **Endurance** covers the seven attempts, nine 30-minute trials and the 2-hour run of the beta.6 candidate. The databases were counted directly, except for one trial whose database was not kept.
- **Not included:** interrupted load tests without a final count, and the small one-off checks in [test results](../../../docs/testing/results).
- These are separate test runs on different builds and machines. The total is not a speed and not production traffic.
