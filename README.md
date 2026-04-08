# doctl DevEx redesign — implementation kit

This repository pairs **strategy docs** with a **vendored clone of upstream `doctl`** where DevEx work lands as real Go changes.

| Artifact | Path |
|----------|------|
| Upstream clone (implement here) | [`doctl/`](doctl/) — [github.com/digitalocean/doctl](https://github.com/digitalocean/doctl) |
| Native `doctl capabilities` | [`doctl/commands/capabilities.go`](doctl/commands/capabilities.go), JSON schema [`doctl/schemas/capabilities-v1.schema.json`](doctl/schemas/capabilities-v1.schema.json) |
| JSON / exit-code contract (spec) | [docs/JSON_OUTPUT_CONTRACT.md](docs/JSON_OUTPUT_CONTRACT.md) |
| Capabilities design notes | [docs/CAPABILITIES.md](docs/CAPABILITIES.md) |
| Preview / dry-run (spec + future native flags) | [docs/PREVIEW_AND_DRY_RUN.md](docs/PREVIEW_AND_DRY_RUN.md) |
| User research (wave 1) | [research/user-research-wave1.md](research/user-research-wave1.md), [research/recruitment-blurb.md](research/recruitment-blurb.md) |
| Agent golden-path harness | [agent-harness/](agent-harness/) |

## Build and try `capabilities`

```bash
cd doctl
go build -o bin/doctl ./cmd/doctl
./bin/doctl capabilities -o json | head
./bin/doctl capabilities --format tree
```

## Agent harness

Uses `../doctl/bin/doctl` when present, otherwise `doctl` on `PATH`:

```bash
./agent-harness/run.sh
```

## Contributing changes upstream

Fork [digitalocean/doctl](https://github.com/digitalocean/doctl), cherry-pick or replay commits from `doctl/`, and open a PR against upstream.
