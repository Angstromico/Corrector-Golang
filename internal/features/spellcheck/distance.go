package spellcheck

// DamerauLevenshtein returns the minimum number of insertions, deletions,
// substitutions, and adjacent transpositions needed to transform a into b.
func DamerauLevenshtein(a, b string) int {
	source := []rune(normalizeWord(a))
	target := []rune(normalizeWord(b))
	maxDistance := len(source) + len(target)

	matrix := make([][]int, len(source)+2)
	for i := range matrix {
		matrix[i] = make([]int, len(target)+2)
	}
	matrix[0][0] = maxDistance
	for i := 0; i <= len(source); i++ {
		matrix[i+1][0] = maxDistance
		matrix[i+1][1] = i
	}
	for j := 0; j <= len(target); j++ {
		matrix[0][j+1] = maxDistance
		matrix[1][j+1] = j
	}

	lastRow := make(map[rune]int, len(source))
	for i := 1; i <= len(source); i++ {
		lastMatchColumn := 0
		for j := 1; j <= len(target); j++ {
			previousRow := lastRow[target[j-1]]
			previousColumn := lastMatchColumn

			cost := 1
			if source[i-1] == target[j-1] {
				cost = 0
				lastMatchColumn = j
			}

			substitution := matrix[i][j] + cost
			insertion := matrix[i+1][j] + 1
			deletion := matrix[i][j+1] + 1
			transposition := matrix[previousRow][previousColumn] +
				(i - previousRow - 1) + 1 + (j - previousColumn - 1)

			matrix[i+1][j+1] = minDistance(substitution, insertion, deletion, transposition)
		}
		lastRow[source[i-1]] = i
	}

	return matrix[len(source)+1][len(target)+1]
}

func minDistance(values ...int) int {
	minimum := values[0]
	for _, value := range values[1:] {
		if value < minimum {
			minimum = value
		}
	}
	return minimum
}
