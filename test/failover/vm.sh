#!/bin/bash
# Run one trial on a Linux host from a bundle made by bundle.sh.
# Usage: sudo ./vm.sh trial|release|endurance   (run it under systemd-run so it survives logout)
# Starting it again while its run is active continues supervising that run. It never starts a second one.
set -euo pipefail
umask 077
bundle=$(cd "$(dirname "$0")" && pwd)
case "${1:-}" in trial) duration=1800 ;; release) duration=7200 ;; endurance) duration=172800 ;; *) echo "Use trial, release or endurance" >&2; exit 2 ;; esac
unset COMPOSE_FILE COMPOSE_PROFILES
active=$bundle/active          # holds the run directory from setup until the run ends
paused=$bundle/paused-timers   # update timers to start again when the run ends
refuse() { echo "Not starting: $*" >&2; exit 3; }

# The monitor inherits this lock, so it also covers a monitor that outlives this script.
exec 9>/run/lock/sutra-ha.lock
flock -n 9 || refuse "another run is supervised on this host"

# Package updates can restart services, this one included, and compete for CPU and disk.
pause_updates() {
  command -v systemctl >/dev/null || return 0
  local t
  for t in apt-daily.timer apt-daily-upgrade.timer; do
    if systemctl is-active -q "$t"; then echo "$t" >> "$paused"; systemctl stop "$t"; fi
  done
}
finish() {
  docker compose stop -t 6 || true
  if [[ -s $paused ]]; then xargs systemctl start < "$paused" || true; fi
  rm -f "$paused" "$active"
}
# A service restart or stop sends SIGTERM. Leave the run going so the next start can continue it.
trap 'trap - EXIT; echo "Supervisor stopped. The run continues without a monitor: $(cat "$active" 2>/dev/null)" >&2; exit 143' TERM HUP INT

resume=
if [[ -s $active ]]; then
  d=$(cat "$active")
  cd "$d"
  [[ $(cat duration) = "$duration" ]] || refuse "$d is active in the other mode"
  export COMPOSE_PROJECT_NAME=$(basename "$d")
  trap finish EXIT
  if [[ ! -s out/starts.tsv ]]; then echo "The run was interrupted during setup and has been stopped: $d" >&2; exit 1; fi
  resume=--resume
else
  running=$(docker ps --filter name=sutra-ha- --format '{{.Names}}')
  [[ -z $running ]] || refuse "containers from another run are up:" $running
  if command -v systemctl >/dev/null; then
    case $(systemctl is-active apt-daily.service apt-daily-upgrade.service || true) in
      *activating*) refuse "a package update is running. Try again when it is done" ;;
    esac
  fi
  export COMPOSE_PROJECT_NAME=sutra-ha-$(openssl rand -hex 4)
  d=$bundle/$COMPOSE_PROJECT_NAME
  mkdir "$d" "$d/out" "$d/first" "$d/second"
  cp "$bundle"/{revision,monitor.py,prepare.sh,nginx.conf,compose.yaml} "$d/"
  cd "$d"
  # Keep the databases on this disk instead of Docker's default location.
  sed -i 's#\[first:/var#[./first:/var#; s#\[second:/var#[./second:/var#' compose.yaml
  grep -q '\[./first:' compose.yaml && grep -q '\[./second:' compose.yaml
  echo "$duration" > duration
  printf 'DB_PASS=%s\nLAB_KEY=%s\nDURATION=%s\n' "$(openssl rand -hex 18)" "$(openssl rand -hex 22)" "$duration" > .env
  chown 10001 out
  echo "$d" > "$active"
  trap finish EXIT
  pause_updates
  docker compose config -q
  docker build -q -t "$COMPOSE_PROJECT_NAME:trial" "$bundle/image"
  sh prepare.sh
  docker compose up -d driver
  for i in {1..60}; do [[ -s out/starts.tsv ]] && break; sleep 1; done
  test -s out/starts.tsv
  echo "$d" > "$bundle/latest-$1"
fi

# A test failure ends the run. A killed monitor (exit status above 128) continues where it left off.
for attempt in {1..6}; do
  code=0
  python3 -u monitor.py $resume >> out/events.jsonl 2>> errors.log || code=$?
  (( code > 128 )) || exit "$code"
  echo "The monitor was killed (status $code)" >&2
  resume=--resume
  sleep 5
done
exit "$code"
