#!/bin/sh
# Full mandatory verification for samebox contributors: the same suite CI runs,
# plus cross-compilation of every release target. Exits non-zero on the first
# failure. Requires Go 1.26+.
set -eu
cd "$(dirname "$0")/.."

echo "==> gofmt (no output = clean)"
unformatted=$(gofmt -l ./cmd ./internal ./tests)
[ -z "$unformatted" ] || { echo "not gofmt-clean:"; echo "$unformatted"; exit 1; }

echo "==> go vet"
go vet ./...

echo "==> go test -race -cover"
go test -race -cover ./...

echo "==> build"
go build ./...

echo "==> cross-compile (all release targets)"
for t in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
  GOOS=${t%/*} GOARCH=${t#*/} go build -o /dev/null ./cmd/samebox
done

echo "==> benchmarks (informational)"
go test -bench=. -benchmem -run=XXX ./... 2>/dev/null | grep -E "^(Benchmark|[0-9]+ ns)" || true

echo "==> all checks passed"
