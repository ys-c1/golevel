// gen 是一次性关卡构造工具：在固定墙布局上组合枚举摆位，
// 用真实求解器筛出可解关卡并核对结构指标，确认后人工落盘到 levels/。
package main

import (
	"fmt"

	"golevel/api"
	"golevel/internal/analysis"
	"golevel/internal/model"
)

func buildText(rows, cols int, wall func(r, c int) bool, goals, boxes map[model.Pos]bool, player model.Pos) string {
	b := make([]byte, 0, rows*(cols+1))
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			p := model.Pos{R: r, C: c}
			switch {
			case wall(r, c):
				b = append(b, '#')
			case p == player:
				if goals[p] {
					b = append(b, '+')
				} else {
					b = append(b, '@')
				}
			case boxes[p]:
				if goals[p] {
					b = append(b, '*')
				} else {
					b = append(b, '$')
				}
			case goals[p]:
				b = append(b, '.')
			default:
				b = append(b, ' ')
			}
		}
		b = append(b, '\n')
	}
	return string(b)
}

// hallWall 9x8 开阔大厅 + 两个 2x2 墙柱，全连通无死端。
func hallWall(r, c int) bool {
	if r == 0 || r == 8 || c == 0 || c == 7 {
		return true
	}
	if (r == 2 || r == 3) && (c == 2 || c == 3) {
		return true
	}
	if (r == 5 || r == 6) && (c == 4 || c == 5) {
		return true
	}
	return false
}

// roomWallV3 7x7 开阔房间，左侧墙 r=3 向内凹龛，死端 (1,1)(3,1)(5,1)。
func roomWallV3(r, c int) bool {
	if r == 0 || r == 6 || c == 0 || c == 6 {
		return true
	}
	if c == 1 && (r == 2 || r == 4) {
		return true
	}
	return false
}

func freeCells(rows, cols int, wall func(r, c int) bool) []model.Pos {
	var out []model.Pos
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if !wall(r, c) {
				out = append(out, model.Pos{R: r, C: c})
			}
		}
	}
	return out
}

// combinations 返回从 cells 中选 k 个的所有组合（规模可控时使用）。
func combinations(cells []model.Pos, k int) [][]model.Pos {
	var out [][]model.Pos
	var rec func(start int, cur []model.Pos)
	rec = func(start int, cur []model.Pos) {
		if len(cur) == k {
			cp := make([]model.Pos, k)
			copy(cp, cur)
			out = append(out, cp)
			return
		}
		for i := start; i < len(cells); i++ {
			rec(i+1, append(cur, cells[i]))
		}
	}
	rec(0, nil)
	return out
}

func asSet(ps []model.Pos) map[model.Pos]bool {
	m := map[model.Pos]bool{}
	for _, p := range ps {
		m[p] = true
	}
	return m
}

func disjoint(a, b map[model.Pos]bool) bool {
	for p := range a {
		if b[p] {
			return false
		}
	}
	return true
}

// search 枚举 n 箱关卡，先按指标 want 过滤，再用求解器确认可解。
func search(name string, rows, cols int, wall func(r, c int) bool, n int,
	want func(analysis.BoundResult) bool) {
	free := freeCells(rows, cols, wall)
	goalCombos := combinations(free, n)
	boxCombos := combinations(free, n)
	checked := 0
	for _, g := range goalCombos {
		gs := asSet(g)
		for _, bx := range boxCombos {
			bs := asSet(bx)
			if !disjoint(gs, bs) {
				continue
			}
			// 玩家选一个不属于箱子的自由格。
			var player model.Pos
			okp := false
			for _, p := range free {
				if !bs[p] {
					player, okp = p, true
					break
				}
			}
			if !okp {
				continue
			}
			text := buildText(rows, cols, wall, gs, bs, player)
			lv, err := api.Parse(text)
			if err != nil {
				continue
			}
			rep := analysis.Build(name, lv)
			bd := rep.CheckBound()
			if !want(bd) {
				continue
			}
			checked++
			if _, serr := api.Solve(lv, api.DefaultOptions()); serr != nil {
				continue
			}
			fmt.Printf("FOUND %s n=%d |S|=%d T=%d extras=%v (metric-checked=%d)\n",
				name, n, bd.Freeze, bd.Turns, analysis.FormatCoords(bd.Extras), checked)
			fmt.Print(text)
			fmt.Println("---")
			return
		}
	}
	fmt.Printf("NO FOUND %s n=%d (metric-checked=%d)\n", name, n, checked)
}

func main() {
	// G3 大厅：要求无死端越界(extra=∅)且严格 |S|<T。
	search("g3-b2", 9, 8, hallWall, 2, func(b analysis.BoundResult) bool {
		return b.Holds && len(b.Extras) == 0 && len(b.NonGoalDeg) == 0 && b.Freeze < b.Turns
	})
	search("g3-b3", 9, 8, hallWall, 3, func(b analysis.BoundResult) bool {
		return b.Holds && len(b.Extras) == 0 && len(b.NonGoalDeg) == 0 && b.Freeze < b.Turns
	})
	// G4 凹龛房间：要求越界且可解。
	search("g4-b2", 7, 7, roomWallV3, 2, func(b analysis.BoundResult) bool {
		return !b.Holds
	})
	search("g4-b3", 7, 7, roomWallV3, 3, func(b analysis.BoundResult) bool {
		return !b.Holds
	})
}
