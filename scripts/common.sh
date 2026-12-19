#!/usr/bin/env bash
#
# Helpers shared by the engine testing scripts (elo.sh, sprt.sh).
# This file is meant to be sourced, not executed directly.

set -euo pipefail

SCRIPTS_DIR=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
REPO_ROOT=$(cd -- "$SCRIPTS_DIR/.." && pwd)

die() {
	echo "error: $*" >&2
	exit 1
}

# resolve_cutechess fills CUTECHESS_CMD with the command that runs
# cutechess-cli. The bundled AppImage contains both the GUI and the CLI, and
# its launcher only starts the CLI when the first argument is "cli".
CUTECHESS_CMD=()
resolve_cutechess() {
	if [[ -n ${CUTECHESS:-} ]]; then
		# shellcheck disable=SC2206 # intentional word splitting of the command
		CUTECHESS_CMD=(${CUTECHESS})
	elif command -v cutechess-cli >/dev/null 2>&1; then
		CUTECHESS_CMD=(cutechess-cli)
	elif [[ -x $REPO_ROOT/cutechess-cli.AppImage ]]; then
		CUTECHESS_CMD=("$REPO_ROOT/cutechess-cli.AppImage" cli)
	else
		die "cutechess-cli not found: install it, put cutechess-cli.AppImage in $REPO_ROOT, or set CUTECHESS"
	fi
}

# resolve_engine checks that the engine binary exists.
ENGINE=${ENGINE:-$REPO_ROOT/serina}
resolve_engine() {
	[[ -x $ENGINE ]] || die "engine not found: $ENGINE (run 'make build' or set ENGINE)"
}

# resolve_stockfish fills SF with the Stockfish binary.
SF=${SF:-}
resolve_stockfish() {
	if [[ -z $SF ]]; then
		SF=$(command -v stockfish || true)
	fi
	if [[ -z $SF && -x $REPO_ROOT/stockfish ]]; then
		SF=$REPO_ROOT/stockfish
	fi
	[[ -n $SF && -x $SF ]] || die "Stockfish not found: install it (e.g. 'sudo apt install stockfish') or set SF"
}

# resolve_book checks the opening book. An empty BOOK disables it.
BOOK=${BOOK-$SCRIPTS_DIR/openings.epd}
resolve_book() {
	[[ -z $BOOK || -f $BOOK ]] || die "opening book not found: $BOOK"
}

# build_openings_args fills OPENINGS_ARGS with the cutechess openings options.
OPENINGS_ARGS=()
build_openings_args() {
	OPENINGS_ARGS=()
	[[ -z $BOOK ]] && return 0

	local format
	case $BOOK in
	*.epd) format=epd ;;
	*.pgn) format=pgn ;;
	*) die "unsupported opening book format: $BOOK (use .epd or .pgn)" ;;
	esac
	OPENINGS_ARGS=(-openings file="$BOOK" format="$format" order=random)
}

# rating_interval prints a reasonable -ratinginterval value for a match.
rating_interval() {
	local rounds=$1
	local interval=$((rounds / 5))
	((interval > 0)) || interval=1
	printf '%s\n' "$interval"
}
