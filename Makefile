BINARY ?= serina
ROUNDS ?= 100
TC ?= 2+0.05
ANCHORS ?= 1320 1600 1900
SPRT_ROUNDS ?= 2000
SPRT_TC ?= 8+0.08
BASE ?=

build:
	go build -o $(BINARY) .

test:
	go test ./...

test-verbose:
	go test ./... -v

# Estimate the engine's Elo with a gauntlet against Stockfish limited to fixed
# UCI_Elo anchors. Writes PGN and a report to results/.
elo: build
	ENGINE=$(BINARY) ROUNDS=$(ROUNDS) TC=$(TC) ANCHORS="$(ANCHORS)" ./scripts/elo.sh

# Same gauntlet with few games, for a quick sanity check.
elo-quick: ROUNDS := 30
elo-quick: elo

# SPRT match against a baseline binary:
sprt: build
	@if [ -z "$(BASE)" ]; then echo "usage: make sprt BASE=/path/to/baseline-binary" >&2; exit 1; fi
	BASE=$(BASE) ENGINE=$(BINARY) ROUNDS=$(SPRT_ROUNDS) TC=$(SPRT_TC) ./scripts/sprt.sh

web: build
	./$(BINARY) web

.PHONY: build test test-verbose elo elo-quick sprt web
