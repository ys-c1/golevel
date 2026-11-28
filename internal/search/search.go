// Package search 用 0-1 BFS 找推动次数最少的解。
//
// 走位代价为 0、推动代价为 1，因此首次取出的终态即推动数最优。
// Result.Path 记录推动序列，每项形如 "箱序号:方向"，箱序号为
// 初始关卡中箱子（按行列排序后）的下标，方向取 u/d/l/r。
package search

import (
	"container/list"
	"fmt"
	"sort"
	"strconv"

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
	key    string
}

type parent struct {
	prev  string
	token string // 推动边为 "箱序号:方向"，走位边为空串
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
	return SolveCap(lv, 0)
}

// SolveCap 与 Solve 相同，但 maxStates > 0 时限制展开的状态数，
// 超过即报错，供批量实验防止个别关卡耗尽内存。
func SolveCap(lv *model.Level, maxStates int) (Result, error) {
	start := make([][2]int, len(lv.Boxes))
	for i, b := range lv.Boxes {
		start[i] = [2]int{b.R, b.C}
	}
	if deadlock.CountCorner(lv, start) > 0 {
		return Result{}, fmt.Errorf("%w: 初始即角落死锁", model.ErrNoSolution)
	}
	startKey := key(lv.Player, start)
	dist := map[string]int{startKey: 0}
	par := map[string]parent{}
	dq := list.New()
	dq.PushBack(node{player: lv.Player, boxes: start, key: startKey})
	dirs := []struct {
		d  [2]int
		ch string
	}{
		{[2]int{-1, 0}, "u"},
		{[2]int{1, 0}, "d"},
		{[2]int{0, -1}, "l"},
		{[2]int{0, 1}, "r"},
	}
	for dq.Len() > 0 {
		front := dq.Front()
		dq.Remove(front)
		cur := front.Value.(node)
		if d, ok := dist[cur.key]; ok && cur.pushes > d {
			continue
		}
		if solved(lv, cur.boxes) {
			return Result{Pushes: cur.pushes, Moves: cur.moves, Path: tracePath(par, startKey, cur.key)}, nil
		}
		for _, dir := range dirs {
			np := model.Pos{R: cur.player.R + dir.d[0], C: cur.player.C + dir.d[1]}
			if np.R < 0 || np.C < 0 || np.R >= lv.Rows || np.C >= lv.Cols || lv.Walls[np] {
				continue
			}
			boxes := make([][2]int, len(cur.boxes))
			copy(boxes, cur.boxes)
			pushes := cur.pushes
			token := ""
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
				token = strconv.Itoa(idx) + ":" + dir.ch
				if deadlock.CountCorner(lv, boxes) > 0 {
					continue
				}
			}
			k := key(np, boxes)
			if d, ok := dist[k]; ok && d <= pushes {
				continue
			}
			dist[k] = pushes
			par[k] = parent{prev: cur.key, token: token}
			if maxStates > 0 && len(dist) > maxStates {
				return Result{}, fmt.Errorf("%w: 状态数超过上限 %d", model.ErrNoSolution, maxStates)
			}
			n := node{player: np, boxes: boxes, pushes: pushes, moves: cur.moves + 1, key: k}
			if token == "" {
				dq.PushFront(n)
			} else {
				dq.PushBack(n)
			}
		}
	}
	return Result{}, fmt.Errorf("%w: 搜索耗尽", model.ErrNoSolution)
}

// tracePath 沿父指针从终态回溯，只保留推动边，返回从初始到终态的推动序列。
func tracePath(par map[string]parent, start, end string) []string {
	rev := []string{}
	for k := end; k != start; {
		p, ok := par[k]
		if !ok {
			break
		}
		if p.token != "" {
			rev = append(rev, p.token)
		}
		k = p.prev
	}
	path := make([]string, len(rev))
	for i, tok := range rev {
		path[len(rev)-1-i] = tok
	}
	return path
}

// NeighborCount 返回某格的可行方向数，用于统计窄道。
func NeighborCount(lv *model.Level, p model.Pos) int {
	return len(grid.Neighbors(lv, p))
}
