# VM endurance run, 27 to 29 December 2026

**Result: passed.** All 1,728,000 workflows started over 48 hours finished, and none was lost or run twice. There were three short slowdowns on the first day. Their cause is not known.

**VM:** 2 vCPUs, 8 GB of memory, a 60 GB `pd-standard` disk, shared by every container  
**Build:** commit `54ca299` (27 December, after beta.5 and before beta.6)  
**Setup:** three servers, two workers, PostgreSQL 17 with a synchronous standby  
**Load:** 10 workflows per second with three 200 ms activities each

The hardware and load match the [run that failed on 22 December](2026-12-22-vm-endurance-progress.md).

| Measurement | Result |
|---|---:|
| Workflows started and completed | 1,728,000 of 1,728,000 |
| Run IDs that differ between the client log and the database | 0 |
| Start requests with an unknown outcome | 0 |
| Completed activities | 5,184,000 |
| Extra activity attempts | 16 |
| Start request, median | 7 ms |
| Start request, 99th percentile | 79 ms |
| Start request, slowest | 10.3 s |
| Workflow, 99th percentile from start to finish | 0.8 s |
| Workflow, slowest | 31.4 s |
| Database size at the end | 9.6 GB |

After the run, every start in the client log was compared with the database.

## Did the storage fix work?

Yes, on this VM. The earlier run fell behind after 43.5 hours, with read bursts of up to 32 MB/s. This time, the disk read about 1.4 MB/s at the start of the second day and 0.9 MB/s at the end. Work did not queue in the last 24 hours, and the memory of the servers and workers stayed flat.

Storage was measured every hour, which is the default.

## Planned failures

Each process was killed without a clean shutdown.

| Hour | Killed | Result |
|---:|---|---|
| 1, 12, 30, 42 | A worker | Restarted after 8 seconds. The slowest affected workflows took 31 seconds |
| 6, 18, 36, 47 | A server | Restarted after 8 seconds. The other two servers carried on |
| 24 | The primary database | The standby was promoted in 1.6 seconds. New work completed within 9.7 seconds |

## Slowdowns on the first day

| Time (UTC, 28 December) | Most workflows running at a sample | Slowest workflow |
|---|---:|---:|
| 12:05 to 12:07 | 109 | 29.7 s |
| 15:17 to 15:19 | 168 | 22.6 s |
| 16:28 to 16:29 | 25 or fewer | 21.7 s |

Normally, fewer than 20 were running. Each slowdown cleared by itself within about three minutes, and every workflow finished.

In those minutes, updates to the `tasks` table waited for row locks until they timed out. The primary logged 330 such timeouts in its 24 hours. After the switch, the promoted database logged 3.

Until the switch, both databases shared this one disk and every commit waited for the standby. That may be the reason, but this run does not prove it. PostgreSQL was not set to log lock waits.

## Limits

- This build does not include the server changes made after 27 December.
- The rate of 10 per second was chosen for the test. It is not the maximum.
- After the primary was killed, the last 24 hours ran without a standby.
- No bucket was configured, so finished runs stayed in PostgreSQL.
