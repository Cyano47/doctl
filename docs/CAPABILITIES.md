# `doctl capabilities` — design specification

## Implementation status

The command is implemented in the cloned tree:

- **Command:** [`doctl/commands/capabilities.go`](../doctl/commands/capabilities.go)
- **JSON Schema:** [`doctl/schemas/capabilities-v1.schema.json`](../doctl/schemas/capabilities-v1.schema.json)

## Purpose

Agents and exploratory users need a **single discoverable entry point** that answers:

- Which subcommands exist?
- Which operations are **mutating** (heuristic + optional annotations)?
- What **OAuth-style scope hints** apply (`read` vs `read` + `write`)?

## Usage

```bash
doctl capabilities -o json
doctl capabilities --mutating-only
doctl capabilities --format tree
doctl capabilities --format flat
```

## Overriding mutating classification

Commands may set the Cobra annotation `digitalocean.com/operation` to `read` or `write`. When unset, mutating behavior is inferred from subcommand names (create, delete, upgrade, etc.).

## Historical note

The shell-based manifest generator was removed in favor of this native implementation.
