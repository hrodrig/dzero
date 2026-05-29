# dzero v1 Specifications (TDD Baseline)

## 1. Purpose

`dzero` is a Go CLI that executes declarative, ordered workload pipelines for **Docker Compose** stacks. The engine invokes an **operator-configured external program** (`command.program`) for each service — typically `<program> down <name>` or `<program> up <name>`. Optional `compose:` / `compose.*` steps are part of the config contract; live `docker compose` execution is deferred beyond v1 MVP.

**No third-party stack CLI is bundled or named in this repository.** Compatibility with your environment is validated only through your local config and tests.

This document is the source of truth for behavior and test expectations. Design parallels [kzero](https://github.com/hrodrig/kzero) (declarative phases, hooks, fail-fast) but targets host/stack services instead of Kubernetes.

## 2. Scope (v1 MVP)

### In scope
- Declarative config from YAML (`dzero.yaml` or `--config`).
- Phases: `down`, `up`, `reset` (`down` then `up`).
- Phase hooks: `pre-down`, `post-down`, `pre-up`, `post-up`, `on-error`.
- Per-step hooks: `pre`, `post` on map steps.
- Pipeline step types:
  - `service.<name>` → `<command.program> down|up <name>`
  - `tier.<name>` → expand to all services in `tiers.<name>.services` (reverse order on `down`)
  - `custom: <script>`
- `compose` steps: parsed and validated; **not executed** in v1 (warnings on analyze/run).
- Run modes: `dry-run` (plan only) and `live`.
- `analyze` — validate and print planned invocations.

### Out of scope (v1)
- Kubernetes, Helm, embedding any specific stack product.
- `compose.*` live execution (docker compose).
- Automatic retries (`retry` block is contract-only).
- Parallel workers (`run.worker_concurrency` stored, not used).
- Notifications (`notify` stored, not sent).

## 3. Configuration Contract

### Required top-level keys
- `schema_version` (`"1.0"`)
- `pipelines`
- `run` with `mode`

### Sections
- `lab` — metadata (name, environment, description)
- `tiers.<name>.services` — ordered service list for tier steps
- `command.program` — path to external CLI (**required in live mode** when pipelines use `service` or `tier` steps)
- `client.id`, `hooks`, `notify`, `retry`, `run`

### External program contract (v1)

For each service step in phase `down` or `up`, live mode runs:

```text
<command.program> <phase> <service-name>
```

where `<phase>` is the literal string `down` or `up`. Operators must ensure their CLI matches this argv shape (or wrap it in a thin script referenced as `command.program`).

### Pipeline syntax
- String: `service.api`, `tier.backend`, `compose.stack` (compose: planned only)
- Map: `tier.app: { pre: ./x.sh }`, `custom: ./script.sh`, `compose: ./docker-compose.yml`

### Tier ordering
- **up**: services in YAML list order (first → last)
- **down**: reverse of list order (last → first)

## 4. Command Behavior

Same fail-fast semantics as kzero: phase `post-*` skipped on failure; `reset` does not run `up` if `down` failed; per-step `post` only after successful main action.

## 5. Environment variables (hooks)

| Variable | Meaning |
|----------|---------|
| `DZERO_PHASE` | `down` or `up` |
| `DZERO_PIPELINE_STEP_INDEX` | Step index |
| `DZERO_STEP_HOOK` | `pre` or `post` |
| `DZERO_STEP_REF` | Compact ref when set |
| `DZERO_STEP_TYPE`, `DZERO_STEP_NAME` | Step kind and target |
| `DZERO_COMMAND_PROGRAM` | Set when `command.program` is configured |

## 6. TDD acceptance tests

Implemented under `internal/config`, `internal/engine`, `internal/cli`:
- Config load: minimal, tier, unknown tier, invalid step, live requires `command.program`
- Engine: hook order, reset skip up, live argv, tier expansion, lab sample dry-run
- CLI: subcommands, analyze on lab config

## 7. Definition of Done (v1 MVP)

- `go test ./...` passes
- `configs/dzero.compose-tiers.yml` validates with `dzero analyze -c ...`
- `make build` produces `./bin/dzero`
