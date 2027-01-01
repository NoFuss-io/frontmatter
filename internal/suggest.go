package internal

import (
	"strings"
	"unicode/utf8"
)

// suggestFunction returns the known function name most likely meant by name,
// or "" if none is close. Likely typos win over shared prefixes
// (len → length), which win over other substrings (tolower → lower).
func suggestFunction(name string) string {
	const noMatch = 3
	best, bestRank, bestDist := "", noMatch, 0
	for known := range builtins {
		dist := editDistance(name, known)
		rank := noMatch
		n := utf8.RuneCountInString(name)
		switch {
		case n >= 4 && dist <= n/3: // shorter names are close to everything
			rank = 0
		case n < 3:
		case strings.HasPrefix(known, name) || strings.HasPrefix(name, known):
			rank = 1
		case strings.Contains(known, name) || strings.Contains(name, known):
			rank = 2
		}
		if rank == noMatch {
			continue
		}
		// Break ties by name, since map order is random.
		if rank < bestRank || rank == bestRank &&
			(dist < bestDist || dist == bestDist && known < best) {
			best, bestRank, bestDist = known, rank, dist
		}
	}
	return best
}

// editDistance is the Levenshtein distance between a and b.
func editDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	row := make([]int, len(rb)+1)
	for j := range row {
		row[j] = j
	}
	for i, ca := range ra {
		diag := row[0]
		row[0] = i + 1
		for j, cb := range rb {
			cost := 1
			if ca == cb {
				cost = 0
			}
			next := min(row[j+1]+1, row[j]+1, diag+cost)
			diag, row[j+1] = row[j+1], next
		}
	}
	return row[len(rb)]
}
