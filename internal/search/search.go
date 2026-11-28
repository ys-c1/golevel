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
	Path   []string // 完整移动序列，逐格一步，字母 u/d/l/r
}

// Stats 是一次搜索的过程统计。
type Stats struct {
	Explored int // 入队（visited）的不同状态数，即 seen 表大小
}

type node struct {
	player model.Pos
	boxes  [][2]int
	pushes int
	moves  int
	parent *node
	move   string // 从 parent 到本节点所用方向字母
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

// 四个移动方向与对应字母。
var dirs = []struct {
	d  [2]int
	ch string
}{
	{[2]int{-1, 0}, "u"},
	{[2]int{1, 0}, "d"},
	{[2]int{0, -1}, "l"},
	{[2]int{0, 1}, "r"},
}

// Solve 返回最少推动次数的解，无解时返回错误。
func Solve(lv *model.Level) (Result, error) {
	res, _, err := SolveWithStats(lv)
	return res, err
}

// SolveWithStats 与 Solve 相同，但额外返回搜索统计。
func SolveWithStats(lv *model.Level) (Result, Stats, error) {
	start := make([][2]int, len(lv.Boxes))
	for i, b := range lv.Boxes {
		start[i] = [2]int{b.R, b.C}
	}
	if deadlock.CountCorner(lv, start) > 0 {
		return Result{}, Stats{}, fmt.Errorf("%w: 初始即角落死锁", model.ErrNoSolution)
	}
	root := &node{player: lv.Player, boxes: start}
	frontier := []*node{root}
	seen := map[string]bool{key(lv.Player, start): true}
	for len(frontier) > 0 {
		cur := frontier[0]
		frontier = frontier[1:]
		if solved(lv, cur.boxes) {
			return Result{
				Pushes: cur.pushes,
				Moves:  cur.moves,
				Path:   reconstruct(cur),
			}, Stats{Explored: len(seen)}, nil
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
			frontier = append(frontier, &node{
				player: np,
				boxes:  boxes,
				pushes: pushes,
				moves:  cur.moves + 1,
				parent: cur,
				move:   dir.ch,
			})
		}
	}
	return Result{}, Stats{Explored: len(seen)}, fmt.Errorf("%w: 搜索耗尽", model.ErrNoSolution)
}

// reconstruct 沿父指针还原从根到目标节点的完整移动序列。
func reconstruct(n *node) []string {
	path := make([]string, 0, n.moves)
	var walk func(*node)
	walk = func(x *node) {
		if x.parent != nil {
			walk(x.parent)
			path = append(path, x.move)
		}
	}
	walk(n)
	return path
}

// Replay 从关卡初始状态复放移动序列，返回终态与推动次数。
// 序列非法（撞墙、推箱入墙或推到另一箱上）时返回错误。
func Replay(lv *model.Level, path []string) (model.Pos, [][2]int, int, error) {
	player := lv.Player
	boxes := make([][2]int, len(lv.Boxes))
	for i, b := range lv.Boxes {
		boxes[i] = [2]int{b.R, b.C}
	}
	dmap := map[string][2]int{
		"u": {-1, 0}, "d": {1, 0}, "l": {0, -1}, "r": {0, 1},
	}
	pushes := 0
	for _, s := range path {
		d, ok := dmap[s]
		if !ok {
			return player, boxes, pushes, fmt.Errorf("%w: 非法方向字母 %q", model.ErrBadLevel, s)
		}
		np := model.Pos{R: player.R + d[0], C: player.C + d[1]}
		if np.R < 0 || np.C < 0 || np.R >= lv.Rows || np.C >= lv.Cols || lv.Walls[np] {
			return player, boxes, pushes, fmt.Errorf("%w: 移动撞墙 %q", model.ErrBadLevel, s)
		}
		if idx := boxIndex(boxes, np); idx >= 0 {
			bp := model.Pos{R: np.R + d[0], C: np.C + d[1]}
			if bp.R < 0 || bp.C < 0 || bp.R >= lv.Rows || bp.C >= lv.Cols || lv.Walls[bp] {
				return player, boxes, pushes, fmt.Errorf("%w: 推箱入墙 %q", model.ErrBadLevel, s)
			}
			if boxIndex(boxes, bp) >= 0 {
				return player, boxes, pushes, fmt.Errorf("%w: 推箱撞箱 %q", model.ErrBadLevel, s)
			}
			boxes[idx] = [2]int{bp.R, bp.C}
			pushes++
		}
		player = np
	}
	return player, boxes, pushes, nil
}

// NeighborCount 返回某格的可行方向数，用于统计窄道。
func NeighborCount(lv *model.Level, p model.Pos) int {
	return len(grid.Neighbors(lv, p))
}
