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
	Path   []string // 逐步移动方向，取值为 u/d/l/r
}

// Push 记录一次推动：箱子从 From 沿 Dir 推到 To。
type Push struct {
	Dir  string
	From model.Pos
	To   model.Pos
}

// dirs 是四个移动方向及其标记。
var dirs = []struct {
	d  [2]int
	ch string
}{
	{[2]int{-1, 0}, "u"},
	{[2]int{1, 0}, "d"},
	{[2]int{0, -1}, "l"},
	{[2]int{0, 1}, "r"},
}

// dirOf 把方向标记还原成位移。
func dirOf(ch string) [2]int {
	for _, d := range dirs {
		if d.ch == ch {
			return d.d
		}
	}
	return [2]int{0, 0}
}

type node struct {
	player model.Pos
	boxes  [][2]int
	pushes int
	moves  int
	parent int // 在节点池中的父下标，根为 -1
	move   string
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

// pathOf 沿父指针还原从起点到 nodes[i] 的移动序列。
func pathOf(nodes []node, i int) []string {
	var rev []string
	for i >= 0 {
		if nodes[i].move != "" {
			rev = append(rev, nodes[i].move)
		}
		i = nodes[i].parent
	}
	for l, r := 0, len(rev)-1; l < r; l, r = l+1, r-1 {
		rev[l], rev[r] = rev[r], rev[l]
	}
	return rev
}

// pushFilter 在推动发生时决定是否接受这次推动，入参为推动前的状态；nil 表示全部接受。
type pushFilter func(lv *model.Level, boxes [][2]int, player model.Pos, dir [2]int) bool

// solve 是 BFS 主体，filter 可用来禁止某些推动（如不可逆推动）。
func solve(lv *model.Level, filter pushFilter) (Result, error) {
	start := make([][2]int, len(lv.Boxes))
	for i, b := range lv.Boxes {
		start[i] = [2]int{b.R, b.C}
	}
	if deadlock.CountCorner(lv, start) > 0 {
		return Result{}, fmt.Errorf("%w: 初始即角落死锁", model.ErrNoSolution)
	}
	nodes := []node{{player: lv.Player, boxes: start, parent: -1}}
	frontier := []int{0}
	seen := map[string]bool{key(lv.Player, start): true}
	for len(frontier) > 0 {
		ci := frontier[0]
		frontier = frontier[1:]
		cur := nodes[ci]
		if solved(lv, cur.boxes) {
			return Result{Pushes: cur.pushes, Moves: cur.moves, Path: pathOf(nodes, ci)}, nil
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
				if filter != nil && !filter(lv, cur.boxes, cur.player, dir.d) {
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
			nodes = append(nodes, node{player: np, boxes: boxes, pushes: pushes, moves: cur.moves + 1, parent: ci, move: dir.ch})
			frontier = append(frontier, len(nodes)-1)
		}
	}
	return Result{}, fmt.Errorf("%w: 搜索耗尽", model.ErrNoSolution)
}

// Solve 返回最少推动次数的解，无解时返回错误。
func Solve(lv *model.Level) (Result, error) {
	return solve(lv, nil)
}

// Replay 按移动方向序列回放，返回依次发生的推动。
func Replay(lv *model.Level, moves []string) []Push {
	boxes := make([][2]int, len(lv.Boxes))
	for i, b := range lv.Boxes {
		boxes[i] = [2]int{b.R, b.C}
	}
	player := lv.Player
	var out []Push
	for _, m := range moves {
		d := dirOf(m)
		np := model.Pos{R: player.R + d[0], C: player.C + d[1]}
		if idx := boxIndex(boxes, np); idx >= 0 {
			to := model.Pos{R: np.R + d[0], C: np.C + d[1]}
			out = append(out, Push{Dir: m, From: np, To: to})
			boxes[idx] = [2]int{to.R, to.C}
		}
		player = np
	}
	return out
}

// NeighborCount 返回某格的可行方向数，用于统计窄道。
func NeighborCount(lv *model.Level, p model.Pos) int {
	return len(grid.Neighbors(lv, p))
}
