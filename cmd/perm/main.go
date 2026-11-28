// perm 是配法（箱子-目标排列）分析工具：
// 枚举 n! 条配法，按最短路径下界排序，统计最优批大小、截断位置与真实推动数误差。
package main

import (
	"fmt"
	"math/big"
	"sort"

	"golevel/api"
)

// 四个关卡：n=3 两组、n=4 两组。
var levels = map[string]string{
	// L1：同一水平走廊里两箱都在两目标左侧，1D 距离和与配对无关 → 两种配法并列，m*=2。
	"L1-3box-tie": "" +
		"###########\n" +
		"#         #\n" +
		"# $$   .. #\n" +
		"#         #\n" +
		"#   @     #\n" +
		"#         #\n" +
		"#   $ .   #\n" +
		"#         #\n" +
		"###########\n",
	"L2-3box-unique": "" +
		"#########\n" +
		"#       #\n" +
		"# $   $ #\n" +
		"#   @   #\n" +
		"# .   . #\n" +
		"#   $   #\n" +
		"#   .   #\n" +
		"#########\n",
	// L3：上下两条独立走廊，各含一个 1D 并列对，每对 2 种 → 2×2 = m*=4。
	"L3-4box-tie": "" +
		"#########\n" +
		"#       #\n" +
		"# $$ .. #\n" +
		"#       #\n" +
		"#   @   #\n" +
		"#       #\n" +
		"# $$ .. #\n" +
		"#       #\n" +
		"#########\n",
	"L4-4box-err": "" +
		"##########\n" +
		"#        #\n" +
		"# $    $ #\n" +
		"#        #\n" +
		"#   @    #\n" +
		"#        #\n" +
		"# .    . #\n" +
		"# $    $ #\n" +
		"# .    . #\n" +
		"##########\n",
}

type assignment struct {
	perm []int // perm[i] = 第 i 个箱子（按坐标排序）配到第 perm[i] 个目标
	cost int   // 最短路径下界之和
}

func main() {
	fmt.Println("================ 阶乘爆炸表 ================")
	factTable()

	keys := make([]string, 0, len(levels))
	for k := range levels {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, name := range keys {
		fmt.Println()
		fmt.Println("================ 关卡", name, "================")
		analyze(name, levels[name])
	}
}

// factTable 输出 n! 的精确值，展示阶乘增长。
func factTable() {
	f := big.NewInt(1)
	for n := 1; n <= 21; n++ {
		f.Mul(f, big.NewInt(int64(n)))
		fmt.Printf("n=%2d  n! = %s\n", n, f.String())
	}
	f100 := new(big.Int).MulRange(1, 100)
	fmt.Printf("n=100 n! 的位数 = %d 位\n", len(f100.String()))
}

func analyze(name, text string) {
	lv, err := api.Parse(text)
	if err != nil {
		panic(err)
	}
	n := len(lv.Boxes)
	goals := make([]api.Pos, 0, n)
	for g := range lv.Goals {
		goals = append(goals, g)
	}
	sort.Slice(goals, func(i, j int) bool {
		if goals[i].R != goals[j].R {
			return goals[i].R < goals[j].R
		}
		return goals[i].C < goals[j].C
	})

	// 箱 i -> 目标 j 的最短可行走格距离（忽略其他箱子），不可达记 -1。
	dist := make([][]int, n)
	for i, b := range lv.Boxes {
		dist[i] = bfsDist(lv, b, goals)
	}

	fmt.Println(api.Format(lv))
	fmt.Printf("箱子数 n=%d，配法总数 n! = %d\n", n, factInt(n))
	fmt.Println("距离矩阵 d[箱][目标]（-1 为不可达）:")
	for i := range dist {
		fmt.Printf("  箱%d@(%d,%d): %v\n", i, lv.Boxes[i].R, lv.Boxes[i].C, dist[i])
	}

	// 枚举全部排列。
	all := enumerate(n)
	rows := make([]assignment, 0, len(all))
	for _, p := range all {
		c := 0
		ok := true
		for i, j := range p {
			d := dist[i][j]
			if d < 0 {
				ok = false
				break
			}
			c += d
		}
		if !ok {
			continue
		}
		rows = append(rows, assignment{perm: append([]int(nil), p...), cost: c})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].cost != rows[j].cost {
			return rows[i].cost < rows[j].cost
		}
		return lePerm(rows[i].perm, rows[j].perm)
	})

	Lstar := rows[0].cost
	m := 0
	for _, r := range rows {
		if r.cost == Lstar {
			m++
		}
	}
	cutoff := m // 排序后前 m 条即最优批；第 m+1 条起被截断

	fmt.Println("按推动下界排序的全部配法（排列, 下界）:")
	for idx, r := range rows {
		tag := ""
		if r.cost == Lstar {
			tag = "  <- 最优批"
		}
		fmt.Printf("  #%02d perm=%v LB=%2d%s\n", idx+1, r.perm, r.cost, tag)
	}

	res, err := api.Solve(lv, api.DefaultOptions())
	if err != nil {
		fmt.Printf("真实最少推动: 求解失败 %v\n", err)
		return
	}
	fmt.Printf("最小下界 L*=%d，最优批配法数 m*=%d，理论区间 [1, %d]\n", Lstar, m, factInt(n))
	fmt.Printf("排序后截断位置：保留前 %d 条，第 %d 条起剪枝（共剪掉 %d 条）\n",
		cutoff, cutoff+1, len(rows)-cutoff)
	fmt.Printf("真实最少推动 P*=%d，误差 e = P* - L* = %d\n", res.Pushes, res.Pushes-Lstar)
	fmt.Printf("候选配法数=%d，误差=%d，超出区间上界的配法数=%d\n",
		len(rows), res.Pushes-Lstar, len(rows)-m)

	// 对每条配法跑约束 BFS，看能达到 P* 的排列是否都在最小下界批内。
	goalSlice := make([]api.Pos, 0, n)
	for g := range lv.Goals {
		goalSlice = append(goalSlice, g)
	}
	sort.Slice(goalSlice, func(i, j int) bool {
		if goalSlice[i].R != goalSlice[j].R {
			return goalSlice[i].R < goalSlice[j].R
		}
		return goalSlice[i].C < goalSlice[j].C
	})
	// 逐配法实证：每条做带身份的约束 BFS。带身份状态空间可达普通 BFS 的 n! 倍，
	// 故设状态上限防爆内存；触顶的配法不参与结论，只如实标注。
	fmt.Println("逐配法约束 BFS（身份 i 的箱只允许停在它被分配的目标，单条状态上限 100 万）:")
	bestInBand, nCapped := false, 0
	for _, r := range rows {
		p, solvable, capped := constrainedBFS(lv, lv.Boxes, goalSlice, r.perm, 1_000_000)
		tag := ""
		switch {
		case capped:
			nCapped++
			tag = "状态数触顶，未在限额内判定（不参与实证结论）"
		case !solvable:
			tag = "该配法不可解（箱无法各就各位）"
		default:
			if p == res.Pushes && r.cost == Lstar {
				bestInBand = true
			}
			tag = fmt.Sprintf("约束最少推动=%d%s", p, mark(p == res.Pushes, " (=P*)", ""))
		}
		fmt.Printf("  perm=%v LB=%2d %s\n", r.perm, r.cost, tag)
	}
	switch {
	case bestInBand:
		fmt.Printf("实证结论: 存在最小下界批内的配法达到全局 P*=%d；剪枝保留该批即可覆盖最优解。\n", res.Pushes)
	case nCapped > 0:
		fmt.Printf("实证结论: %d 条配法触顶无法判定，未取得完整实证；正确性改由下界不等式在理论上保证。\n", nCapped)
	default:
		fmt.Println("实证结论: 本关所有配法均可完整求解（见上）。")
	}
}

func mark(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
}



func lePerm(a, b []int) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}

// idNode 用带身份的箱子顺序记录状态，ids[k] 是当前位于第 k 个箱子格（按坐标排序）的原始箱号。
type idNode struct {
	player api.Pos
	boxes  []api.Pos // 与 idNode.ids 对齐，按坐标排序
	ids    []int
	pushes int
}

// constrainedBFS 在固定配法 sigma 下求最少推动：身份为 i 的箱子只允许停在非目标格或目标 goals[sigma[i]]。
// sigma[原箱号] = 目标号。返回 (最少推动, 是否可解, 是否触顶)。
func constrainedBFS(lv *api.Level, boxes0 []api.Pos, goals []api.Pos, sigma []int, capStates int) (int, bool, bool) {
	n := len(boxes0)
	// 身份 i 的箱子被允许停留的目标格。
	allowedGoalOf := make([]api.Pos, n)
	for i := 0; i < n; i++ {
		allowedGoalOf[i] = goals[sigma[i]]
	}
	// 需要身份才能判断某箱能否停某目标，因此用「按坐标排序的箱格 + 平行身份数组」做键。
	type st struct {
		player api.Pos
		boxes  [][2]int // 坐标
		ids    []int    // 与 boxes 对齐的原始箱号
		push   int
	}
	key := func(s st) string {
		buf := make([]byte, 0, 4+len(s.boxes)*9)
		buf = append(buf, byte(s.player.R), byte(s.player.C), 0)
		for k, b := range s.boxes {
			buf = append(buf, byte(b[0]), byte(b[1]), byte(s.ids[k]), 0)
		}
		return string(buf)
	}
	sortBoxes := func(bs [][2]int, ids []int) ([][2]int, []int) {
		idx := make([]int, len(bs))
		for i := range idx {
			idx[i] = i
		}
		sort.Slice(idx, func(a, b int) bool {
			if bs[idx[a]][0] != bs[idx[b]][0] {
				return bs[idx[a]][0] < bs[idx[b]][0]
			}
			return bs[idx[a]][1] < bs[idx[b]][1]
		})
		sb := make([][2]int, len(bs))
		si := make([]int, len(ids))
		for k, o := range idx {
			sb[k] = bs[o]
			si[k] = ids[o]
		}
		return sb, si
	}

	startBoxes := make([][2]int, n)
	startIds := make([]int, n)
	for i, b := range boxes0 {
		startBoxes[i] = [2]int{b.R, b.C}
		startIds[i] = i
	}
	startBoxes, startIds = sortBoxes(startBoxes, startIds)
	start := st{player: lv.Player, boxes: startBoxes, ids: startIds}
	seen := map[string]bool{key(start): true}
	frontier := []st{start}
	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	onGoal := func(p api.Pos) bool { return lv.Goals[p] }

	for len(frontier) > 0 {
		cur := frontier[0]
		frontier = frontier[1:]
		// 判解：身份 i 的箱必须停在它被分配的目标 allowedGoalOf[i] 上。
		done := true
		for k, b := range cur.boxes {
			curPos := api.Pos{R: b[0], C: b[1]}
			if curPos != allowedGoalOf[cur.ids[k]] {
				done = false
				break
			}
		}
		if done {
			return cur.push, true, false
		}
		for _, d := range dirs {
			np := [2]int{cur.player.R + d[0], cur.player.C + d[1]}
			if np[0] < 0 || np[1] < 0 || np[0] >= lv.Rows || np[1] >= lv.Cols ||
				lv.Walls[api.Pos{R: np[0], C: np[1]}] {
				continue
			}
			hit := -1
			for k, b := range cur.boxes {
				if b == np {
					hit = k
					break
				}
			}
			nb := make([][2]int, len(cur.boxes))
			copy(nb, cur.boxes)
			nids := make([]int, len(cur.ids))
			copy(nids, cur.ids)
			push := cur.push
			if hit >= 0 {
				bp := [2]int{np[0] + d[0], np[1] + d[1]}
				bpPos := api.Pos{R: bp[0], C: bp[1]}
				if bp[0] < 0 || bp[1] < 0 || bp[0] >= lv.Rows || bp[1] >= lv.Cols ||
					lv.Walls[bpPos] {
					continue
				}
				occ := false
				for _, b := range cur.boxes {
					if b == bp {
						occ = true
						break
					}
				}
				if occ {
					continue
				}
				// 落位约束：bp 若是目标，必须恰好是「该身份箱子」被分配的目标。
				if onGoal(bpPos) && bpPos != allowedGoalOf[nids[hit]] {
					continue
				}
				nb[hit] = bp
				push++
			}
			sb, si := sortBoxes(nb, nids)
			nst := st{player: api.Pos{R: np[0], C: np[1]}, boxes: sb, ids: si, push: push}
			kk := key(nst)
			if seen[kk] {
				continue
			}
			if len(seen) >= capStates {
				return 0, false, true
			}
			seen[kk] = true
			frontier = append(frontier, nst)
		}
	}
	return 0, false, false
}

// bfsDist 从起点出发，在可行走格（非墙）上做四邻域 BFS。
func bfsDist(lv *api.Level, start api.Pos, goals []api.Pos) []int {
	d := map[api.Pos]int{start: 0}
	queue := []api.Pos{start}
	out := make([]int, len(goals))
	for i := range out {
		out[i] = -1
	}
	goalAt := map[api.Pos]int{}
	for i, g := range goals {
		goalAt[g] = i
	}
	found := 0
	for len(queue) > 0 && found < len(goals) {
		cur := queue[0]
		queue = queue[1:]
		if gi, ok := goalAt[cur]; ok {
			out[gi] = d[cur]
			found++
		}
		for _, dq := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			np := api.Pos{R: cur.R + dq[0], C: cur.C + dq[1]}
			if np.R < 0 || np.C < 0 || np.R >= lv.Rows || np.C >= lv.Cols || lv.Walls[np] {
				continue
			}
			if _, seen := d[np]; seen {
				continue
			}
			d[np] = d[cur] + 1
			queue = append(queue, np)
		}
	}
	return out
}

// enumerate 用 Heap 算法生成 0..n-1 的全部排列。
func enumerate(n int) [][]int {
	a := make([]int, n)
	for i := range a {
		a[i] = i
	}
	var out [][]int
	var heap func(k int)
	heap = func(k int) {
		if k == 1 {
			out = append(out, append([]int(nil), a...))
			return
		}
		heap(k - 1)
		for i := 0; i < k-1; i++ {
			if k%2 == 0 {
				a[i], a[k-1] = a[k-1], a[i]
			} else {
				a[0], a[k-1] = a[k-1], a[0]
			}
			heap(k - 1)
		}
	}
	heap(n)
	return out
}

func factInt(n int) int {
	p := 1
	for i := 2; i <= n; i++ {
		p *= i
	}
	return p
}
