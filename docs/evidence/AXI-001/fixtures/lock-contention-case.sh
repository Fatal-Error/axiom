#!/bin/sh
# Synthetic lock contention case (POSIX). Windows not tested (R1/R15).
# Run: sh docs/evidence/AXI-001/fixtures/lock-contention-case.sh
set -eu
ROOT=$(mktemp -d)
trap 'rm -rf "$ROOT"' EXIT
git -C "$ROOT" init -q -b main
GIT_DIR=$(git -C "$ROOT" rev-parse --git-common-dir)
LOCK="$ROOT/$GIT_DIR/axiom-tasks.lock"
# holder acquires the lock in background
python3 -c 'import fcntl,sys,time; h=open(sys.argv[1],"a+b"); fcntl.flock(h,fcntl.LOCK_EX|fcntl.LOCK_NB); print("holder acquired lock"); time.sleep(3)' "$LOCK" &
HOLDER=$!
sleep 1
# second attempt must fail
if python3 -c 'import fcntl,sys; h=open(sys.argv[1],"a+b"); fcntl.flock(h,fcntl.LOCK_EX|fcntl.LOCK_NB)' "$LOCK" 2>/dev/null; then
  echo "ERROR: second lock acquired (should not happen)"
  exit 1
else
  echo "OK: second lock attempt refused"
fi
wait $HOLDER
