#!/usr/bin/env bash
#
# Estimate Serina's Elo with a gauntlet against Stockfish engines limited to a
# fixed UCI_Elo. Each opponent plays ROUNDS rounds and every round is two games
# with swapped colors, so a run is 2 * ROUNDS games per opponent.
#
# Environment:
#   ROUNDS       rounds per opponent (2 games each)          [100]
#   TC           cutechess time control                      [2+0.05]
#   ANCHORS      Stockfish UCI_Elo anchors                   [1320 1600 1900]
#   ENGINE       engine binary                               [<repo>/serina]
#   SF           Stockfish binary                            [from PATH]
#   BOOK         opening book (.epd or .pgn), empty to skip  [scripts/openings.epd]
#   OUT          directory for PGNs and reports              [<repo>/results]
#   HASH         engine transposition table size in MB       [128]
#   CONCURRENCY  games played in parallel                    [1]
#   CUTECHESS    cutechess-cli command                       [auto]
#   MAXMOVES     draw adjudication after N full moves        [250]
#
# Examples:
#   make elo
#   make elo ROUNDS=200 TC=10+0.1 ANCHORS="1600 1900 2200"
#   ROUNDS=20 ./scripts/elo.sh

source "$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)/common.sh"

ROUNDS=${ROUNDS:-100}
TC=${TC:-2+0.05}
ANCHORS=${ANCHORS:-1320 1600 1900}
OUT=${OUT:-$REPO_ROOT/results}
HASH=${HASH:-128}
CONCURRENCY=${CONCURRENCY:-1}
MAXMOVES=${MAXMOVES:-250}

usage() {
	cat <<'EOF'
usage: scripts/elo.sh [--help]

Runs a gauntlet against Stockfish limited to fixed UCI_Elo anchors and prints
an Elo estimate. Configuration is done with environment variables:

  ROUNDS=100      rounds per opponent (2 games each)
  TC=2+0.05       cutechess time control
  ANCHORS="1320 1600 1900"
                  Stockfish UCI_Elo anchors
  ENGINE, SF, BOOK, OUT, HASH, CONCURRENCY, CUTECHESS, MAXMOVES
                  see the header of this script

The PGN and the rating report are written to OUT (default: results/).
EOF
}

case ${1:-} in
-h | --help)
	usage
	exit 0
	;;
'') ;;
*)
	die "unknown argument: $1 (try --help)"
	;;
esac

resolve_cutechess
resolve_engine
resolve_stockfish
resolve_book
build_openings_args

[[ $ROUNDS =~ ^[0-9]+$ ]] && ((ROUNDS > 0)) || die "ROUNDS must be a positive integer, got: $ROUNDS"
[[ $CONCURRENCY =~ ^[0-9]+$ ]] && ((CONCURRENCY > 0)) || die "CONCURRENCY must be a positive integer, got: $CONCURRENCY"
[[ $MAXMOVES =~ ^[0-9]+$ ]] && ((MAXMOVES > 0)) || die "MAXMOVES must be a positive integer, got: $MAXMOVES"

anchor_count=0
anchors=()
opponents=()
for anchor in $ANCHORS; do
	[[ $anchor =~ ^[0-9]+$ ]] || die "ANCHORS must contain integers, got: $anchor"
	((anchor >= 1320)) || die "Stockfish's minimum UCI_Elo is 1320, got: $anchor"
	((anchor <= 2850)) || die "Stockfish's maximum UCI_Elo is 2850, got: $anchor"
	anchors+=("$anchor")
	opponents+=("SF-$anchor")
	((anchor_count += 1))
done
((anchor_count > 0)) || die "ANCHORS is empty"

mkdir -p "$OUT"
stamp=$(date +%Y%m%d-%H%M%S)
combined=$OUT/gauntlet-$stamp.pgn
: > "$combined"

interval=$(rating_interval "$ROUNDS")
games_per_opponent=$((2 * ROUNDS))

echo "engine:    $ENGINE"
echo "opponents: ${opponents[*]}"
echo "time:      $TC, $games_per_opponent games per opponent"
echo "book:      ${BOOK:-none}"
echo "pgn:       $combined"
echo

for i in "${!opponents[@]}"; do
	name=${opponents[i]}
	anchor=${anchors[i]}
	pgn=$OUT/gauntlet-$stamp-$name.pgn

	args=(
		-engine cmd="$ENGINE" name=Serina option.Hash="$HASH"
		-engine cmd="$SF" name="$name" option.UCI_LimitStrength=true option.UCI_Elo="$anchor"
		-each proto=uci tc="$TC"
		-games 2 -rounds "$ROUNDS" -repeat 2 -recover
		-concurrency "$CONCURRENCY" -maxmoves "$MAXMOVES"
		"${OPENINGS_ARGS[@]}"
		-ratinginterval "$interval"
		-pgnout "$pgn"
	)

	echo "== Serina vs $name =="
	"${CUTECHESS_CMD[@]}" "${args[@]}" || die "match against $name failed"

	if [[ -f $pgn ]]; then
		cat "$pgn" >>"$combined"
		echo >>"$combined"
	fi
done

echo
report=$OUT/gauntlet-$stamp.txt
awk -v engine=Serina -f "$SCRIPTS_DIR/elo.awk" "$combined" | tee "$report"
echo
echo "pgn:    $combined"
echo "report: $report"
