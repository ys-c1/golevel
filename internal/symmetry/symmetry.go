// Package symmetry 计算关卡在二面体群 D4 下的稳定子，
// 并把对称作用到推动序列上，用于分析解空间的轨道结构。
package symmetry

import (
	"sort"

	"golevel/internal/model"
	"golevel/internal/solutions"
)

// Transform 是网格坐标的一个刚体变换。
type Transform struct {
	Name  string
	Apply func(r, c, rows, cols int) (int, int)
}

// All 返回对 rows×cols 网格有意义的全部 D4 元素；
// 非方阵时跳过含转置的四个元素。
func All(rows, cols int) []Transform {
	ts := []Transform{
		{"id", func(r, c, R, C int) (int, int) { return r, c }},
		{"rot180", func(r, c, R, C int) (int, int) { return R - 1 - r, C - 1 - c }},
		{"flipH", func(r, c, R, C int) (int, int) { return R - 1 - r, c }},
		{"flipV", func(r, c, R, C int) (int, int) { return r, C - 1 - c }},
	}
	if rows == cols {
		ts = append(ts,
			Transform{"rot90", func(r, c, R, C int) (int, int) { return c, R - 1 - r }},
			Transform{"rot270", func(r, c, R, C int) (int, int) { return C - 1 - c, r }},
			Transform{"transpose", func(r, c, R, C int) (int, int) { return c, r }},
			Transform{"anti", func(r, c, R, C int) (int, int) { return C - 1 - c, R - 1 - r }},
		)
	}
	return ts
}

func mappedSet(lv *model.Level, t Transform, walls bool) map[model.Pos]bool {
	src := lv.Goals
	if walls {
		src = lv.Walls
	}
	out := make(map[model.Pos]bool, len(src))
	for p := range src {
		r, c := t.Apply(p.R, p.C, lv.Rows, lv.Cols)
		out[model.Pos{R: r, C: c}] = true
	}
	return out
}

func sameSet(a, b map[model.Pos]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for p := range a {
		if !b[p] {
			return false
		}
	}
	return true
}

// Stabilizer 返回保持关卡不变的变换集合：墙、目标、箱子多重集与玩家位置均不变。
func Stabilizer(lv *model.Level) []Transform {
	var out []Transform
	for _, t := range All(lv.Rows, lv.Cols) {
		if !sameSet(mappedSet(lv, t, true), lv.Walls) {
			continue
		}
		if !sameSet(mappedSet(lv, t, false), lv.Goals) {
			continue
		}
		boxes := make([]model.Pos, len(lv.Boxes))
		for i, b := range lv.Boxes {
			r, c := t.Apply(b.R, b.C, lv.Rows, lv.Cols)
			boxes[i] = model.Pos{R: r, C: c}
		}
		sort.Slice(boxes, func(i, j int) bool {
			if boxes[i].R != boxes[j].R {
				return boxes[i].R < boxes[j].R
			}
			return boxes[i].C < boxes[j].C
		})
		same := len(boxes) == len(lv.Boxes)
		for i := range boxes {
			if same && boxes[i] != lv.Boxes[i] {
				same = false
			}
		}
		if !same {
			continue
		}
		pr, pc := t.Apply(lv.Player.R, lv.Player.C, lv.Rows, lv.Cols)
		if pr != lv.Player.R || pc != lv.Player.C {
			continue
		}
		out = append(out, t)
	}
	return out
}

// ApplyPush 把变换作用到一次推动上。
func ApplyPush(t Transform, rows, cols int, p solutions.Push) solutions.Push {
	fr, fc := t.Apply(p.FromR, p.FromC, rows, cols)
	tr, tc := t.Apply(p.ToR, p.ToC, rows, cols)
	return solutions.Push{FromR: fr, FromC: fc, ToR: tr, ToC: tc}
}

// ApplySolution 把变换作用到整条推动序列上。
func ApplySolution(t Transform, rows, cols int, s []solutions.Push) []solutions.Push {
	out := make([]solutions.Push, len(s))
	for i, p := range s {
		out[i] = ApplyPush(t, rows, cols, p)
	}
	return out
}
