// Package analysis 在静态墙布局上做结构性分析：
// 卡死位置集合、通道拐点、死端/孤立格与简单死格（反向可达）。
// 所有结果只依赖墙与目标布局，与箱子初始位置、玩家位置无关。
package analysis

import (
	"sort"

	"golevel/internal/deadlock"
	"golevel/internal/grid"
	"golevel/internal/model"
)

// Report 是一张关卡的结构分析结果，各坐标切片均按行优先排序。
type Report struct {
	Name        string
	Boxes       int
	Freeze      []model.Pos // 卡死位置集合 S：箱子放上去后任何解都必须绕开的格子
	Turns       []model.Pos // 通道拐点：可行方向恰为两个且互相垂直的非墙格
	DeadEnds    []model.Pos // 死端：可行方向恰为一个的非墙格
	Isolated    []model.Pos // 孤立格：没有可行方向的非墙格
	GoalDeadEnd []model.Pos // 死端中属于目标的格子（不计入卡死集合）
	DeadSquares []model.Pos // 简单死格：反向推箱 BFS 从目标不可达的非墙格
}

// 行优先排序。
func sortRowMajor(ps []model.Pos) {
	sort.Slice(ps, func(i, j int) bool {
		if ps[i].R != ps[j].R {
			return ps[i].R < ps[j].R
		}
		return ps[i].C < ps[j].C
	})
}

// degree 返回非墙可行邻格数（四邻域，界外与墙都不可行）。
func degree(lv *model.Level, p model.Pos) int {
	return len(grid.Neighbors(lv, p))
}

// isTurn 判定通道拐点：恰好两个可行方向，且二者垂直（一水平一竖直）。
func isTurn(lv *model.Level, p model.Pos) bool {
	ns := grid.Neighbors(lv, p)
	if len(ns) != 2 {
		return false
	}
	horizontal := ns[0].R == p.R || ns[1].R == p.R
	vertical := ns[0].C == p.C || ns[1].C == p.C
	return horizontal && vertical
}

// reverseReach 做反向推箱可达性分析：
// 把目标格作为箱子可达起点；若箱子能停在 p，且 q 与 p 相邻、
// q 的另一侧 s=2q-p 也是非墙格（玩家可站在 s 把箱子从 q 推进 p），
// 则 q 可达。最终不可达的非墙格即简单死格（单箱视角）。
func reverseReach(lv *model.Level) map[model.Pos]bool {
	ok := map[model.Pos]bool{}
	var queue []model.Pos
	for g := range lv.Goals {
		if !ok[g] {
			ok[g] = true
			queue = append(queue, g)
		}
	}
	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	free := func(p model.Pos) bool {
		if p.R < 0 || p.C < 0 || p.R >= lv.Rows || p.C >= lv.Cols {
			return false
		}
		return !lv.Walls[p]
	}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, d := range dirs {
			q := model.Pos{R: p.R - d[0], C: p.C - d[1]}
			s := model.Pos{R: q.R - d[0], C: q.C - d[1]}
			if free(q) && free(s) && !ok[q] {
				ok[q] = true
				queue = append(queue, q)
			}
		}
	}
	return ok
}

// Build 对一张关卡做完整结构分析。
// Freeze 直接取自 deadlock.Precompute，保证与搜索期判定同源。
func Build(name string, lv *model.Level) *Report {
	rep := &Report{Name: name, Boxes: len(lv.Boxes)}
	table := deadlock.Precompute(lv)
	reachable := reverseReach(lv)
	for r := 0; r < lv.Rows; r++ {
		for c := 0; c < lv.Cols; c++ {
			p := model.Pos{R: r, C: c}
			if lv.Walls[p] {
				continue
			}
			if table[p] {
				rep.Freeze = append(rep.Freeze, p)
			}
			switch degree(lv, p) {
			case 0:
				rep.Isolated = append(rep.Isolated, p)
			case 1:
				rep.DeadEnds = append(rep.DeadEnds, p)
				if lv.Goals[p] {
					rep.GoalDeadEnd = append(rep.GoalDeadEnd, p)
				}
			}
			if isTurn(lv, p) {
				rep.Turns = append(rep.Turns, p)
			}
			if !reachable[p] {
				rep.DeadSquares = append(rep.DeadSquares, p)
			}
		}
	}
	sortRowMajor(rep.Freeze)
	sortRowMajor(rep.Turns)
	sortRowMajor(rep.DeadEnds)
	sortRowMajor(rep.Isolated)
	sortRowMajor(rep.GoalDeadEnd)
	sortRowMajor(rep.DeadSquares)
	return rep
}

// BoundResult 是上界核对结果。
type BoundResult struct {
	Turns      int         // 上界 T（通道拐点数）
	Freeze     int         // 卡死集合大小 |S|
	Holds      bool        // 是否满足 |S| <= T
	Extras     []model.Pos // 越界时多出的格子：S 中不属于拐点的部分
	NonGoalDeg []model.Pos // 非目标的死端与孤立格（上界缺口的来源）
}

// CheckBound 核对 |S| <= 通道拐点数，并给出越界格子。
func (r *Report) CheckBound() BoundResult {
	turn := map[model.Pos]bool{}
	for _, p := range r.Turns {
		turn[p] = true
	}
	res := BoundResult{Turns: len(r.Turns), Freeze: len(r.Freeze), Holds: len(r.Freeze) <= len(r.Turns)}
	for _, p := range r.Freeze {
		if !turn[p] {
			res.Extras = append(res.Extras, p)
		}
	}
	for _, p := range r.DeadEnds {
		if !containsPos(r.GoalDeadEnd, p) {
			res.NonGoalDeg = append(res.NonGoalDeg, p)
		}
	}
	res.NonGoalDeg = append(res.NonGoalDeg, r.Isolated...)
	sortRowMajor(res.Extras)
	sortRowMajor(res.NonGoalDeg)
	return res
}

func containsPos(ps []model.Pos, q model.Pos) bool {
	for _, p := range ps {
		if p == q {
			return true
		}
	}
	return false
}

// FormatCoord 把坐标格式化成 (r,c)，行列均从零起，便于逐格核对。
func FormatCoord(p model.Pos) string {
	return "(" + itoa(p.R) + "," + itoa(p.C) + ")"
}

// FormatCoords 格式化坐标列表，行优先顺序由调用方保证。
func FormatCoords(ps []model.Pos) string {
	if len(ps) == 0 {
		return "∅"
	}
	out := ""
	for i, p := range ps {
		if i > 0 {
			out += " "
		}
		out += FormatCoord(p)
	}
	return out
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}
