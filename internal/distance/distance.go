// Package distance 定义解之间的编辑距离与解空间直径。
package distance

import "golevel/internal/solutions"

// LCS 返回两条推动序列的最长公共子序列长度。
func LCS(a, b []solutions.Push) int {
	// dp[j] 为经典滚动数组。
	dp := make([]int, len(b)+1)
	for i := 1; i <= len(a); i++ {
		prev := 0
		for j := 1; j <= len(b); j++ {
			old := dp[j]
			if a[i-1] == b[j-1] {
				dp[j] = prev + 1
			} else if dp[j-1] > dp[j] {
				dp[j] = dp[j-1]
			}
			prev = old
		}
	}
	return dp[len(b)]
}

// Edit 是仅含插入与删除推动步的编辑距离：
// d(a,b) = |a| + |b| - 2·LCS(a,b)。
// 等长解（|a|=|b|=L）时 d(a,b) = 2·(L - LCS(a,b))。
func Edit(a, b []solutions.Push) int {
	return len(a) + len(b) - 2*LCS(a, b)
}

// Diameter 是解集的直径：两两编辑距离的最大值。空集与单点集直径为零。
func Diameter(sols [][]solutions.Push) int {
	d := 0
	for i := range sols {
		for j := i + 1; j < len(sols); j++ {
			if e := Edit(sols[i], sols[j]); e > d {
				d = e
			}
		}
	}
	return d
}
