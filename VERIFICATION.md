# Verification Record — Samebox v1.0.0 (2026-12-21)

Re-verified end to end after the production-readiness revision (second review round); see "Defects found and fixed" for both rounds.

All commands below were executed on the development machine: Debian GNU/Linux 13 (trixie), x86-64, Go 1.26.0, 2 vCPU.

## Mandatory verification runs

| Command | Result |
|---|---|
| `gofmt -l ./cmd ./internal ./tests` | clean (no output) |
| `go vet ./...` | PASS |
| `go test -race -cover ./...` | PASS — 11 packages, no races |
| `go build ./...` | PASS |
| Cross-compile (GOOS×GOARCH, 6 targets) | linux/amd64 ✅ linux/arm64 ✅ darwin/amd64 ✅ darwin/arm64 ✅ windows/amd64 ✅ windows/arm64 ✅ |

## Test count and coverage

120 test functions across 15 test files (114 after round 1; +6 regression tests from round 2).

Per package (unit + integration):
- internal/capture: 12 (fake-runner capture, determinism, manifests, spaces-in-path, env redaction, os-release parsing)
- internal/cli: 27 (demo, capture stdout/file/JSON summary/exclude, compare JSON/--fail-on-diff/malformed/missing/names/quiet, report, inspect JSON/human/arity, doctor, help variants, reorderArgs, exit codes)
- internal/compare: 24 (severities, missing tools, probe degradation, PATH, sensitive vars, lockfiles, manifests, config digests, stable IDs, ordering)
- internal/detect: 12 (version parser incl. java/gcc/debian suffixes, runner timeout/missing/empty/truncate)
- internal/demo: 5 (schema validity of both machines, pipeline expectations, round-trip, no secret values)
- internal/fingerprint: 5 (known-content hash, missing file, directory error, HashBytes, SortedKeys)
- internal/report: 9 (XSS payload injection, self-containment, no-innerHTML, structure, unicode)
- internal/rules: 8 (verdicts, no-invented-probability, ordering, dedup)
- internal/security: 10 (names, values, truncation, allowlist, path redaction incl. windows-style, hostname hash, env map)
- internal/snapshot: 7 (validation matrix, malformed matrix, forward compat, determinism, file errors)
- tests: 1 end-to-end (real capture → determinism → drift → compare --fail-on-diff → report → inspect → doctor, in a directory whose name contains a space)

Coverage (`go test -cover ./...`, aggregate `go tool cover -func`: **86.4%** (unchanged by the revision round)):
- capture 80.7% · cli 84.2% · compare 82.9% · demo 100% · detect 92.0% · fingerprint 100% · report 96.2% · rules 100% · security 97.3% · snapshot 91.8%
- cmd/samebox has no tests by design: `main()` is a 5-line shim into `cli.Run` (measured 0%).

## User workflow (executed with the release-style binary)

1. `samebox demo` → exit 0; radar + 23 findings (4 critical, 14 warning, 5 info, 7 checks matched) on synthetic machines; demo HTML written; output labeled DEMO/synthetic.
2. `samebox capture -o a.json` in a directory with spaces + go.mod + .nvmrc + package.json → exit 0; 19 probed, 10 present, 9 missing recorded as missing (not errors); ~244 ms.
3. Determinism: two `--deterministic` captures of the unchanged environment are byte-identical (`cmp`).
4. `samebox compare b.json c.json` (after editing .nvmrc) → exit 0; CRITICAL `.nvmrc` declared-version finding with evidence and next step.
5. `samebox report b.json c.json -o "report with space.html"` → exit 0; self-contained HTML; `grep -c "https\?:\/\//"` = 0 (no external URLs).
6. `samebox inspect` / `samebox doctor` → exit 0; doctor's redaction + schema self-tests pass on the real machine.
7. Malformed snapshot (`{broken`) → exit 1 with byte-offset JSON error; wrong arity → exit 2.
8. Missing executables → recorded `status: "missing"`, never fatal.
9. Revision-round checks: piped output contains zero ANSI escapes (with TERM=xterm-256color forced); `compare` of a `--exclude`-produced snapshot emits one INFO `tools-not-compared` note and no phantom missing findings; a hand-crafted status-ok/empty-version tool renders as `tool-version-unparsed`.
10. Redaction, executed for real: `GITHUB_TOKEN=ghp_…`, `AWS_SECRET_ACCESS_KEY=…`, `DB_PASSWORD=hunter2` exported before capture → snapshot contains the names in `sensitiveSet` only; full-text search of the JSON found zero secret values; hostname hashed; home paths redacted to `~`.
11. Offline: no HTTP client is used anywhere in the code paths; the report references no external resources.

## Benchmarks (measured, `go test -bench=. -benchmem`, 2 vCPU Linux, Go 1.26.0)

- Snapshot parse (19 tools/12 PATH entries): 27,116 ns/op, 17.7 KB/op, 116 allocs/op
- Snapshot marshal: 16,516 ns/op, 11.3 KB/op, 18 allocs/op
- Compare 20 tools: 10,600 ns/op, 22.3 KB/op; 500 tools: 289,261 ns/op, 628 KB/op
- Report gen (19 findings): 106,682 ns/op, 280 KB/op, 564 allocs/op
- Report gen large (200 findings): 155,190 ns/op, 373 KB/op, 741 allocs/op
- Binary: 3.25 MB stripped (linux/amd64). `samebox demo` wall time ≈3 ms.

No benchmarks vs. other tools were run; none are claimed.

## Platforms tested

- Executed end-to-end: linux/amd64 only (the dev sandbox).
- Verified to compile: all six release targets. CI additionally runs unit + integration tests on ubuntu/macos/windows runners; runtime verification of the other five targets on real hardware is a tracked ROADMAP item.

## Defects found and fixed during self-review, round 1 (pre-release)

1. `internal/compare/bench_test.go` assigned into a nil `ConfigDigests` map — both compare benchmarks panicked and had never produced the numbers an earlier draft of this record claimed. Fixed (map initialized); benchmarks now run and the numbers above are real.
2. `--deterministic` captures were not byte-identical: the CLI stamped measured wall-clock `Collection.Duration` even in deterministic mode. Fixed (duration zeroed); caught by the new end-to-end determinism check.
3. `flagsFirst` hard-coded which flags are boolean — adding a future boolean flag to compare/report would silently swallow its next argument. Replaced with `reorderArgs`, which learns boolean-ness from the FlagSet itself.
4. `install.sh` used `sha256sum`, which does not exist on stock macOS (only `shasum`). Now falls back to `shasum -a 256`.
5. Snapshots were written with mode 0644; they contain machine metadata, so capture now writes 0600.
6. Docs drifted from code: README claimed Go 1.24+ (module requires 1.26) and demo output with 3 criticals (real: 4); GOOD_FIRST_ISSUES listed tasks CI already does. All corrected; module path updated to the published `github.com/AbuSayeedSiyam/samebox`.


## Defects found and fixed during self-review, round 2 (production readiness)

1. **Phantom CRITICAL findings for excluded tools.** Comparing a snapshot captured with `--exclude go` against a full snapshot reported "CRITICAL Go is missing on B" — a claim that was never measured (the tool was excluded from probing, not absent). Worse, the old code claimed "does not have it on PATH" for any tool absent from the other side's probe table, which only happens with exclusions or different samebox versions — so the sentence was wrong in every case it could fire. `compareTools` now treats excluded/unprobed tools as *not comparable* and aggregates them into one honest INFO finding (`tools-not-compared`). Regression tests: `TestExcludedToolsAreNotReportedMissing`, `TestToolListedInOneSnapshotOnlyIsNotMissing`.
2. **"Missing" semantics based on probe-table membership instead of measurement.** A tool entry missing from one snapshot's tool list produced a missing-tool finding even when the tool was ALSO missing (status=missing) on the side that "had" it, rendering "machine A has Go ; B does not..." with an empty version. Presence findings now only fire when one side probed the tool and found it present.
3. **Broken rendering for unparseable versions.** A tool with status ok but an empty version (hand-edited or third-party snapshots) rendered as "Node.js version differs: 24.23.0 vs " with a dangling empty value. Now a low-confidence INFO finding (`tool-version-unparsed:<name>`) states the version could not be read. Regression test: `TestUnparseableVersionIsNotRenderedEmpty`.
4. **Colors leaked into piped output.** ARCHITECTURE.md promised "colors auto-off when piped" but main.go only checked NO_COLOR/TERM — piping `samebox compare a b | less` with a normal TERM emitted raw ANSI bytes. Added stdlib-only TTY detection (`cli.StdoutIsInteractive`, char-device check), wired into main.go. Regression test: `TestWriterIsTerminal`.
5. **HTML report implied excluded tools were not installed.** The side-by-side tool table rendered tools excluded from probing as "(none detected)" with a "missing" pill. They now render "excluded from probe" with a neutral `pill-excluded` style. Regression test: `TestExcludedToolsLabeledInToolTable`. (Also fixed: doctor printed its header as "samebox samebox doctor".)

6. **Windows release asset name mismatch (found during the pre-publish review).** The release workflow archived the Windows binary as `samebox-windows-amd64.exe.tar.gz` while `install.ps1` downloads `samebox-windows-amd64.tar.gz` — the Windows installer would have failed with a 404 on the real release. The release script now always produces `samebox-<os>-<arch>.tar.gz` (binary inside keeps its platform-correct name), matching both installers. Launch copy updated (v0.1 → v1.0 references).

All affected suites re-run after the fixes: `gofmt`, `go vet`, `go test -race -cover ./...` (120 tests, 0 failures), 6-target cross-compile, and the full user workflow re-executed below.

## Known limitations

1. Only Linux/AMD64 executed end-to-end during development; darwin/windows are CI-tested via the unit-test matrix and cross-compilation (runtime verification on real hardware is a ROADMAP item).
2. Fixed 19-tool probe table; no discovery of arbitrary tooling (deliberate: never executes project code).
3. No service-level probes (Postgres/Redis/Docker daemon) — roadmap v0.3, behind explicit opt-in.
4. Version parser is heuristic for non-semver banners (falls back to raw line rather than guessing).
5. `--json` is a global flag (`samebox --json inspect x.json`, also accepted after the path); it does not cover `demo`'s human banner text.
6. Comparing snapshots of different projects emits an INFO note and skips config-digest comparison (by design).

## Unresolved failures

None. All mandatory commands pass; no test is marked passed without having run.
