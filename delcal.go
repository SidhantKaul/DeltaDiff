package delcal

// LCS computes the Longest Common Subsequence (LCS) between two byte slices.
// It uses dynamic programming with O(m*n) time and reconstructs the LCS by backtracking.
func LCS(ArrBefore []byte, ArrAfter []byte) []byte {
	m, n := len(ArrBefore), len(ArrAfter)

	// Initialize DP table with dimensions (m+1) x (n+1)
	// dp[i][j] = length of LCS for ArrBefore[0..i-1] and ArrAfter[0..j-1]
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}

	// Step 1: Build DP table
	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			if ArrBefore[i-1] == ArrAfter[j-1] {
				dp[i][j] = dp[i-1][j-1] + 1
			} else {
				if dp[i-1][j] >= dp[i][j-1] {
					dp[i][j] = dp[i-1][j]
				} else {
					dp[i][j] = dp[i][j-1]
				}
			}
		}
	}

	// LCS length
	lcsLen := dp[m][n]
	result := make([]byte, lcsLen)

	// Step 2: Backtrack to reconstruct LCS
	i, j := m, n
	idx := lcsLen - 1 // Start from the end of result slice
	for i > 0 && j > 0 {
		if ArrBefore[i-1] == ArrAfter[j-1] {
			// Current character is part of LCS
			result[idx] = ArrBefore[i-1]
			idx--
			i--
			j--
		} else if dp[i-1][j] >= dp[i][j-1] {
			// Move up
			i--
		} else {
			// Move left
			j--
		}
	}

	return result
}
