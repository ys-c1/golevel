// Package bound 实现推动步数的下界与回身统计。
//
// 原下界 L0 是箱-目标最小指派的曼哈顿距离之和，只与坐标有关。
// 设某解中箱子 b 在四个方向上的推动次数为 u,d,l,r，则 b 的
// 总推动数 P_b = u+d+l+r，而 b 从起点到其最终目标格的曼哈顿
// 距离 M_b = |d-u| + |r-l|，于是
//
//	P_b = M_b + 2·(min(u,d) + min(l,r))
//
// 记 T_b = min(u,d)+min(l,r) 为 b 的回身次数（每对方向相反的
// 推动计一次），对所有箱子求和得 P = ΣM_b + 2T ≥ L0 + 2T。
// 抬高后的下界即 L1 = L0 + 2T，抬高量恰为回身次数乘以二。
package bound

import (
	"fmt"
	"math/bits"
	"sort"
	"strconv"
	"strings"

	"golevel/internal/model"
)

// Manhattan 返回两坐标间的曼哈顿距离。
func Manhattan(a, b model.Pos) int {
	d := a.R - b.R
	if d < 0 {
		d = -d
	}
	e := a.C - b.C
	if e < 0 {
		e = -e
	}
	return d + e
}

// Assign 返回箱-目标最小指派的曼哈顿距离之和，即原下界 L0。
// 箱子数不超过 20，用子集动态规划求最优指派。
func Assign(lv *model.Level) (int, error) {
	if len(lv.Boxes) != len(lv.Goals) {
		return 0, fmt.Errorf("%w: 箱子=%d 目标=%d", model.ErrBadLevel, len(lv.Boxes), len(lv.Goals))
	}
	n := len(lv.Boxes)
	if n > 20 {
		return 0, fmt.Errorf("%w: 箱子=%d 超过 20", model.ErrBadLevel, n)
	}
	goals := make([]model.Pos, 0, n)
	for g := range lv.Goals {
		goals = append(goals, g)
	}
	sort.Slice(goals, func(i, j int) bool {
		if goals[i].R != goals[j].R {
			return goals[i].R < goals[j].R
		}
		return goals[i].C < goals[j].C
	})
	const inf = 1 << 30
	dp := make([]int, 1<<n)
	for i := range dp {
		dp[i] = inf
	}
	dp[0] = 0
	for mask := 0; mask < 1<<n; mask++ {
		k := bits.OnesCount(uint(mask))
		if k >= n || dp[mask] == inf {
			continue
		}
		for j := 0; j < n; j++ {
			if mask&(1<<j) != 0 {
				continue
			}
			nm := mask | (1 << j)
			if c := dp[mask] + Manhattan(lv.Boxes[k], goals[j]); c < dp[nm] {
				dp[nm] = c
			}
		}
	}
	return dp[(1<<n)-1], nil
}

// Turnarounds 统计推动序列的回身次数 T。
// path 每项形如 "箱序号:方向"，方向取 u/d/l/r。
// 对每只箱子，T_b = min(上,下) + min(左,右)，T 为各箱之和。
func Turnarounds(path []string) (int, error) {
	type cnt struct{ u, d, l, r int }
	per := map[int]*cnt{}
	for _, tok := range path {
		parts := strings.SplitN(tok, ":", 2)
		if len(parts) != 2 {
			return 0, fmt.Errorf("非法推动记号 %q", tok)
		}
		idx, err := strconv.Atoi(parts[0])
		if err != nil {
			return 0, fmt.Errorf("非法推动记号 %q: %v", tok, err)
		}
		c := per[idx]
		if c == nil {
			c = &cnt{}
			per[idx] = c
		}
		switch parts[1] {
		case "u":
			c.u++
		case "d":
			c.d++
		case "l":
			c.l++
		case "r":
			c.r++
		default:
			return 0, fmt.Errorf("非法推动方向 %q", parts[1])
		}
	}
	t := 0
	for _, c := range per {
		t += minInt(c.u, c.d) + minInt(c.l, c.r)
	}
	return t, nil
}

// Raised 返回原下界 L0、抬高后下界 L1 = L0 + 2T 与回身次数 T。
func Raised(lv *model.Level, path []string) (l0, l1, t int, err error) {
	l0, err = Assign(lv)
	if err != nil {
		return 0, 0, 0, err
	}
	t, err = Turnarounds(path)
	if err != nil {
		return 0, 0, 0, err
	}
	return l0, l0 + 2*t, t, nil
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
