# Sutra PostgreSQL failover trial

Run `./test/failover/start.sh` from the repository root on macOS with Docker Desktop, Compose v2+, Go 1.26+, Python 3.11+, and a logged-in desktop session. Keep the machine powered and awake. Each launch uses a new private Docker network, image and volumes. No host ports are published. The printed directory holds a private .env file. Share only reviewed results from out/.

The default trial offers ten ThreeStep workflows per second for 30 minutes. Each workflow executes three simulated 200 ms activities with no external business effects. Two worker processes reach three Sutra replicas through nginx. PostgreSQL 17 starts with synchronous replication. Database writes use a multi-host connection string with a read-write target.

| Minutes after first request | Action |
| --- | --- |
| 3 and 20 | Kill one worker and restart it after eight seconds |
| 6 and 24 | Kill one Sutra server and restart it after eight seconds |
| 10 | Kill the primary, confirm it is stopped and promote the standby |

The supervisor promotes the standby explicitly. This tests client reconnection, not automatic election. The former primary stays off. The second half runs with a single database. Never start the old primary again on this network. This lab shares one Docker host and cannot measure host loss or cross-region failover.

## Observe and stop

Use the private directory printed at startup as the working directory. Read `out/status.json` for the latest sample and `out/events.jsonl` for the timeline. Create `STOP` in the working directory to stop the trial. The supervisor stops the project on completion or error. A forced stop of the supervisor itself may require `docker compose stop` in that directory. Keep the volumes until the audit is complete.

The promotion time includes the kill and role checks. The first observed new completion also includes polling and the workflow runtime. Start latencies include SDK retries. At the end the supervisor compares every returned run ID against PostgreSQL, requiring 18,000 distinct completed workflows and 54,000 completed activity records. It reports extra attempts separately. Unknown starts and ID mismatches fail the audit. This checks workflow results, not exactly-once external side effects.

Review the logs and free disk space before designing a longer run. Both modes allow up to 15 minutes for outstanding work to finish. Neither launches another run automatically.

## 2-hour release mode

Use `release` to check the final build before a release. It offers the same load for 7,200 seconds and expects 72,000 completed runs and 216,000 completed steps. Workers are killed at minutes 10 and 80, servers at 20, 40, 95 and 110, and the primary at 60.

## 48-hour endurance mode

Run `./test/failover/start.sh endurance` once. Keep Docker Desktop and the logged-in Mac session running on AC power with the lid open. The background monitor prevents idle sleep only. The same private topology accepts 10 workflows per second for 172,800 seconds. The audit expects 1,728,000 completed runs and 5,184,000 completed steps. It streams database IDs into a comparison against the client log.

Worker interruptions occur at hours 1, 12, 30 and 42. Server interruptions occur at hours 6, 18, 36 and 47. At hour 24 the primary is stopped and the standby is promoted. There is no replacement standby after that point.

The monitor records database size, counts and free space roughly every minute after warmup. It counts only new runs each time, so that the monitor itself adds little load. Container resource samples go to `out/resources.jsonl` every five minutes. A failed sample is recorded and tried again. Five minutes without a good sample ends the run. The monitor stops the lab if the active database exceeds 24 GiB or either the Docker data disk or host has less than 15 GiB free. A stopped or interrupted test is incomplete. Check the last event and errors.log before interpreting results. There is no automatic restart after Docker or host shutdown.

## Run on a Linux VM

`bundle.sh` builds one commit for Linux amd64. `vm.sh` runs it on the VM, which needs Docker with Compose v2, Python 3.11+ and OpenSSL.

```bash
test/failover/bundle.sh HEAD /tmp/sutra-bundle        # on your machine
# Copy /tmp/sutra-bundle to a data disk on the VM, then on the VM:
sudo systemd-run --unit=sutra-trial sh -c '/data/sutra-bundle/vm.sh trial > /data/sutra-bundle/trial.log 2>&1'
```

Use `release` instead of `trial` for two hours, or `endurance` for 48 hours. Do not set `RuntimeMaxSec`. The monitor has its own time limit.

- **One run per host.** `vm.sh` refuses to start while another run is supervised, while containers from another run are up, or while a package update is running.
- **Service restarts.** If the unit is restarted, for example by a package update, `vm.sh` continues supervising the same run. A monitor that is killed also continues. The timeline shows `resumed` with the seconds without a monitor. The final audit records `monitor_restarts` and `unmonitored_seconds`. An interruption that was due during the gap runs late.
- **Updates are paused.** `apt-daily.timer` and `apt-daily-upgrade.timer` are stopped for the run and started again when it ends. Install updates and reboot before a long run.
- **To stop a run**, create `STOP` in its directory. `systemctl stop` ends only the supervision. The run keeps going, and starting `vm.sh` again continues it.
- **After a host reboot** the containers are down and the run cannot continue. Starting `vm.sh` again marks it as failed. Start it once more for a new run.

The path of the newest run is in `latest-trial` or `latest-endurance`. Databases stay on the bundle's disk. A 48-hour run needs about 16 GB plus the 15 GiB safety limit. All three servers must be listed in `nginx.conf`, or the run does not start.

## Local reliability dashboard

From the repository root run `python3 test/failover/dashboard/server.py /path/to/sutra-ha-XXXXXXXX --replication`. Pass the run directory containing `out/`. Open http://127.0.0.1:18763/ on the same machine. Use `--port 18764` to view a second run. Omit `--replication` to work entirely from files. The optional probe runs a read-only query in this lab's database container every 30 seconds. It measures the difference between current and replayed log positions in bytes.

For a background viewer on macOS, run `python3 test/failover/dashboard/launch.py /path/to/sutra-ha-XXXXXXXX` instead. It copies the viewer into the private run directory and runs it in your login session. To stop just the viewer, run `launchctl bootout gui/$(id -u) /path/to/sutra-ha-XXXXXXXX/viewer/viewer.plist`. This does not stop the lab.

The viewer refreshes every ten seconds. Workflow counts come from monitor samples. Start latency shows each minute's median and 99th percentile of acknowledged starts, including SDK retries. The newest minute is partial. Other states include any workflow outside RUNNING and COMPLETED. A slow or stuck workflow cannot be identified individually from these counts. Check the final audit before claiming zero losses.

Report downloads contain the current summary. CSV exports contain workflow and database samples. After the supervisor writes a terminal event, the viewer saves `out/reliability-report.md` even if no browser is open. Reopening a finished run regenerates the report. The viewer is a test tool and is not part of the Sutra server or production console.
