// 本文件为深度上界/下界分析提供带测量的搜索。
// 规则与 Solve 完全一致（同一状态键、同一角落死锁剪枝），
// 区别在于找到解后不停止，继续耗尽队列，
// 以量出完整可达状态数与最深展开层。
package search

import (
	"golevel/internal/deadlock"
	"golevel/internal/model"
)

// Stats 是一次带测量搜索的结果。深度一律以 BFS 层计，每层对应一次玩家移动。
type Stats struct {
	Solved   bool // 是否有解
	SolDepth int  // 目标首次出现的层号，即最短解长度（下界的实测值）
	MaxDepth int  // 队列耗尽前出现过的最深层号（实测展开深度）
	States   int  // 入队状态总数（含起点），即可达状态数
	Layers   int  // 非空层数
}

// Inspect 按 Solve 的同一套规则做广度优先搜索，但不在目标处停止。
func Inspect(lv *model.Level) Stats {
	start := make([][2]int, len(lv.Boxes))
	for i, b := range lv.Boxes {
		start[i] = [2]int{b.R, b.C}
	}
	st := Stats{SolDepth: -1}
	if deadlock.CountCorner(lv, start) > 0 {
		return st
	}
	type qnode struct {
		player model.Pos
		boxes  [][2]int
		depth  int
	}
	frontier := []qnode{{player: lv.Player, boxes: start}}
	seen := map[string]bool{key(lv.Player, start): true}
	st.States = 1
	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	for len(frontier) > 0 {
		cur := frontier[0]
		frontier = frontier[1:]
		if cur.depth > st.MaxDepth {
			st.MaxDepth = cur.depth
			st.Layers = cur.depth + 1
		}
		if st.SolDepth < 0 && solved(lv, cur.boxes) {
			st.Solved = true
			st.SolDepth = cur.depth
		}
		for _, d := range dirs {
			np := model.Pos{R: cur.player.R + d[0], C: cur.player.C + d[1]}
			if np.R < 0 || np.C < 0 || np.R >= lv.Rows || np.C >= lv.Cols || lv.Walls[np] {
				continue
			}
			boxes := make([][2]int, len(cur.boxes))
			copy(boxes, cur.boxes)
			if idx := boxIndex(boxes, np); idx >= 0 {
				bp := model.Pos{R: np.R + d[0], C: np.C + d[1]}
				if bp.R < 0 || bp.C < 0 || bp.R >= lv.Rows || bp.C >= lv.Cols || lv.Walls[bp] {
					continue
				}
				if boxIndex(boxes, bp) >= 0 {
					continue
				}
				boxes[idx] = [2]int{bp.R, bp.C}
			}
			if deadlock.CountCorner(lv, boxes) > 0 {
				continue
			}
			k := key(np, boxes)
			if seen[k] {
				continue
			}
			seen[k] = true
			st.States++
			frontier = append(frontier, qnode{player: np, boxes: boxes, depth: cur.depth + 1})
		}
	}
	return st
}
