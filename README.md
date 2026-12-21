<div align="center">

```
 ▄▄▄▄▄▄▄▄▄▄▄▄▄▄   ▄▄▄▄▄▄▄▄▄▄▄▄▄▄
 █ ┌───────────┐ █ █ ┌╌╌╌╌╌╌╌╌╌┐ █
 █ │  S A M E │ █ █ │  B O X │ █
 █ └───────────┘ █ █ └╌╌╌╌╌╌╌╌╌┘ █
 ▀▀▀▀▀▀▀▀▀▀▀▀▀▀   ▀▀▀▀▀▀▀▀▀▀▀▀▀▀
```

**Same machine. Different reality. Find out why.**

[![Go Reference](https://pkg.go.dev/badge/github.com/AbuSayeedSiyam/samebox.svg)](https://pkg.go.dev/github.com/AbuSayeedSiyam/samebox)
[![Go Report Card](https://goreportcard.com/badge/github.com/AbuSayeedSiyam/samebox)](https://goreportcard.com/report/github.com/AbuSayeedSiyam/samebox)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

</div>

---

It works on your machine. It breaks on your teammate's, or in CI, or on the new laptop. You *could* rebuild your environment from scratch and pray — or you could compare the evidence first.

**Samebox** captures a structured fingerprint of a development environment, diffs two snapshots, ranks what actually differs, and hands you a single self-contained HTML report you can attach to a bug report.

> Don't rebuild your environment to find the problem. **Compare the evidence first.**

## The problem

"It works on my machine" isn't an excuse — it's a measurement gap. When two computers run the same project differently, the cause is almost always one of a handful of silent divergences: a different runtime version, PATH ordering that shadows a tool, a lockfile someone didn't commit, an env var that's set in one shell and not the other. Existing tools (Nix, Devbox, mise, Docker) *prevent* divergence by making everyone adopt a new workflow. None of them tell you **why two machines you already have behave differently**. See [docs/COMPETITIVE_ANALYSIS.md](docs/COMPETITIVE_ANALYSIS.md) for the honest landscape.

## Demo

```
$ samebox demo

DEMO MODE - all data below is synthetic, no machine was probed

▸ Two fictional machines, same project 'acme-api':
  A: workstation    macOS 14.6 / arm64 / zsh    - Node 22.11.0, lockfile committed
  B: ci-runner      Ubuntu 22.04 / amd64 / bash - Node 20.18.0, no lockfile

COMPATIBILITY RADAR
Fundamentally different environments: 4 critical differences

Likely explanations, best first:
  1. CPU architecture differs: arm64 vs amd64
  2. .nvmrc declares different Node.js: 22.11.0 vs 20.18.0
  3. Operating system differs: darwin vs linux
  4. .NET is missing on workstation (A)
  ...

FINDINGS (23)

  CRITICAL .nvmrc declares different Node.js: 22.11.0 vs 20.18.0
    workstation (A): 22.11.0
    ci-runner (B): 20.18.0
    The same manifest file (.nvmrc) declares different Node.js versions...
    Next step: Run `git status` and `git diff` on the manifest in both checkouts...

✓ Demo report written to samebox-demo-report.html
```

## Quickstart (under 60 seconds)

```bash
# 1. Try it with zero setup (synthetic data, ~2 seconds):
samebox demo

# 2. On each machine (yours, your teammate's, or CI):
samebox capture -o alice.json
samebox capture -o bob.json        # run on the other machine

# 3. Compare and get the report:
samebox report alice.json bob.json
# → samebox-report.html — open it anywhere, it works offline
```

## Installation

**Precompiled binaries** (Windows/macOS/Linux, AMD64 + ARM64) with checksums from [GitHub Releases](../../releases):

```bash
# macOS / Linux (AMD64 or ARM64, detected automatically):
curl -fsSL https://raw.githubusercontent.com/AbuSayeedSiyam/samebox/main/install.sh | bash

# Windows (PowerShell):
irm https://raw.githubusercontent.com/AbuSayeedSiyam/samebox/main/install.ps1 | iex
```

**go install** (Go 1.26+):

```bash
go install github.com/AbuSayeedSiyam/samebox/cmd/samebox@latest
```

**From source:**

```bash
git clone https://github.com/AbuSayeedSiyam/samebox
cd samebox
go build -o samebox ./cmd/samebox
```

Verify with `samebox doctor`.

## What it captures

| Area | Details |
|---|---|
| Machine | OS + version, CPU arch, kernel, shell, **hashed** hostname |
| Toolchains | git, go, node, npm, yarn, pnpm, python, pip, java, javac, rustc, cargo, dotnet, docker, make, cmake, gcc, clang — present, missing, or timed-out (missing ≠ error) |
| Environment | PATH directories **in order** (home redacted), locale, timezone, names of secret-looking env vars (values never stored) |
| Project | Manifests (go.mod, package.json, .nvmrc, pyproject.toml, Cargo.toml, ...) with declared versions, lockfile presence, content hashes of config files (never contents) |

Everything runs through bounded, read-only probes (`--version` style flags only). **Samebox never executes project code and never makes network calls.**

## Severity model

- **CRITICAL** — commonly breaks builds/runs by itself: different OS family, different architecture, a declared runtime missing on one side, a manifest pinning different versions.
- **WARNING** — often matters: version drift, PATH ordering, missing lockfile, different secret-carrying env vars, shell differences.
- **INFO** — factual but usually harmless: OS minor versions, locale, hostname.

Severity is a **triage label, not a probability**. Every finding separates the *observation* (measured), the *inference* (why it may matter, with confidence), and the *next step* (only when genuinely known — never fabricated advice).

## Example finding

```
WARNING  Node.js version differs: 22.11.0 vs 20.18.0
  alice.json : 22.11.0
  bob.json   : 20.18.0
  alice.json uses Node.js 22.11.0; bob.json uses Node.js 20.18.0. The major
  version differs, which commonly changes language features, stdlib behavior,
  or package compatibility.
  Next step: Check the version the project declares (engines in
  package.json, .nvmrc, go.mod, or equivalent) and align both machines to it.
  id: tool-version:node  confidence: HIGH
```

## Comparison with alternatives

| | Samebox | envdiff (GBerghoff) | mise | Devbox / Nix | devcontainer | act |
|---|---|---|---|---|---|---|
| Diff two existing machines | ✅ | ✅ | — | — | — | — |
| Risk ranking (severity tiers) | ✅ | — | — | — | — | — |
| Self-contained HTML report | ✅ | — | — | — | — | — |
| Manifest/lockfile awareness | ✅ | — | ✅ (own config) | ✅ (own config) | ✅ (own config) | — |
| Works without adopting a workflow | ✅ | ✅ | ❌ | ❌ | ❌ | ❌ |
| Env management / installs | — | — | ✅ | ✅ | ✅ | — |
| Network/service checks | — | partial | — | — | — | — |

Full landscape with sources: [docs/COMPETITIVE_ANALYSIS.md](docs/COMPETITIVE_ANALYSIS.md).

## Privacy

Privacy is a design constraint, not a setting:

- **No telemetry, no network calls, no uploads** — nothing to opt out of.
- Secret-looking env vars (by name *and* by value shape: AWS keys, GitHub PATs, private keys, 40+ char high-entropy tokens) are detected and recorded as **names only**.
- Hostnames are hashed; home directories are redacted to `~`.
- Only file *hashes* of well-known configs are stored, never contents. `.env` files are never read.
- Want proof? `samebox doctor` runs the redaction engine in front of you, and the snapshot JSON is plain text you can inspect.

Details: [docs/PRIVACY.md](docs/PRIVACY.md).

## Platform support

| OS | AMD64 | ARM64 | Notes |
|---|---|---|---|
| Linux | ✅ tested | ✅ builds | `/etc/os-release` for distro version |
| macOS | ✅ builds | ✅ builds | `sw_vers` for version |
| Windows | ✅ builds | ✅ builds | registry for version; `ComSpec` shell |

(Platforms marked "builds" compile and are exercised in CI; "tested" were additionally verified end-to-end during development — see [docs/COMPATIBILITY.md](docs/COMPATIBILITY.md) for what's verified where.)

## Performance

Measured on the development machine (Linux, 2 vCPU) with the bundled benchmarks (`go test -bench=. ./...`):

- Snapshot parse (19 tools, 12 PATH entries): **~27 µs/op**
- Snapshot marshal: **~17 µs/op**
- Compare, 20 tools: **~11 µs/op**; 500 tools: ~285 µs/op
- Report generation (19 tools, 19 findings): **~92 µs/op**, ~280 KB allocs

No claims are made about other machines or against other tools — run the benchmarks yourself.

## Roadmap

See [ROADMAP.md](ROADMAP.md). Highlights: JSON-schema publication, `samebox check` against team baselines, CI mode with exit codes (compare already supports `--fail-on-diff`), service probes (databases, Redis) behind an explicit opt-in.

## Contributing

Issues and PRs welcome — see [CONTRIBUTING.md](CONTRIBUTING.md). New to the codebase? Start with [docs/GOOD_FIRST_ISSUES.md](docs/GOOD_FIRST_ISSUES.md) (10 actionable tasks) and [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## License

[MIT](LICENSE)
