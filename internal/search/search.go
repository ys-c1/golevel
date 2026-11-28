// Package search 用广度优先找最少推动次数的解。
package search

import (
	"fmt"
	"sort"

	"golevel/internal/deadlock"
	"golevel/internal/grid"
	"golevel/internal/model"
)

// Result 是求解结果。
type Result struct {
	Pushes int
	Moves  int
	Path   []string
}

type node struct {
	player model.Pos
	boxes  [][2]int
	pushes int
	moves  int
}

func key(p model.Pos, boxes [][2]int) string {
	sorted := make([][2]int, len(boxes))
	copy(sorted, boxes)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i][0] != sorted[j][0] {
			return sorted[i][0] < sorted[j][0]
		}
		return sorted[i][1] < sorted[j][1]
	})
	buf := make([]byte, 0, 4+len(sorted)*8)
	buf = append(buf, byte(p.R), byte(p.C), 0)
	for _, b := range sorted {
		buf = append(buf, byte(b[0]), byte(b[1]))
	}
	return string(buf)
}

func boxIndex(boxes [][2]int, p model.Pos) int {
	for i, b := range boxes {
		if b[0] == p.R && b[1] == p.C {
			return i
		}
	}
	return -1
}

func solved(lv *model.Level, boxes [][2]int) bool {
	for _, b := range boxes {
		if !lv.Goals[model.Pos{R: b[0], C: b[1]}] {
			return false
		}
	}
	return true
}

// Solve 返回最少推动次数的解，无解时返回错误。
func Solve(lv *model.Level) (Result, error) {
	return SolveOpts(lv, true)
}

// SolveOpts 求解；useTable 为假时不用预计算表，只保留原有的角落死锁判定。
func SolveOpts(lv *model.Level, useTable bool) (Result, error) {
	// 死锁表只由墙决定，整场搜索只建一次，之后按坐标查。
	var table *deadlock.Table
	if useTable {
		table = deadlock.Build(deadlock.WallsOf(lv))
	}
	start := make([][2]int, len(lv.Boxes))
	for i, b := range lv.Boxes {
		start[i] = [2]int{b.R, b.C}
	}
	if table != nil && boxOnDead(lv, table, start) {
		return Result{}, fmt.Errorf("%w: 初始即死锁位", model.ErrNoSolution)
	}
	frontier := []node{{player: lv.Player, boxes: start}}
	seen := map[string]bool{key(lv.Player, start): true}
	dirs := []struct {
		d  [2]int
		ch string
	}{
		{[2]int{-1, 0}, "u"},
		{[2]int{1, 0}, "d"},
		{[2]int{0, -1}, "l"},
		{[2]int{0, 1}, "r"},
	}
	for len(frontier) > 0 {
		cur := frontier[0]
		frontier = frontier[1:]
		if solved(lv, cur.boxes) {
			return Result{Pushes: cur.pushes, Moves: cur.moves}, nil
		}
		for _, dir := range dirs {
			np := model.Pos{R: cur.player.R + dir.d[0], C: cur.player.C + dir.d[1]}
			if np.R < 0 || np.C < 0 || np.R >= lv.Rows || np.C >= lv.Cols || lv.Walls[np] {
				continue
			}
			boxes := make([][2]int, len(cur.boxes))
			copy(boxes, cur.boxes)
			pushes := cur.pushes
			if idx := boxIndex(boxes, np); idx >= 0 {
				bp := model.Pos{R: np.R + dir.d[0], C: np.C + dir.d[1]}
				if bp.R < 0 || bp.C < 0 || bp.R >= lv.Rows || bp.C >= lv.Cols || lv.Walls[bp] {
					continue
				}
				if boxIndex(boxes, bp) >= 0 {
					continue
				}
				boxes[idx] = [2]int{bp.R, bp.C}
				pushes++
			}
			cnt := deadlock.CountCorner(lv, boxes)
			if cnt > 0 {
				continue
			}
			if table != nil && boxOnDead(lv, table, boxes) {
				continue
			}
			k := key(np, boxes)
			if seen[k] {
				continue
			}
			seen[k] = true
			frontier = append(frontier, node{player: np, boxes: boxes, pushes: pushes, moves: cur.moves + 1})
		}
	}
	return Result{}, fmt.Errorf("%w: 搜索耗尽", model.ErrNoSolution)
}

// boxOnDead 按坐标查表，只要有一只箱子落在死锁位就剪枝。
//
// 例外：已经停在目标上的箱子不剪。表不看目标（这正是它只依赖墙的原因），
// 而目标可以开在死锁格上；已到位的箱子不再需要推动，此时判死会误杀正解。
func boxOnDead(lv *model.Level, table *deadlock.Table, boxes [][2]int) bool {
	for _, b := range boxes {
		if lv.Goals[model.Pos{R: b[0], C: b[1]}] {
			continue
		}
		if table.Dead(b[0], b[1]) {
			return true
		}
	}
	return false
}

// NeighborCount 返回某格的可行方向数，用于统计窄道。
func NeighborCount(lv *model.Level, p model.Pos) int {
	return len(grid.Neighbors(lv, p))
}
