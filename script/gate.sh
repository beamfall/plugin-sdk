#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

# >>> machine gate slot (CORE-1470)
# The full gate runs under core's machine-wide gate slot, so one full gate runs on the machine at a
# time across repositories. The cheap checks (this block's own contract test and gofmt) run first and
# stop a red gate before it queues. A waiting gate prints the holder and its queue position;
# BEAMFALL_GATE_SLOT_NOWAIT=1 exits 69 with GATE_SLOT_BUSY instead, and
# `python3 ../beamfall/script/gate-slot.py --status` shows the queue. A gate started under a slot
# holder re-enters without queueing. Without a core checkout (CORE_REPO, or ../beamfall) the gate says
# so and runs without the slot. Named steps and self-test runs do not queue.
if [ "${BEAMFALL_GATE_BODY:-}" = 1 ]; then
  unset BEAMFALL_GATE_BODY
elif { [ "$#" -eq 0 ] || [ "$1" = gate ]; } && [ "${BEAMFALL_GATE_SELF_TEST:-0}" != 1 ]; then
  echo "== machine gate slot contract =="
  script/gate_slot_test.sh
  echo "== gofmt =="
  fmt_out="$(gofmt -l .)"
  if [ -n "$fmt_out" ]; then
    echo "gofmt: files need formatting:"
    echo "$fmt_out"
    exit 1
  fi
  gate_core="${CORE_REPO:-${BEAMFALL_SERVER_REPO:-../beamfall}}"
  if [ -f "$gate_core/script/gate-slot.py" ]; then
    BEAMFALL_GATE_BODY=1 exec python3 "$gate_core/script/gate-slot.py" -- "$PWD/script/gate.sh" "$@"
  fi
  echo "gate: no core checkout at $gate_core (set CORE_REPO); running without the machine gate slot" >&2
fi
# <<< machine gate slot

lint_cache="${GOLANGCI_LINT_CACHE:-${TMPDIR:-/tmp}/beamfall-plugin-sdk-golangci-cache}"
lint_lock_file="${lint_cache}.gate-lock"
lint_owner_file="${lint_lock_file}.owner"
lint_lock_timeout="${BEAMFALL_LINT_LOCK_TIMEOUT_SECONDS:-60}"
lint_lock_token=""
coverage_floor_file="${BEAMFALL_COVERAGE_FLOOR_FILE:-testing/coverage-floor.json}"

case "$lint_lock_timeout" in
  ""|*[!0-9]*)
    echo "invalid BEAMFALL_LINT_LOCK_TIMEOUT_SECONDS: $lint_lock_timeout" >&2
    exit 2
    ;;
esac

owner_field() {
  local field="$1"
  awk -F= -v field="$field" '$1 == field {sub(/^[^=]*=/, ""); print; exit}' "$lint_owner_file" 2>/dev/null \
    | tr -d '\r\n' \
    | cut -c1-160 \
    || true
}

release_lint_owner() {
  [ -n "$lint_lock_token" ] || return 0
  [ "$(owner_field token)" = "$lint_lock_token" ] || return 0
  rm -f "$lint_owner_file"
  lint_lock_token=""
}

run_lint_under_lock() {
  local now
  now="$(date +%s)"
  lint_lock_token="$$.${now}"
  printf 'pid=%s\nstarted=%s\ncwd=%s\ntoken=%s\n' "$$" "$now" "$PWD" "$lint_lock_token" >"$lint_owner_file"
  trap release_lint_owner EXIT
  trap 'release_lint_owner; exit 130' INT
  trap 'release_lint_owner; exit 143' TERM
  export GOLANGCI_LINT_CACHE="$lint_cache"
  golangci-lint run ./...
}

report_lint_lock_timeout() {
  local now owner_pid owner_started owner_age owner_cwd
  now="$(date +%s)"
  owner_pid="$(owner_field pid)"
  owner_started="$(owner_field started)"
  owner_cwd="$(owner_field cwd)"
  owner_age="unknown"
  case "$owner_started" in
    ""|*[!0-9]*|?????????????*) ;;
    *)
      owner_age=$((now - owner_started))
      [ "$owner_age" -ge 0 ] || owner_age=0
      ;;
  esac
  echo "golangci-lint lock timeout: waited=${lint_lock_timeout}s owner_pid=${owner_pid:-unknown} owner_age=${owner_age}s owner_cwd=${owner_cwd:-unknown} lock=$lint_lock_file" >&2
}

run_lint_with_lock() {
  local rc
  mkdir -p "$lint_cache"
  set +e
  if command -v lockf >/dev/null 2>&1; then
    lockf -k -s -t "$lint_lock_timeout" "$lint_lock_file" "$0" --lint-under-lock
    rc=$?
  elif command -v flock >/dev/null 2>&1; then
    flock -E 75 -w "$lint_lock_timeout" "$lint_lock_file" "$0" --lint-under-lock
    rc=$?
  else
    echo "golangci-lint serialization requires lockf or flock" >&2
    rc=2
  fi
  set -e
  if [ "$rc" -eq 75 ]; then
    report_lint_lock_timeout
    return 1
  fi
  return "$rc"
}

run_package_coverage() {
  local coverage_profile
  coverage_profile="$(mktemp "${TMPDIR:-/tmp}/beamfall-plugin-sdk-coverage.XXXXXX")"
  trap 'rm -f "$coverage_profile"' EXIT
  trap 'rm -f "$coverage_profile"; exit 130' INT
  trap 'rm -f "$coverage_profile"; exit 143' TERM

  go test -covermode=atomic -coverprofile="$coverage_profile" ./...
  python3 - "$coverage_floor_file" "$coverage_profile" <<'PY'
import json
import subprocess
import sys
from decimal import Decimal, Inexact, localcontext


def unique_floors(pairs):
    result = {}
    for pkg, floor in pairs:
        if pkg in result:
            raise SystemExit(f"duplicate coverage floor for {pkg}")
        result[pkg] = floor
    return result


floor_path, profile_path = sys.argv[1], sys.argv[2]
with open(floor_path, encoding="utf-8") as f:
    floors = json.load(f, object_pairs_hook=unique_floors,
                       parse_int=Decimal, parse_float=Decimal, parse_constant=Decimal)
packages = subprocess.check_output(["go", "list", "./..."], text=True).splitlines()

if not isinstance(floors, dict) or not floors:
    raise SystemExit(f"no coverage floors found in {floor_path}")
for pkg, floor in floors.items():
    if (not isinstance(floor, Decimal) or not floor.is_finite()
            or floor.is_signed() or floor > 100):
        raise SystemExit(f"invalid coverage floor for {pkg}: {floor!r}")
    if pkg not in packages:
        raise SystemExit(f"coverage floor names unknown package {pkg}")

# Deduplicate (file, span, num_stmts) blocks across atomic counts (matching go tool cover).
blocks = {}
with open(profile_path, encoding="utf-8") as f:
    for line in f:
        line = line.strip()
        if not line or line.startswith("mode:"):
            continue
        loc, stmts_s, count_s = line.split()
        file_path, span = loc.split(":", 1)
        pkg = file_path.rsplit("/", 1)[0]
        stmts = int(stmts_s)
        count = int(count_s)
        key = (pkg, file_path, span, stmts)
        blocks[key] = blocks.get(key, 0) + count

totals = {}
covered = {}
for (pkg, _fp, _span, stmts), count in blocks.items():
    totals[pkg] = totals.get(pkg, 0) + stmts
    if count > 0:
        covered[pkg] = covered.get(pkg, 0) + stmts

failed = False
for pkg in packages:
    if pkg not in floors:
        raise SystemExit(f"missing coverage floor for {pkg}")
    floor = floors[pkg]
    total = max(1, totals.get(pkg, 0))
    numerator = 100 * covered.get(pkg, 0)
    # Cross-multiply with enough digits for the full product. Never round a floor down.
    with localcontext() as ctx:
        ctx.prec = len(floor.as_tuple().digits) + len(str(total))
        ctx.traps[Inexact] = True
        required = floor * total
    if numerator < required:
        print(f"coverage for {pkg} is {numerator / total:.1f}%, below {floor}% floor", file=sys.stderr)
        failed = True
if failed:
    raise SystemExit(1)
PY

  rm -f "$coverage_profile"
  trap - EXIT INT TERM
}

if [ "${1:-}" = "--lint-under-lock" ]; then
  run_lint_under_lock
  exit $?
fi

if [ "${1:-}" = "--coverage-only" ]; then
  run_package_coverage
  exit 0
fi

# --static (CORE-4887): everything below except `go test ./...` and the coverage floors, for
# `make gate-affected-static`; `make gate-affected` runs the tests the change reaches through corvint.
static_only=0
if [ "${1:-}" = "--static" ]; then
  static_only=1
fi

if [ "${BEAMFALL_GATE_SELF_TEST:-0}" != 1 ]; then
  echo "== gate-affected contract =="
  script/gate-affected_test.sh
fi

if [ "${BEAMFALL_GATE_SELF_TEST:-0}" != 1 ]; then
  echo "== gate concurrency contract =="
  script/gate_test.sh
fi

if [ "${BEAMFALL_GATE_SELF_TEST:-0}" != 1 ]; then
  # The downstream-fanout proof is only worth what the gate re-runs. Left out of the
  # gate, its receipt attests to one manual invocation at one head and cannot protect
  # the fanout contract from regression thereafter. It uses the fake transport suite,
  # so it needs no network and no downstream credentials.
  echo "== sdk consumer fanout contract =="
  script/sdk-consumer-fanout_test.sh
fi

if [ "${BEAMFALL_GATE_SELF_TEST:-0}" != 1 ]; then
  echo "== sdk.Version consumer listing =="
  script/sdk-version-consumers_test.sh
fi

if [ "${BEAMFALL_GATE_SELF_TEST:-0}" != 1 ]; then
  echo "== generated docs drift =="
  script/gen-docs_test.sh
fi

if [ "${BEAMFALL_GATE_SELF_TEST:-0}" != 1 ]; then
  # The receipt validator's negative controls: every accept fixture must pass and
  # every reject fixture must fail, so a validator that has degraded into a no-op
  # fails the gate. `go test` also runs them, but skips silently without python3;
  # running them here makes a missing interpreter a hard failure.
  echo "== downstream receipt validator controls =="
  python3 -I contracts/validate-downstream-receipt.py --controls
fi

if [ "${BEAMFALL_GATE_SELF_TEST:-0}" != 1 ]; then
  # Pinned actions with exact version comments, `permissions: {}` defaults and explicit
  # per-job grants (CORE-0502); the check proves itself red on planted workflows first.
  echo "== workflow least-authority policy =="
  python3 -I script/workflow_policy.py
fi

echo "== release identity =="
go test ./... -run 'TestReleaseVersion(Context|Invariant)$' -count=1
while IFS= read -r head_tag; do
  [ -n "$head_tag" ] || continue
  GITHUB_REF_TYPE=tag GITHUB_REF_NAME="$head_tag" \
    go test ./... -run 'TestReleaseVersionContext$' -count=1
done < <(git tag --points-at HEAD --list 'v*')

echo "== gofmt =="
fmt_out="$(gofmt -l .)"
if [ -n "$fmt_out" ]; then
  echo "gofmt: files need formatting:"
  echo "$fmt_out"
  exit 1
fi

echo "== go vet =="
go vet ./...

if [ "$static_only" = 1 ]; then
  echo "== go test, per-package coverage: skipped (--static) =="
elif [ "${BEAMFALL_GATE_SELF_TEST:-0}" != 1 ]; then
  echo "== go test + per-package coverage =="
  run_package_coverage
else
  echo "== go test =="
  go test ./...
fi

echo "== golangci-lint =="
run_lint_with_lock

if [ "$static_only" = 1 ]; then
  echo "STATIC GATES GREEN (not a merge gate: run script/gate.sh)"
else
  echo "ALL GATES GREEN"
fi
