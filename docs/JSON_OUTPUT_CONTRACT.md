# doctl JSON output and exit-code contract

This document defines a **normative contract** for machine-readable CLI behavior and records a **representative audit** of friction points typical of infrastructure CLIs (including historical `doctl` issues). Use it as a checklist for CI, agent harnesses, and regression tests.

## 1. Goals

| Consumer | Need |
|----------|------|
| **AI agents** | Parse every success and failure without ambiguous prose; stable field names; correlation IDs. |
| **Automation** | Same flags on all commands; predictable exit codes; stderr vs stdout split. |
| **Humans** | Default remains readable tables; JSON is opt-in via global flag or env. |

## 2. Global behavior

### 2.1 Output modes

- **Normative:** Support `--output` / `-o` with at least `text` (default) and `json` on **all** commands that emit structured data or errors suitable for parsing.
- **Normative:** Support `DOCTL_OUTPUT=json` (or equivalent) as a global default for non-interactive sessions.
- **Normative:** When `-o json`, **stdout** is JSON only (no log lines mixed in). Progress, hints, and deprecation warnings go to **stderr** or a nested field in the JSON envelope (see §2.3).

### 2.2 JSON envelope (recommended)

For list/get operations, prefer a single top-level object:

```json
{
  "schema_version": "doctl.cli.v1",
  "command": "compute droplet list",
  "request_id": "abc-123",
  "exit_hint": "success",
  "data": [ ]
}
```

For errors:

```json
{
  "schema_version": "doctl.cli.v1",
  "error": {
    "code": "RATE_LIMITED",
    "message": "human readable",
    "http_status": 429,
    "request_id": "abc-123",
    "details": {}
  }
}
```

**Rationale:** Agents can branch on `error.code` and attach `request_id` to support tickets without scraping stderr.

### 2.3 Exit codes

| Code | Meaning | Agent action |
|------|---------|----------------|
| `0` | Success | Parse stdout JSON |
| `1` | User error (bad flags, validation) | Fix command; do not retry blindly |
| `2` | Usage / help | Show help or repair invocation |
| `3` | Auth / permission | Refresh token or scope |
| `4` | Remote client error (4xx) | Map from API; possibly fix input |
| `5` | Remote server / network (5xx, timeout) | Retry with backoff |
| `6` | Conflict / state (409, precondition) | Refresh state and reconcile |

**Note:** Existing `doctl` may not use this full set; this contract is the **target** for convergence. Until then, harnesses should map HTTP status from JSON error bodies.

## 3. Audit findings (representative)

These categories reflect common infra-CLI issues; validate against the current `doctl` release in CI.

| Area | Risk | Example / symptom | Mitigation |
|------|------|-------------------|------------|
| **Output flag consistency** | High | Some commands ignore `-o json` or mix text | Per-command tests; single code path for rendering |
| **Version command** | Medium | `doctl version` JSON shape changes | Pin `schema_version`; integration test |
| **Empty results** | Medium | Empty list is `[]` vs `null` vs message | Document; always `data: []` in envelope |
| **Pagination** | High | Page cursors only in headers | Expose `links.pages` in JSON body |
| **Partial errors** | High | Bulk delete: some fail | Array of per-resource results with `status` |
| **Streaming / actions** | Medium | Long polls print dots to stdout | Use stderr for progress; JSON only on completion |

References: upstream issues such as JSON flag respect on auth subcommands are illustrative of the **consistency** class of bugs ([doctl#1543](https://github.com/digitalocean/doctl/issues/1543)).

**Native discovery:** `doctl capabilities -o json` (see [`doctl/commands/capabilities.go`](../doctl/commands/capabilities.go)) emits a versioned manifest for agents.

## 4. Command matrix (maintenance checklist)

Maintainers can extend this table per release.

| Command group | `-o json` | Stable keys | Exit code rules | Notes |
|---------------|-----------|-------------|-----------------|-------|
| `compute droplet list` | required | `id`, `name`, `region` | 0 = success | |
| `compute droplet create` | required | created droplet object | 0 = created; 4/5 = API | |
| `compute droplet delete` | required | `id` | 0 = deleted | Idempotency policy documented |
| `kubernetes cluster get` | required | cluster spec | | Large nested objects |
| Auth / context | required | tokens metadata | | Historically sensitive to output mode |

## 5. CI recommendations

1. **Golden JSON:** Snapshot tests for `-o json` on representative commands (with recorded fixtures, secrets redacted).
2. **Lint:** Forbid `fmt.Print` to stdout in JSON code paths.
3. **Exit code:** Script that asserts exit code class for mocked 401/429/500 responses.

## 6. Unknowns (validate with telemetry)

- Proportion of users who set global JSON via env vs flag.
- Whether nested `error.details` should mirror DigitalOcean API error bodies 1:1.
