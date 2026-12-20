#!/usr/bin/env bash
# Dev tasks for go-deploy-utility. The only place that knows how to build/vet/
# test/scan this repo. CI calls task names only. Keep dev.ps1 behaviourally
# identical.
#
# go-deploy-utility is a Go library (init-devops library shape): it ships no
# image and no binaries, so build is a compile check that writes nothing, and
# the Docker tasks (image, up, down) do not apply and are omitted.
set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
LOG_DIR="$SCRIPT_DIR/logs"
mkdir -p "$LOG_DIR"
cd "$REPO_ROOT"

export NO_COLOR=1

# The example tool is a module of its own, so `./...` stops at its go.mod. build, vet, test
# and scan also run inside it with `go -C`, each in the same task and log; cov stays on the
# root module, whose total is the floor.
EXAMPLE_DIR="examples/minitool"

# --- output helpers ---------------------------------------------------------
c() { printf '\033[%sm%s\033[0m\n' "$1" "$2"; }
step() { c '1;36' "==> $*"; }
ok()   { c '1;32' "ok: $*"; }
warn() { c '1;33' "warn: $*"; }
die()  { c '1;31' "error: $*"; exit 1; }

now() { date +%Y-%m-%dT%H:%M:%S%z; }

# Truncate this task's log with a header, then everything tees onto it.
log_begin() {
  printf '=== %s | %s ===\n' "$(now)" "$1" > "$LOG_DIR/$1.log"
}

# finish <task> <exit-code> <elapsed-seconds>
finish() {
  local task=$1 code=$2 secs=$3 status
  if [ "$code" -eq 0 ]; then status=OK; else status="FAILED (exit $code)"; fi
  printf '%s | %s | %ss | %s\n' "$(now)" "$task" "$secs" "$status" \
    | tee -a "$LOG_DIR/$task.log"
}

# Strip ANSI/CSI so logs stay readable plain text.
strip_csi() { sed -E $'s/\x1b\\[[0-9;?]*[a-zA-Z]//g'; }

# run <task> <cmd...> -- tees combined output, returns the command's code.
run() {
  local task=$1; shift
  "$@" 2>&1 | strip_csi | tee -a "$LOG_DIR/$task.log"
  return "${PIPESTATUS[0]}"
}

# --- tasks ------------------------------------------------------------------
# A library has nothing to ship, so build compiles every package and writes
# nothing: no dist/, no version stamp, and TARGET_OS/TARGET_ARCH are ignored.
# The example is built after the module, and both always run.
task_build() {
  local code=0
  run build go build ./... || code=$?
  run build go -C "$EXAMPLE_DIR" build -o /dev/null ./... || code=$?
  return "$code"
}

# Static analysis, plus a formatting CHECK. `gofmt -l` only LISTS unformatted
# files -- it never writes -- so drift is REPORTED here, never silently fixed:
# a gate that repairs what it is measuring proves nothing. vet and the format
# check both always run and both report, so one pass shows every problem
# instead of hiding vet errors behind a formatting failure.
task_vet() {
  local code=0
  run vet go vet ./... || code=$?
  run vet go -C "$EXAMPLE_DIR" vet ./... || code=$?
  # The selected toolchain's own gofmt, not whichever one is first on PATH.
  local gofmt
  gofmt="$(go env GOROOT)/bin/gofmt"
  if [ ! -x "$gofmt" ]; then
    echo "gofmt not found at $gofmt: it ships with the Go toolchain, so this is a broken install" \
      | tee -a "$LOG_DIR/vet.log"
    return 1
  fi
  local unformatted
  unformatted=$("$gofmt" -l .)
  if [ -n "$unformatted" ]; then
    {
      echo 'gofmt: these files are not formatted:'
      echo "$unformatted"
      echo "fix with: gofmt -w $(echo "$unformatted" | tr '\n' ' ' | sed 's/ *$//')"
    } | tee -a "$LOG_DIR/vet.log"
    if [ "$code" -eq 0 ]; then code=1; fi
  fi
  return "$code"
}

# have_race <task> -- the race detector needs cgo, so a C compiler. Returns 0 when
# gcc is on PATH (race on), 1 when it is not (race off, said in the log), 2 when
# it is not and CI is set: CI must not pass without the detector.
have_race() {
  if command -v gcc >/dev/null 2>&1; then
    echo "race: on (CGO_ENABLED=1)" | tee -a "$LOG_DIR/$1.log"
    return 0
  elif [ -n "${CI:-}" ]; then
    echo "error: $1: no gcc on PATH, and CI must run the race detector" | tee -a "$LOG_DIR/$1.log"
    return 2
  fi
  echo "race: off, no gcc on PATH" | tee -a "$LOG_DIR/$1.log"
  return 1
}

# When cov is queued in this invocation (COV_QUEUED, set in the dispatch below)
# test skips the root suite cov runs with coverage on, so `all cov` runs it once; a
# failure in it still fails the run, in cov. The example is not part of cov, so its
# suite always runs here, after the root one.
task_test() {
  local r=0 code=0
  have_race test || r=$?
  [ "$r" -le 1 ] || return 1
  if [ -n "${COV_QUEUED:-}" ]; then
    echo "suite: root skipped here, cov runs it" | tee -a "$LOG_DIR/test.log"
  elif [ "$r" -eq 0 ]; then
    run test env CGO_ENABLED=1 go test -race -count=1 ./... || code=$?
  else
    run test go test -count=1 ./... || code=$?
  fi
  if [ "$r" -eq 0 ]; then
    run test env CGO_ENABLED=1 go -C "$EXAMPLE_DIR" test -race -count=1 ./... || code=$?
  else
    run test go -C "$EXAMPLE_DIR" test -count=1 ./... || code=$?
  fi
  return "$code"
}

# read_floor -- the floor in logs/cov.log: the last total a passing run recorded
# (`floor: N% (...)`), else the last `go tool cover` total line. Empty when there
# is no log. Read in the dispatch, before log_begin truncates the file.
read_floor() {
  local f="$LOG_DIR/cov.log" v
  [ -f "$f" ] || return 0
  v="$(sed -n -E 's/^floor: ([0-9.]+)%.*/\1/p' "$f" | tail -n1)"
  [ -n "$v" ] || v="$(sed -n -E 's/^total:.*[[:space:]]([0-9.]+)%$/\1/p' "$f" | tail -n1)"
  printf '%s' "$v"
}

# Coverage profile -> HTML, and PRINT the total so the footer captures it. The
# floor is the last total a PASSING run recorded in logs/cov.log (local only -- CI
# is a fresh checkout with no prior log). Each run first writes the floor it
# inherited, and writes its own total as the new floor only when it passed and did
# not fall below the inherited one, so a failed, interrupted or lower run never
# lowers the bar. An intended drop is stated in the change and cov.log deleted.
# -coverpkg credits cross-package execution, so a package exercised through
# another one's tests still counts. Under the race detector, atomic mode.
task_cov() {
  local log="$LOG_DIR/cov.log" r=0 line pct
  if [ -n "${COV_FLOOR:-}" ]; then echo "floor: $COV_FLOOR% (inherited)" | tee -a "$log"; fi
  have_race cov || r=$?
  case $r in
    0) run cov env CGO_ENABLED=1 go test -race -covermode=atomic -coverpkg=./... -coverprofile=coverage.out -count=1 ./... || return $? ;;
    1) run cov go test -coverpkg=./... -coverprofile=coverage.out -count=1 ./... || return $? ;;
    *) return 1 ;;
  esac
  go tool cover -html=coverage.out -o coverage.html || return $?
  line="$(go tool cover -func=coverage.out)" || return $?
  line="$(printf '%s\n' "$line" | tail -n1)"
  printf '%s\n' "$line" | tee -a "$log"
  pct="${line##*[[:space:]]}"; pct="${pct%\%}"
  if [ -n "${COV_FLOOR:-}" ] && awk -v t="$pct" -v f="$COV_FLOOR" 'BEGIN{exit !(t+0 < f+0)}'; then
    echo "warn: total $pct% is below the floor $COV_FLOOR%; not recorded" | tee -a "$log"
    warn "coverage fell below the floor"
    return 0
  fi
  echo "floor: $pct% (recorded)" | tee -a "$log"
}

# One task, every applicable check. A library ships no image, so this is the Go
# scan alone. govulncheck reports only vulns reachable from called code, and
# any finding fails the run, because it cannot tell fixable from unfixable. That
# is a known gap against the contract's "unfixable warns" rule, accepted while
# the module depends on the standard library alone, where a toolchain bump fixes.
# NOT `go run ...@version`: that form ignores this go.mod and its toolchain
# pin. `go tool` builds the scanner in this module, at the version go.mod pins. The
# example module carries its own tool line at the same version, since `go tool` resolves
# a tool from the module it runs in.
task_scan() {
  local code=0
  run scan go tool govulncheck ./... || code=$?
  run scan go -C "$EXAMPLE_DIR" tool govulncheck ./... || code=$?
  return "$code"
}

# Local only: the graph is a developer artifact, not a CI output.
task_graphify() {
  [ -n "${CI:-}" ] && { warn "graphify is local-only; skipping in CI"; return 0; }
  command -v graphify >/dev/null || { warn "graphify not on PATH; skipping"; return 0; }
  run graphify graphify update .
}

# --- dispatch ---------------------------------------------------------------
ALL="build vet test"
FULL="build vet test cov scan graphify"

usage() {
  cat <<EOF
usage: $(basename "$0") <task>...

  build vet test cov scan graphify
  all   = $ALL            (what CI runs, as: all cov scan)
  full  = $FULL   (pre-tag sweep)

  test and cov run the race detector where gcc is on PATH (CI fails without one).
  build, vet, test and scan also run in $EXAMPLE_DIR; cov covers the root module only.
EOF
}

expand() {
  case "$1" in
    all)  echo "$ALL" ;;
    full) echo "$FULL" ;;
    *)    echo "$1" ;;
  esac
}

[ $# -eq 0 ] && { usage; exit 0; }
case "${1:-}" in -h|--help|help) usage; exit 0 ;; esac

TASKS=""
for a in "$@"; do TASKS="$TASKS $(expand "$a")"; done

# Every name is checked before anything runs, so a typo late in the list fails
# at once rather than after the tasks ahead of it. Exact and case-sensitive, as
# dev.ps1's $KnownTasks check.
COV_QUEUED=""
for task in $TASKS; do
  type "task_$task" >/dev/null 2>&1 || die "unknown task: $task"
  if [ "$task" = cov ]; then COV_QUEUED=1; fi
done
# The floor is read now: log_begin truncates cov.log when the task starts.
COV_FLOOR=""
if [ -n "$COV_QUEUED" ]; then COV_FLOOR="$(read_floor)"; fi

FAILED=0
for task in $TASKS; do
  step "$task"
  log_begin "$task"
  start=$SECONDS
  code=0
  "task_$task" || code=$?
  finish "$task" "$code" "$((SECONDS - start))"
  if [ "$code" -ne 0 ]; then
    FAILED=1
    warn "$task failed; stopping"
    break   # build/vet/test/scan are all fatal
  fi
  ok "$task"
done
exit "$FAILED"
