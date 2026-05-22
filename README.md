# along

Go rewrite workspace for pi-style agent infrastructure, starting with the `ai` core.

## Scope

This repository keeps the broad `packages/ai` capability surface from `pi` while reimplementing it in Go:

- unified message and streaming protocol
- provider and model registries
- OpenAI compatibility
- Anthropic compatibility
- Codex OAuth/auth plumbing
- image generation registry
- validation, diagnostics, overflow detection, and session-scoped cleanup hooks

The initial scaffold is intentionally `ai`-first. Agent loop, session runtime, and TUI layers come later.

## Layout

```text
cmd/along/           Minimal entrypoint
internal/ai/         AI core packages and registries
internal/ai/auth/    Env and OAuth abstractions
```

## Tooling

- Go toolchain pinned in `.mise.toml`
- Lint config based on the `pi-go` shell, simplified for this smaller scope
- CI runs fmt/test/build on pushes and pull requests
- Repository is prepared for GitButler (`but`) management

## Commands

```bash
make fmt
make test
make build
make check
```
