## What & why

<!-- One or two sentences: what does this PR change and why? -->

## Type

- [ ] capture (probes, manifests, env facts)
- [ ] compare (findings, severities)
- [ ] report (HTML presentation)
- [ ] CLI
- [ ] docs
- [ ] tests/CI
- [ ] other

## Privacy invariants check

- [ ] Adds no network calls
- [ ] Captures no new secret values (names/metadata only, if anything)
- [ ] Executes no project code

## Determinism check

- [ ] No new clocks, randomness, or map-order dependence in capture/compare output

## Testing

- [ ] `go fmt ./... && go vet ./...` clean
- [ ] `go test -race ./...` green
- [ ] New behavior has tests (bug fixes: failing test first)

If this adds or changes a finding rule, justify the severity tier here:
