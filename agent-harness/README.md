# Agent simulation harness

Golden-path scripts exercise **`doctl` with JSON output and exit codes** the way an autonomous agent would: subprocess, parse stdout, branch on exit status.

## Prerequisites

- `doctl` on `PATH`, authenticated (or use read-only commands only).
- `bash`, `python3`, `jq` (optional but recommended).

## Scripts

| File | Purpose |
|------|---------|
| [`run.sh`](run.sh) | Main runner; configurable scenarios |
| [`scenarios/read-only.sh`](scenarios/read-only.sh) | `version -o json`, `help` (non-JSON), `capabilities -o json` |
| [`lib/json.sh`](lib/json.sh) | `json_valid_pipe` for stdout validation |

## Usage

```bash
cd agent-harness
./run.sh              # all scenarios
ONLY=read-only ./run.sh
METRICS_FILE=/tmp/metrics.json ./run.sh
```

## Environment

| Variable | Meaning |
|----------|---------|
| `DOCTL` | Path to binary (default `doctl`) |
| `ONLY` | Run a single scenario name |
| `METRICS_FILE` | Append JSON lines metrics here |
| `AGENT_HARNESS_STRICT` | If `1`, fail on jq missing |

## Metrics

Each run appends one JSON object per scenario:

```json
{
  "scenario": "read-only.version",
  "exit_code": 0,
  "parse_ok": true,
  "duration_ms": 42,
  "flake": false,
  "expect_json": true
}
```

`expect_json` is `false` when stdout must not be valid JSON (e.g. `doctl help`).

`flake` is reserved for retries (not implemented in v1).

## Interpreting results

- **`parse_ok` vs `expect_json`:** For `expect_json: true`, `parse_ok: false` means **agent mis-parse risk** on `-o json` paths.
- **Non-zero exit** on read-only → environment or auth issue; distinguish from contract bugs.
