# dzero

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Declarative **down / up / reset** pipelines for **Docker Compose** stacks — same philosophy as [kzero](https://github.com/hrodrig/kzero), without Kubernetes.

**dzero does not ship or embed any stack CLI.** You set `command.program` to a binary on your machine (it must support `<program> down|up <service>`). Tooling and service names live only in your own configs.

## Features (v1 MVP)

- YAML contract: `dzero.yaml`, tiers, hooks, dry-run / live, fail-fast
- Steps: `service.<name>`, `tier.<name>`, `custom:` (optional `compose.*` parsed, not executed yet)
- Commands: `analyze`, `down`, `up`, `reset`, `version`
- MIT · GoReleaser-ready · TDD baseline in `docs/SPECIFICATIONS.md`

## Quick start

```bash
git clone https://github.com/hrodrig/dzero.git
cd dzero
make build
./bin/dzero analyze -c configs/dzero.compose-tiers.yml
```

Copy a sample config, set `command.program` to your stack CLI, then set `run.mode: live` when ready.

## Sample: tiered Compose stack

`configs/dzero.compose-tiers.yml` defines tiers `infra`, `stores`, `core`, `backend`. Default pipeline stops **backend** only on `down` and brings tiers up in order on `up`.

## Relation to kzero

| Project | Target |
|---------|--------|
| **kzero** | Kubernetes / Helm pipelines |
| **dzero** | External stack CLI + Docker Compose pipelines |

## Development

```bash
make test
make lint
```

## License

MIT — see [LICENSE](LICENSE).
