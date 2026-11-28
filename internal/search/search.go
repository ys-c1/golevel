// Package search 用广度优先找最少推动次数的解。
package search

import (
	"errors"
	"fmt"
	"sort"

	"golevel/internal/deadlock"
	"golevel/internal/grid"
	"golevel/internal/model"
)

// ErrTooManyStates 表示搜索状态数超过上限，可解性未知。
var ErrTooManyStates = errors.New("状态数超限")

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
	return SolveLimit(lv, 0)
}

// SolveLimit 与 Solve 相同，但 maxStates > 0 时限制入队状态数，
// 超限返回 ErrTooManyStates，此时可解性未知。
func SolveLimit(lv *model.Level, maxStates int) (Result, error) {
	start := make([][2]int, len(lv.Boxes))
	for i, b := range lv.Boxes {
		start[i] = [2]int{b.R, b.C}
	}
	if deadlock.CountCorner(lv, start) > 0 {
		return Result{}, fmt.Errorf("%w: 初始即角落死锁", model.ErrNoSolution)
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
		if maxStates > 0 && len(seen) > maxStates {
			return Result{}, fmt.Errorf("%w: 状态=%d 上限=%d", ErrTooManyStates, len(seen), maxStates)
		}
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

// NeighborCount 返回某格的可行方向数，用于统计窄道。
func NeighborCount(lv *model.Level, p model.Pos) int {
	return len(grid.Neighbors(lv, p))
}
