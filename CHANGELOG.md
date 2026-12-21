# Changelog

All notable changes to Samebox are documented here. Format follows Keep a Changelog; versioning follows semver.

## [1.0.0] — 2026-12-21

Initial public release, positioned as v1.0.0: the format, CLI surface, and severity model are covered by regression tests and the compatibility policy applies from day one.

### Added
- `samebox capture`: environment fingerprinting — machine (OS/version/arch/kernel/shell, hashed hostname), 19 tool probes with bounded timeouts, manifest/lockfile detection with declared-version parsing, config-file digests, PATH ordering, safe env metadata. `--deterministic`, `--exclude`, `--dir`, `-o -` (stdout). Snapshots are written with mode 0600.
- Snapshot schema v1: versioned, validated, forward-compatible JSON; deterministic mode (byte-identical snapshots of an unchanged environment, verified end to end).
- `samebox compare`: structured findings with stable IDs, CRITICAL/WARNING/INFO severities, evidence, explanations, confidence, and next steps; `--fail-on-diff` for CI (exit code 3); `--name-a`/`--name-b` display names.
- Compatibility radar: ranked verdict + top risks; explicitly no "score" or probability.
- `samebox report`: self-contained offline HTML report (dark-first, searchable findings, expandable evidence, responsive, print stylesheet).
- `samebox demo`: full pipeline on two clearly-labeled synthetic machines; works on a clean machine in ~2 seconds.
- `samebox inspect`, `samebox doctor`, `samebox version`; `--json` global output mode.
- Privacy: no telemetry/network/uploads; secret detection by name and value shape; hostname hashing; home-path redaction; config files hashed not copied; `.env` never read.
- Install scripts (sh + PowerShell) with macOS-compatible checksum verification, checksummed release archives for 6 platforms.
- Test suite (120 test functions: unit + CLI integration + end-to-end workflow + XSS + malformed-input + determinism), benchmarks, CI (fmt/vet/golangci-lint/test/race/build matrix on ubuntu/macos/windows).

### Fixed (during pre-release review, before any external users)

Five further defects found and fixed in the round-2 production-readiness review; details and regression-test names in [VERIFICATION.md](VERIFICATION.md):

- Excluded/unprobed tools no longer produce phantom "missing on machine B" CRITICAL findings; they are aggregated into one honest INFO note (`tools-not-compared`).
- A tool whose version banner could not be parsed no longer renders as "version differs: X vs " with an empty value; it becomes a low-confidence `tool-version-unparsed` finding.
- ANSI colors no longer leak into piped/redirected output (real TTY detection, stdlib-only).
- The HTML tool table labels tools excluded from probing as "excluded from probe" instead of implying they are not installed.
- `samebox doctor` no longer prints its header twice.
- Release archives are always named `samebox-<os>-<arch>.tar.gz` so both install scripts (sh and PowerShell) resolve the correct asset.
