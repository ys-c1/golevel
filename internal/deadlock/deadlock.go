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

// Precompute 预计算整张卡死位置表：对关卡内每个非墙格调用一次 Corner。
// 判定只引用 Walls、Goals 与网格尺寸，与箱子初始位置、玩家位置无关，
// 因此同一墙布局只需算一次；搜索期对任意状态的箱子判定均查这张表。
// 为保证不出现两套判定，本函数是 Corner 谓词的唯一批量入口，逐格结果
// 必须与直接调用 Corner 完全一致（由 internal/deadlock 测试强制）。
func Precompute(lv *model.Level) map[model.Pos]bool {
	table := make(map[model.Pos]bool)
	for r := 0; r < lv.Rows; r++ {
		for c := 0; c < lv.Cols; c++ {
			p := model.Pos{R: r, C: c}
			if lv.Walls[p] {
				continue
			}
			if Corner(lv, p) {
				table[p] = true
			}
		}
	}
	return table
}

// OnTable 报告箱子所在格是否在预计算的卡死位置表中，
// 供搜索期逐箱判定，语义与 Corner(lv, p) 相同。
func OnTable(table map[model.Pos]bool, p model.Pos) bool {
	return table[p]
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
