#!/usr/bin/env bash
# shellcheck shell=bash

# Validate JSON from stdin (handles multiline).
json_valid_pipe() {
  if command -v jq >/dev/null 2>&1; then
    jq -e . >/dev/null 2>&1
    return $?
  fi
  python3 -c "import json,sys; json.load(sys.stdin)" >/dev/null 2>&1
  return $?
}
