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
	parent *node
	last   string // 到达本节点的推动方向，用于重构路径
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

var pushDirs = []struct {
	d  [2]int
	ch string
}{
	{[2]int{-1, 0}, "u"},
	{[2]int{1, 0}, "d"},
	{[2]int{0, -1}, "l"},
	{[2]int{0, 1}, "r"},
}

// reachable 返回当前箱子配置下玩家从 start 出发不推动箱子能走到的所有格子，
// 并附带从 start 到各格的最少步数。
func reachable(lv *model.Level, start model.Pos, boxes [][2]int) map[model.Pos]int {
	dist := map[model.Pos]int{start: 0}
	queue := []model.Pos{start}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, dir := range pushDirs {
			np := model.Pos{R: p.R + dir.d[0], C: p.C + dir.d[1]}
			if np.R < 0 || np.C < 0 || np.R >= lv.Rows || np.C >= lv.Cols || lv.Walls[np] {
				continue
			}
			if boxIndex(boxes, np) >= 0 {
				continue
			}
			if _, ok := dist[np]; ok {
				continue
			}
			dist[np] = dist[p] + 1
			queue = append(queue, np)
		}
	}
	return dist
}

// Solve 返回最少推动次数的解，无解时返回错误。
// BFS 的每条边是一次推动：层内先用 flood-fill 求玩家可达格，再枚举推动，
// 因此节点严格按推动次数出队；同层转移附带的最少走路步数一并累计。
func Solve(lv *model.Level) (Result, error) {
	start := make([][2]int, len(lv.Boxes))
	for i, b := range lv.Boxes {
		start[i] = [2]int{b.R, b.C}
	}
	if deadlock.CountCorner(lv, start) > 0 {
		return Result{}, fmt.Errorf("%w: 初始即角落死锁", model.ErrNoSolution)
	}
	root := &node{player: lv.Player, boxes: start}
	seen := map[string]bool{key(lv.Player, start): true}
	frontier := []*node{root}
	for len(frontier) > 0 {
		cur := frontier[0]
		frontier = frontier[1:]
		if solved(lv, cur.boxes) {
			res := Result{Pushes: cur.pushes, Moves: cur.moves}
			for n := cur; n.parent != nil; n = n.parent {
				res.Path = append(res.Path, n.last)
			}
			for i, j := 0, len(res.Path)-1; i < j; i, j = i+1, j-1 {
				res.Path[i], res.Path[j] = res.Path[j], res.Path[i]
			}
			return res, nil
		}
		reach := reachable(lv, cur.player, cur.boxes)
		// 枚举：玩家走到与箱子相邻的格，把箱子沿同方向推一格。
		for stand, walk := range reach {
			for _, dir := range pushDirs {
				boxPos := model.Pos{R: stand.R + dir.d[0], C: stand.C + dir.d[1]}
				idx := boxIndex(cur.boxes, boxPos)
				if idx < 0 {
					continue
				}
				dest := model.Pos{R: boxPos.R + dir.d[0], C: boxPos.C + dir.d[1]}
				if dest.R < 0 || dest.C < 0 || dest.R >= lv.Rows || dest.C >= lv.Cols || lv.Walls[dest] {
					continue
				}
				if boxIndex(cur.boxes, dest) >= 0 {
					continue
				}
				boxes := make([][2]int, len(cur.boxes))
				copy(boxes, cur.boxes)
				boxes[idx] = [2]int{dest.R, dest.C}
				if deadlock.CountCorner(lv, boxes) > 0 {
					continue
				}
				k := key(boxPos, boxes)
				if seen[k] {
					continue
				}
				seen[k] = true
				frontier = append(frontier, &node{
					player: boxPos,
					boxes:  boxes,
					pushes: cur.pushes + 1,
					moves:  cur.moves + walk + 1,
					parent: cur,
					last:   dir.ch,
				})
			}
		}
	}
	return Result{}, fmt.Errorf("%w: 搜索耗尽", model.ErrNoSolution)
}

// NeighborCount 返回某格的可行方向数，用于统计窄道。
func NeighborCount(lv *model.Level, p model.Pos) int {
	return len(grid.Neighbors(lv, p))
}
