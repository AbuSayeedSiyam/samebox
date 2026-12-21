# Roadmap

Honest, sequenced, and small. No promises on dates.

## v0.2 — trust & CI
- [ ] `samebox check <snapshot>`: validate a machine against a team baseline snapshot (fail on drift for allowlisted fields).
- [ ] End-to-end workflow verification (capture → compare → report) on macOS and Windows runners, not just unit tests (CI already runs unit tests on all three OSes).
- [ ] Publish the JSON schema for the snapshot format + `jq` recipes in docs.
- [ ] `--severity` filter on compare/report (also GOOD_FIRST_ISSUES #3).

## v0.3 — coverage
- [ ] Opt-in service probes (PostgreSQL, Redis, Docker daemon reachability) behind `--probe-services` — default stays strictly local.
- [ ] More manifests: deno.json, mix.exs version parsing, pyproject `requires-python`.
- [ ] nyrvo-style CI import: compare a local snapshot against one captured in a GitHub Actions run (opt-in, no network at capture time).

## v0.4 — ergonomics
- [ ] `samebox report` on a single snapshot (one-machine dossier mode).
- [ ] `--watch`: re-capture on project changes and show live drift.
- [ ] Merge view: compare three snapshots (local / teammate / CI).

## Later / exploring
- [ ] Editor plugin? PDF export? Team baseline registry? Only with demonstrated demand.

## Non-goals (standing)
- Environment management or package installation (mise/Devbox territory).
- Running project code, ever.
- Cloud anything.
