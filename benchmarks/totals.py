"""Add up every published run, failed ones included. Uses only Python's standard library."""
import csv
from pathlib import Path

root = Path(__file__).resolve().parent / "results"


def rows(path):
    with (root / path).open(encoding="utf-8", newline="") as source:
        return list(csv.DictReader(source))


def total(records, column):
    return sum(int(float(row[column] or 0)) for row in records)


mac = rows("2026-12-14-15/mac.csv")
windows = [r for r in rows("v0.1.0-beta.2/phases.csv") if r["included"] == "True"]
runs = rows("endurance/runs.csv")


def scenario(*names):
    return total([r for r in windows if r["scenario"] in names], "completed")


# The Windows files do not record steps, so count only what each workflow must do to complete.
# C, L1 and L4 run three activities. L2 runs a timer and one activity. L5 receives 25 signals.
windows_activities = 3 * scenario("C", "L1", "L4") + scenario("L2")
windows_actions = total(windows, "completed") + windows_activities + scenario("L2") + 25 * scenario("L5")
mac_actions = sum(total(mac, k) for k in ("runs", "activities", "timers", "signals"))

table = [
    ("Mac", total(mac, "completed"), total(mac, "activities"), mac_actions, total(mac, "events")),
    ("Windows", total(windows, "completed"), windows_activities, windows_actions, total(windows, "events")),
    ("Endurance", total(runs, "workflows_completed"), total(runs, "activities_completed"),
     total(runs, "workflows_started") + total(runs, "activity_attempts"), total(runs, "history_events")),
]
table.append(("Total", *(sum(row[i] for row in table) for i in range(1, 5))))

if __name__ == "__main__":
    print(f"{'':10}{'workflows':>14}{'activities':>14}{'actions':>14}{'events':>14}")
    for name, *values in table:
        print(f"{name:10}" + "".join(f"{v:>14,}" for v in values))
    long = [r for r in runs if r["run"].startswith("endurance")]
    print(f"{len(long)} endurance runs: {total(long, 'accepted'):,} accepted workflows, "
          f"{total(long, 'accepted_missing')} missing")
