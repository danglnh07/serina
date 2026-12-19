#!/usr/bin/env bash
#
# Play an SPRT match between the current engine and a baseline binary until the
# sequential test decides that the change is better, worse, or still unclear.
#
# Environment:
#   BASE         baseline engine binary (required)
#   ROUNDS       maximum rounds, 2 games each                [2000]
#   TC           cutechess time control                      [8+0.08]
#   ELO0, ELO1   SPRT hypotheses in Elo                      [0, 10]
#   ALPHA, BETA  SPRT error rates                            [0.05, 0.05]
#   ENGINE, HASH, BOOK, OUT, CONCURRENCY, CUTECHESS, MAXMOVES
#                same meaning as in elo.sh
#
# Examples:
#   make sprt BASE=/tmp/opencode/serina-baseline
#   BASE=./old ROUNDS=500 TC=2+0.05 ./scripts/sprt.sh

source "$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)/common.sh"

BASE=${BASE:-}
ROUNDS=${ROUNDS:-2000}
TC=${TC:-8+0.08}
ELO0=${ELO0:-0}
ELO1=${ELO1:-10}
ALPHA=${ALPHA:-0.05}
BETA=${BETA:-0.05}
OUT=${OUT:-$REPO_ROOT/results}
HASH=${HASH:-128}
CONCURRENCY=${CONCURRENCY:-1}
MAXMOVES=${MAXMOVES:-250}

usage() {
	cat <<'EOF'
usage: scripts/sprt.sh [--help]

Runs an SPRT match between BASE and the current engine and stops when the
result is decided. Configuration is done with environment variables:

  BASE=/path/to/baseline   baseline engine binary (required)
  ROUNDS=2000              maximum rounds (2 games each)
  TC=8+0.08                cutechess time control
  ELO0=0 ELO1=10           SPRT hypotheses in Elo
  ALPHA=0.05 BETA=0.05     SPRT error rates
  ENGINE, HASH, BOOK, OUT, CONCURRENCY, CUTECHESS, MAXMOVES
                           see the header of this script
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

[[ -n $BASE ]] || die "BASE is not set; pass the baseline binary, e.g. make sprt BASE=/tmp/opencode/serina-baseline"
[[ -x $BASE ]] || die "baseline engine not found: $BASE"

resolve_cutechess
resolve_engine
resolve_book
build_openings_args

[[ $ROUNDS =~ ^[0-9]+$ ]] && ((ROUNDS > 0)) || die "ROUNDS must be a positive integer, got: $ROUNDS"
[[ $CONCURRENCY =~ ^[0-9]+$ ]] && ((CONCURRENCY > 0)) || die "CONCURRENCY must be a positive integer, got: $CONCURRENCY"
[[ $MAXMOVES =~ ^[0-9]+$ ]] && ((MAXMOVES > 0)) || die "MAXMOVES must be a positive integer, got: $MAXMOVES"

mkdir -p "$OUT"
stamp=$(date +%Y%m%d-%H%M%S)
pgn=$OUT/sprt-$stamp.pgn

interval=$(rating_interval "$ROUNDS")

echo "baseline: $BASE"
echo "engine:   $ENGINE"
echo "sprt:     elo0=$ELO0 elo1=$ELO1 alpha=$ALPHA beta=$BETA"
echo "time:     $TC, up to $((2 * ROUNDS)) games"
echo "book:     ${BOOK:-none}"
echo "pgn:      $pgn"
echo

args=(
	-engine cmd="$BASE" name=baseline option.Hash="$HASH"
	-engine cmd="$ENGINE" name=Serina option.Hash="$HASH"
	-each proto=uci tc="$TC"
	-games 2 -rounds "$ROUNDS" -repeat 2 -recover
	-concurrency "$CONCURRENCY" -maxmoves "$MAXMOVES"
	-sprt elo0="$ELO0" elo1="$ELO1" alpha="$ALPHA" beta="$BETA"
	"${OPENINGS_ARGS[@]}"
	-ratinginterval "$interval"
	-pgnout "$pgn"
)

"${CUTECHESS_CMD[@]}" "${args[@]}" || die "SPRT match failed"

echo
echo "pgn: $pgn"
