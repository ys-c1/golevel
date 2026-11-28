// Package deadlock 做简单死锁判定，含角落死锁与冻结箱判定。
package deadlock

import "golevel/internal/model"

// Corner 判断某格是否为角落死锁位，即两个相邻方向都是墙且该格不是目标。
func Corner(lv *model.Level, p model.Pos) bool {
	if lv.Goals[p] {
		return false
	}
	up := lv.Walls[model.Pos{R: p.R - 1, C: p.C}] || p.R == 0
	down := lv.Walls[model.Pos{R: p.R + 1, C: p.C}] || p.R == lv.Rows-1
	left := lv.Walls[model.Pos{R: p.R, C: p.C - 1}] || p.C == 0
	right := lv.Walls[model.Pos{R: p.R, C: p.C + 1}] || p.C == lv.Cols-1
	return (up && left) || (up && right) || (down && left) || (down && right)
}

// CountCorner 统计当前状态下落在角落死锁位的箱子数。
func CountCorner(lv *model.Level, boxes [][2]int) int {
	n := 0
	for _, b := range boxes {
		if Corner(lv, model.Pos{R: b[0], C: b[1]}) {
			n++
		}
	}
	return n
}

// Frozen 判断两箱是否互相贴成横向或纵向的一对且两端都是墙，此时若都不在目标上即死锁。
func Frozen(lv *model.Level, a, b model.Pos) bool {
	if lv.Goals[a] && lv.Goals[b] {
		return false
	}
	adjR := a.R == b.R && abs(a.C-b.C) == 1
	adjC := a.C == b.C && abs(a.R-b.R) == 1
	if !adjR && !adjC {
		return false
	}
	if adjR {
		left := model.Pos{R: a.R, C: min(a.C, b.C) - 1}
		right := model.Pos{R: a.R, C: max(a.C, b.C) + 1}
		return blocked(lv, left) && blocked(lv, right)
	}
	up := model.Pos{R: min(a.R, b.R) - 1, C: a.C}
	down := model.Pos{R: max(a.R, b.R) + 1, C: a.C}
	return blocked(lv, up) && blocked(lv, down)
}

// MovableDirs 返回箱子 p 的可移动方向集合：目标格在界内、非墙且非其他箱子。
// 方向以 (dR, dC) 表示，顺序为上、下、左、右。
func MovableDirs(lv *model.Level, p model.Pos, boxes map[model.Pos]bool) [][2]int {
	dirs := [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	out := make([][2]int, 0, 4)
	for _, d := range dirs {
		q := model.Pos{R: p.R + d[0], C: p.C + d[1]}
		if q.R < 0 || q.C < 0 || q.R >= lv.Rows || q.C >= lv.Cols {
			continue
		}
		if lv.Walls[q] || boxes[q] {
			continue
		}
		out = append(out, d)
	}
	return out
}

// JammedPair 判断相邻两箱是否互相顶死：两箱可移动方向集合的交为空，
// 即 M(a) ∩ M(b) = ∅，且两箱不都在目标上。
// 交为空意味着两箱不存在共同的平移方向，无法在通道里整体挪动，
// 而沿轴向的推动又被对方挡住，垂直方向被墙挡住，故两箱均不可动。
func JammedPair(lv *model.Level, a, b model.Pos) bool {
	if lv.Goals[a] && lv.Goals[b] {
		return false
	}
	adj := (a.R == b.R && abs(a.C-b.C) == 1) || (a.C == b.C && abs(a.R-b.R) == 1)
	if !adj {
		return false
	}
	boxes := map[model.Pos]bool{a: true, b: true}
	ma := MovableDirs(lv, a, boxes)
	mb := MovableDirs(lv, b, boxes)
	for _, da := range ma {
		for _, db := range mb {
			if da == db {
				return false
			}
		}
	}
	return true
}

// FindFrozen 列出所有被 Frozen 判为死锁的箱对。
func FindFrozen(lv *model.Level, boxes [][2]int) [][2]model.Pos {
	return findPairs(lv, boxes, Frozen)
}

// FindJammed 列出所有被 JammedPair 判为互相顶死的箱对。
func FindJammed(lv *model.Level, boxes [][2]int) [][2]model.Pos {
	return findPairs(lv, boxes, JammedPair)
}

func findPairs(lv *model.Level, boxes [][2]int, pred func(*model.Level, model.Pos, model.Pos) bool) [][2]model.Pos {
	var out [][2]model.Pos
	for i := 0; i < len(boxes); i++ {
		for j := i + 1; j < len(boxes); j++ {
			a := model.Pos{R: boxes[i][0], C: boxes[i][1]}
			b := model.Pos{R: boxes[j][0], C: boxes[j][1]}
			if pred(lv, a, b) {
				out = append(out, [2]model.Pos{a, b})
			}
		}
	}
	return out
}

func blocked(lv *model.Level, p model.Pos) bool {
	if p.R < 0 || p.C < 0 || p.R >= lv.Rows || p.C >= lv.Cols {
		return true
	}
	return lv.Walls[p]
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
