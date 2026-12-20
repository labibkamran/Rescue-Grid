# One-word entry points for the commands in AGENTS.md and the README. `make run` builds data/graph.bin on first use
# and passes ARGS to the server (`make run ARGS="-boats 40"`); `make check` is the gate every change passes (gofmt, vet, staticcheck, race tests).

GO ?= go
GRAPH := data/graph.bin

.PHONY: run ingest check fmt-check test test-short bench scenario

run: $(GRAPH) data/depots.json
	$(GO) run ./cmd/server $(ARGS)

ingest $(GRAPH) data/depots.json:
	$(GO) run ./cmd/ingest

check: fmt-check
	$(GO) vet ./...
	staticcheck ./...
	$(GO) test -race -short ./...

fmt-check:
	@unformatted="$$(gofmt -l .)"; if [ -n "$$unformatted" ]; then echo "$$unformatted"; exit 1; fi

test:
	$(GO) test -race ./...

test-short:
	$(GO) test -race -short ./...

bench: $(GRAPH)
	$(GO) run ./cmd/bench

scenario: $(GRAPH)
	$(GO) run ./cmd/scenario
