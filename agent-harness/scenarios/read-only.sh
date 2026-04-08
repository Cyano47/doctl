#!/usr/bin/env bash
set -euo pipefail

DOCTL="${DOCTL:-doctl}"
HARNESS_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
# shellcheck source=/dev/null
source "$HARNESS_ROOT/lib/json.sh"
# shellcheck source=/dev/null
source "$HARNESS_ROOT/lib/metrics.sh"

scenario_version() {
  local name="read-only.version"
  local start
  start="$(python3 -c 'import time; print(int(time.time()*1000))')"
  local out
  local ec=0
  out="$("$DOCTL" version -o json 2>/dev/null)" || ec=$?
  local end
  end="$(python3 -c 'import time; print(int(time.time()*1000))')"
  local duration=$((end - start))
  local parse_ok=0
  if printf '%s' "$out" | json_valid_pipe; then
    parse_ok=1
  fi
  _emit_metric "$name" "$ec" "$parse_ok" "$duration" "false" "true"
}

# Human help is not JSON; parse_ok should be false (agents must not assume JSON here).
scenario_help_text() {
  local name="read-only.help-text"
  local start
  start="$(python3 -c 'import time; print(int(time.time()*1000))')"
  local out
  local ec=0
  out="$("$DOCTL" help 2>/dev/null)" || ec=$?
  local end
  end="$(python3 -c 'import time; print(int(time.time()*1000))')"
  local duration=$((end - start))
  local parse_ok=0
  if printf '%s' "$out" | json_valid_pipe; then
    parse_ok=1
  fi
  _emit_metric "$name" "$ec" "$parse_ok" "$duration" "false" "false"
}

scenario_capabilities_json() {
  local name="read-only.capabilities-json"
  local start
  start="$(python3 -c 'import time; print(int(time.time()*1000))')"
  local out
  local ec=0
  out="$("$DOCTL" capabilities -o json 2>/dev/null)" || ec=$?
  local end
  end="$(python3 -c 'import time; print(int(time.time()*1000))')"
  local duration=$((end - start))
  local parse_ok=0
  if printf '%s' "$out" | json_valid_pipe; then
    parse_ok=1
  fi
  _emit_metric "$name" "$ec" "$parse_ok" "$duration" "false" "true"
}

run_read_only() {
  scenario_version
  scenario_help_text
  scenario_capabilities_json
}
