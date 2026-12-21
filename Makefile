BINARY := samebox
VERSION ?= dev
LDFLAGS := -s -w -X github.com/AbuSayeedSiyam/samebox/internal/cli.Version=$(VERSION)

.PHONY: build test race cover lint fmt bench clean demo install

build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY) ./cmd/samebox

test:
	go test ./...

race:
	go test -race ./...

cover:
	go test -coverprofile=coverage.out ./... && go tool cover -func=coverage.out | tail -1

lint:
	go vet ./... && test -z "$$(gofmt -l ./cmd ./internal)" || (gofmt -l ./cmd ./internal; exit 1)

fmt:
	gofmt -w ./cmd ./internal

bench:
	go test -bench=. -benchmem -run=XXX ./...

demo: build
	./$(BINARY) demo

install:
	go install ./cmd/samebox

clean:
	rm -f $(BINARY) coverage.out
