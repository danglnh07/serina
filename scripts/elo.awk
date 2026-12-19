# elo.awk estimates an engine's Elo from a gauntlet PGN.
#
# Usage: awk -v engine=Serina -f elo.awk games.pgn
#
# Every finished game where <engine> plays is counted once, from that engine's
# point of view. Opponents named SF-<elo> are treated as Stockfish limited to
# that UCI_Elo anchor, which is what turns a score into an absolute estimate.

function trim_tag(line, tag, value) {
	value = line
	sub("^\\[" tag " \"", "", value)
	sub("\"\\]$", "", value)
	return value
}

# elo_diff converts a score percentage (0..1) into an Elo difference.
function elo_diff(p) {
	return 400 * log(p / (1 - p)) / ln10
}

# elo_error is the standard error of the Elo difference for n games.
function elo_error(p, n) {
	return 400 / (ln10 * sqrt(n * p * (1 - p)))
}

function record(opponent, score) {
	if (!(opponent in games)) {
		order[++opponent_count] = opponent
	}
	games[opponent]++
	points[opponent] += score
	total_games++
	total_points += score
	if (score == 0.5) {
		total_draws++
	}
}

function finish_game(score, opponent) {
	if (result != "1-0" && result != "0-1" && result != "1/2-1/2") {
		return
	}

	if (white == engine) {
		opponent = black
		score = (result == "1-0") ? 1 : (result == "0-1") ? 0 : 0.5
	} else if (black == engine) {
		opponent = white
		score = (result == "0-1") ? 1 : (result == "1-0") ? 0 : 0.5
	} else {
		return
	}

	record(opponent, score)
}

BEGIN {
	ln10 = log(10)
}

/^\[White "/ { white = trim_tag($0, "White") }
/^\[Black "/ { black = trim_tag($0, "Black") }
/^\[Result "/ { result = trim_tag($0, "Result") }

# The movetext always ends with the result token, usually after the last move
# on the same line.
NF > 0 && ($NF == "1-0" || $NF == "0-1" || $NF == "1/2-1/2") {
	finish_game()
}

END {
	if (total_games == 0) {
		print "no finished games involving " engine > "/dev/stderr"
		exit 1
	}

	printf "%-14s %6s %8s %10s %10s\n", "opponent", "games", "score", "elo diff", "estimate"

	saturated_count = 0
	for (i = 1; i <= opponent_count; i++) {
		opponent = order[i]
		n = games[opponent]
		score = points[opponent]
		p = score / n

		anchor = 0
		if (opponent ~ /^SF-[0-9]+$/) {
			split(opponent, parts, "-")
			anchor = parts[2] + 0
			if (min_anchor == 0 || anchor < min_anchor) {
				min_anchor = anchor
			}
			if (anchor > max_anchor) {
				max_anchor = anchor
			}
		}

		# A 0% or 100% score has an infinite Elo difference. Report it as a
		# bound instead of pretending the value is known.
		if (p == 0 || p == 1) {
			saturated_count++
			if (p == 0) {
				bound = "-inf"
				if (anchor > 0) {
					text = "<" anchor
				} else {
					text = "n/a"
				}
			} else {
				bound = "+inf"
				if (anchor > 0) {
					text = ">" anchor
				} else {
					text = "n/a"
				}
			}
			printf "%-14s %6d %7.1f%% %10s %10s\n", opponent, n, 100 * p, bound, text
			continue
		}

		diff = elo_diff(p)
		if (anchor > 0) {
			text = sprintf("%.0f", anchor + diff)
			weighted += (anchor + diff) * n
			weight_sum += n
		} else {
			text = "n/a"
		}
		printf "%-14s %6d %7.1f%% %+10.0f %10s\n", opponent, n, 100 * p, diff, text
	}

	printf "\noverall: %d games, %.1f%% score, %.1f%% draws\n",
		total_games, 100 * total_points / total_games, 100 * total_draws / total_games

	if (saturated_count == opponent_count) {
		if (total_points == 0 && min_anchor > 0) {
			printf "estimate: below %d elo (all %d games lost)\n", min_anchor, total_games
		} else if (total_points == total_games && max_anchor > 0) {
			printf "estimate: above %d elo (all %d games won)\n", max_anchor, total_games
		} else {
			print "estimate: n/a (every pairing scored 0% or 100%)"
		}
		print "hint: the estimate needs opponents close to the engine's strength;"
		print "      Stockfish's lowest UCI_Elo anchor is 1320."
		exit 0
	}

	if (weight_sum == 0) {
		print "estimate: n/a (no SF-<elo> opponents found)"
		exit 0
	}

	p = total_points / total_games
	estimate = weighted / weight_sum
	error = elo_error(p, total_games)
	printf "estimate: %.0f +/- %.0f elo\n", estimate, error
	if (saturated_count > 0) {
		print "warning: pairings scored 0% or 100% and were excluded; widen ANCHORS."
	}
	print "note: anchors are Stockfish UCI_Elo levels; treat them as approximate (+/-100)."
}
