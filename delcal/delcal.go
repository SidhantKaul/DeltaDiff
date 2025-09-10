package delcal

func LCS(ArrBefore [][]byte, ArrAfter [][]byte) [][]byte {
	m, n := len(ArrBefore), len(ArrAfter)

	// DP table
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}

	// Fill DP table
	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			if CheckIfSlicesEqual(ArrBefore[i-1], ArrAfter[j-1]) {
				dp[i][j] = dp[i-1][j-1] + 1
			} else if dp[i-1][j] >= dp[i][j-1] {
				dp[i][j] = dp[i-1][j]
			} else {
				dp[i][j] = dp[i][j-1]
			}
		}
	}

	// Backtrack to find LCS
	i, j := m, n
	var lcs [][]byte
	for i > 0 && j > 0 {
		if CheckIfSlicesEqual(ArrBefore[i-1], ArrAfter[j-1]) {
			lcs = append(lcs, ArrBefore[i-1]) // Add to result
			i--
			j--
		} else if dp[i-1][j] >= dp[i][j-1] {
			i--
		} else {
			j--
		}
	}

	// Reverse to get correct order
	for left, right := 0, len(lcs)-1; left < right; left, right = left+1, right-1 {
		lcs[left], lcs[right] = lcs[right], lcs[left]
	}

	return lcs
}

func CheckIfSlicesEqual(a []byte, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
