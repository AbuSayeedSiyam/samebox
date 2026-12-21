# Contributing

Thanks for helping build Samebox.

## Ground rules

- Be kind. Read [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) — it's enforced.
- Security issues go to the process in [SECURITY.md](SECURITY.md), never a public issue.

## Setup

```bash
git clone https://github.com/AbuSayeedSiyam/samebox
cd samebox
go build ./cmd/samebox
go test ./...
```

New to the codebase? Read [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) (short) and pick a task from [docs/GOOD_FIRST_ISSUES.md](docs/GOOD_FIRST_ISSUES.md).

## Before you open a PR

```bash
go fmt ./...
go vet ./...
go test -race ./...
```

CI additionally runs golangci-lint; run it locally if you can (`golangci-lint run`).

The full CI-equivalent gate is one command: `scripts/verify.sh`.

## What we care about in review

1. **Privacy invariants** — no new network calls, no new secret capture, no raw values. Changes to `internal/security` get extra scrutiny.
2. **Determinism** — comparisons must remain pure functions of their inputs; no clocks, randomness, or map-iteration order leaking into output.
3. **No fabricated advice** — findings may only recommend what the evidence supports. An empty `Recommendation` is better than a guess.
4. **Honest severity** — new rules must justify their severity tier in the PR description.
5. **Tests** — bug fixes need a failing test first; features need coverage of the meaningful paths (not getters).

## Commit style

Small, imperative-subject commits ("capture: recognize deno.json"). PRs: one logical change each, description explains *why*.

## Release notes

User-visible changes get a line in CHANGELOG.md under an "Unreleased" heading as part of the PR.
