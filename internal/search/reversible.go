package search

import (
	"golevel/internal/model"
)

// SolveReversible 在只允许可逆推动的前提下求解。
// 能解出说明存在一条每一步推动都可逆的解，即关卡可逆；
// 解不出而 Solve 能解出，则关卡可解却不可逆。
func SolveReversible(lv *model.Level) (Result, error) {
	return solve(lv, func(lv *model.Level, boxes [][2]int, player model.Pos, dir [2]int) bool {
		return ReversiblePush(lv, boxes, player, dir)
	})
}

// ReversiblePush 判断把 player 面前 dir 方向的箱子推一格是否可逆。
// 可逆的判据：推完之后，玩家只凭走动（不再推箱）仍能绕到箱子背后，
// 即箱子新位置沿 dir 的下一格，从而可以把箱子推回去。
func ReversiblePush(lv *model.Level, boxes [][2]int, player model.Pos, dir [2]int) bool {
	from := model.Pos{R: player.R + dir[0], C: player.C + dir[1]}
	idx := boxIndex(boxes, from)
	if idx < 0 {
		return false
	}
	nb := make([][2]int, len(boxes))
	copy(nb, boxes)
	nb[idx] = [2]int{from.R + dir[0], from.C + dir[1]}
	behind := model.Pos{R: from.R + 2*dir[0], C: from.C + 2*dir[1]}
	if !walkable(lv, nb, behind) {
		return false
	}
	// 洪水填充：从玩家推完后的位置 from 出发，看能否走到 behind。
	visited := map[model.Pos]bool{from: true}
	queue := []model.Pos{from}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		if p == behind {
			return true
		}
		for _, d := range dirs {
			q := model.Pos{R: p.R + d.d[0], C: p.C + d.d[1]}
			if visited[q] || !walkable(lv, nb, q) {
				continue
			}
			visited[q] = true
			queue = append(queue, q)
		}
	}
	return false
}

// walkable 报告格子是否可走入：界内、非墙、无箱。
func walkable(lv *model.Level, boxes [][2]int, p model.Pos) bool {
	if p.R < 0 || p.C < 0 || p.R >= lv.Rows || p.C >= lv.Cols || lv.Walls[p] {
		return false
	}
	return boxIndex(boxes, p) < 0
}

// FirstStuck 沿移动序列找到第一次不可逆推动，
// 返回该次推动（To 即卡死时箱子的行列坐标）。
func FirstStuck(lv *model.Level, moves []string) (Push, bool) {
	boxes := make([][2]int, len(lv.Boxes))
	for i, b := range lv.Boxes {
		boxes[i] = [2]int{b.R, b.C}
	}
	player := lv.Player
	for _, m := range moves {
		d := dirOf(m)
		np := model.Pos{R: player.R + d[0], C: player.C + d[1]}
		if idx := boxIndex(boxes, np); idx >= 0 {
			if !ReversiblePush(lv, boxes, player, d) {
				to := model.Pos{R: np.R + d[0], C: np.C + d[1]}
				return Push{Dir: m, From: np, To: to}, true
			}
			boxes[idx] = [2]int{np.R + d[0], np.C + d[1]}
		}
		player = np
	}
	return Push{}, false
}
