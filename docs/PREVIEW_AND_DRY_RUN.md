# Preview and dry-run

## Goal

Support **intent → preview → execute** loops for humans and agents without surprise mutations.

## Current status

A shell wrapper was **removed** in favor of implementing safety features **inside** [`doctl/`](../doctl/) (see upstream patterns for `--force`, confirmations, etc.).

Recommended native direction:

| Feature | Notes |
|---------|--------|
| Per-command `--dry-run` | Where the API supports validation-only requests |
| Global `--preview` | Emit JSON plan; pair with `capabilities` for agent routing |

## Limitations

Until native dry-run exists, agents should prefer **read-only** listing before mutating calls, and enforce `digitalocean.com/operation` hints from `doctl capabilities -o json`.
