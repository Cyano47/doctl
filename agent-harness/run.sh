#!/usr/bin/env bash
# Golden-path agent harness: subprocess doctl, check exit codes and JSON parseability.

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
if [[ -z "${DOCTL:-}" ]]; then
  if [[ -x "$ROOT/../doctl/bin/doctl" ]]; then
    DOCTL="$ROOT/../doctl/bin/doctl"
  else
    DOCTL=doctl
  fi
fi
ONLY="${ONLY:-}"
METRICS_FILE="${METRICS_FILE:-}"

export DOCTL
export METRICS_FILE

if [[ "${AGENT_HARNESS_STRICT:-0}" == "1" ]] && ! command -v jq >/dev/null 2>&1; then
  echo "AGENT_HARNESS_STRICT=1 requires jq" >&2
  exit 1
fi

if ! command -v "$DOCTL" >/dev/null 2>&1; then
  echo "error: '$DOCTL' not on PATH" >&2
  exit 127
fi

run_scenario_read_only() {
  # shellcheck source=/dev/null
  source "$ROOT/scenarios/read-only.sh"
  run_read_only
}

pass_line() {
  python3 -c "import json,sys; d=json.load(sys.stdin); exp=d.get('expect_json', True); ok=d.get('exit_code')==0 and d.get('parse_ok')==exp; sys.exit(0 if ok else 1)"
}

failures=0

if [[ -n "$ONLY" ]]; then
  case "$ONLY" in
    read-only)
      run_scenario_read_only
      ;;
    *)
      echo "unknown scenario: $ONLY" >&2
      exit 2
      ;;
  esac
  exit 0
fi

echo "=== agent-harness: doctl=$DOCTL ==="
while IFS= read -r line; do
  echo "$line"
  if ! echo "$line" | pass_line; then
    failures=$((failures + 1))
  fi
done < <(run_scenario_read_only)

if [[ "$failures" -gt 0 ]]; then
  echo "failures: $failures (check exit_code, parse_ok vs expect_json)" >&2
  exit 1
fi
echo "all scenarios passed"
exit 0
