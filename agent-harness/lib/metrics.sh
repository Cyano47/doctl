#!/usr/bin/env bash
# shellcheck shell=bash

_emit_metric() {
  local scenario="$1"
  local exit_code="$2"
  local parse_ok="$3"
  local duration_ms="$4"
  local flake="${5:-false}"
  local expect_json="${6:-true}"
  export M_SCENARIO="$scenario"
  export M_EXIT="$exit_code"
  export M_PARSE="$parse_ok"
  export M_DUR="$duration_ms"
  export M_FLAKE="$flake"
  export M_EXPECT_JSON="$expect_json"
  local line
  line="$(python3 <<'PY'
import json
import os
print(json.dumps({
    "scenario": os.environ["M_SCENARIO"],
    "exit_code": int(os.environ["M_EXIT"]),
    "parse_ok": os.environ["M_PARSE"] == "1",
    "duration_ms": int(os.environ["M_DUR"]),
    "flake": os.environ["M_FLAKE"] == "true",
    "expect_json": os.environ["M_EXPECT_JSON"] == "true",
}))
PY
)"
  echo "$line"
  if [[ -n "${METRICS_FILE:-}" ]]; then
    echo "$line" >>"$METRICS_FILE"
  fi
}
