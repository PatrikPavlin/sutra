# Resume a CSV import after a worker dies

From the repository root, start a local server with `docker compose up -d --build --wait`.
You need Go 1.26 for the example. To use an existing test server, set `SUTRA_URL` and
`SUTRA_API_KEY` in both terminals.

In one terminal, run the worker from this directory:

```sh
cd examples/import
go run . worker
```

In another terminal, start one import and leave it running:

```sh
cd examples/import
go run . start
```

The worker writes one record from [rows.csv](rows.csv) every 750 ms. Around row 10,
run `kill -9 <PID>` or end that PID in Task Manager. Use the worker PID printed at
startup. The `go run` wrapper has a different PID. Ctrl+C requests a graceful shutdown.

Run `go run . worker` again in the first terminal, in the same directory. Leave the
server and the starter running. After three seconds without a heartbeat, Sutra can
retry the activity. For example, if the worker wrote row 10 and the server last
saved row 9, you will see:

```text
attempt 2: checkpoint 9, output imported/<run-id>
row 10/24
row 11/24
```

The starter prints `imported 24 rows`. Look in the worker's output directory for
`001.csv` through `024.csv`, one file per data row. The header is skipped. Running
`start` again creates a **new** run with its own directory.

## Why a row can run twice

The worker calls `RecordHeartbeat` after each successful write. The SDK sends the
latest count in the background, so a crash can leave a few files ahead of the
saved count. `HeartbeatDetails` restores that count on the next attempt. Repeating
a row replaces its file. Two distinct rows with equal values still get separate
files.

This example keeps the small input in memory and assumes an unchanged CSV and
the same local disk across attempts. Workers on different machines would need
shared storage with a stable key for each run and row.

Stop the worker with Ctrl+C. If you started the local server, run `docker compose down`
from the repository root. To test the CSV helpers without a server, run
`go test ./examples/import` from the root.
