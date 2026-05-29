# dzero documentation

- **[SPECIFICATIONS.md](SPECIFICATIONS.md)** — v1 behavior contract and TDD baseline
- Sample configs: `../configs/dzero.sample.yml`, `../configs/dzero.compose-tiers.yml`

Quick start:

```bash
make build
./bin/dzero analyze -c configs/dzero.compose-tiers.yml
```

Set `command.program` in your own config copy before `run.mode: live`.
