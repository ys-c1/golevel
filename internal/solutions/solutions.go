// Package solutions 枚举一关的全部推动最优解。
//
// 与 search.Solve 不同，这里按推动次数（而非移动步数）分层，
// 并在最短路径 DAG 上枚举所有推动数等于最优值的解，
// 以便两两比较解之间的差异。
package solutions

import (
	"fmt"
	"sort"

	"golevel/internal/deadlock"
	"golevel/internal/model"
)

// Push 是一次推动：箱子从 (FromR,FromC) 移到 (ToR,ToC)。
// 箱子不可区分，起止坐标即推动步的规范表示。
type Push struct {
	FromR, FromC, ToR, ToC int
}

// node 是推动图中的状态：排序后的箱子集合加玩家可达连通块的代表格。
type node struct {
	boxes [][2]int
	root  int // 玩家可达连通块中编号最小的格子
}

var dirs = [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

func sortBoxes(b [][2]int) [][2]int {
	out := make([][2]int, len(b))
	copy(out, b)
	sort.Slice(out, func(i, j int) bool {
		if out[i][0] != out[j][0] {
			return out[i][0] < out[j][0]
		}
		return out[i][1] < out[j][1]
	})
	return out
}

func key(n node) string {
	buf := make([]byte, 0, 4+len(n.boxes)*2)
	buf = append(buf, byte(n.root), byte(n.root>>8))
	for _, b := range n.boxes {
		buf = append(buf, byte(b[0]), byte(b[1]))
	}
	return string(buf)
}

func occupied(boxes [][2]int, p [2]int) bool {
	for _, b := range boxes {
		if b == p {
			return true
		}
	}
	return false
}

func solved(lv *model.Level, boxes [][2]int) bool {
	for _, b := range boxes {
		if !lv.Goals[model.Pos{R: b[0], C: b[1]}] {
			return false
		}
	}
	return true
}

// reachable 返回从 (sr,sc) 出发不推箱可达的格子集合，以及其中编号最小的格子。
func reachable(lv *model.Level, boxes [][2]int, sr, sc int) ([]bool, int) {
	blocked := make([]bool, lv.Rows*lv.Cols)
	for p := range lv.Walls {
		blocked[p.R*lv.Cols+p.C] = true
	}
	for _, b := range boxes {
		blocked[b[0]*lv.Cols+b[1]] = true
	}
	start := sr*lv.Cols + sc
	seen := make([]bool, lv.Rows*lv.Cols)
	seen[start] = true
	root := start
	queue := []int{start}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur < root {
			root = cur
		}
		r, c := cur/lv.Cols, cur%lv.Cols
		for _, d := range dirs {
			nr, nc := r+d[0], c+d[1]
			if nr < 0 || nc < 0 || nr >= lv.Rows || nc >= lv.Cols {
				continue
			}
			ni := nr*lv.Cols + nc
			if blocked[ni] || seen[ni] {
				continue
			}
			seen[ni] = true
			queue = append(queue, ni)
		}
	}
	return seen, root
}

type child struct {
	n    node
	push Push
}

// expand 列出状态 n 的全部可行推动。
// 角落死锁的状态不可能通向解，剪枝不会丢掉任何真实解。
func expand(lv *model.Level, n node) []child {
	reach, _ := reachable(lv, n.boxes, n.root/lv.Cols, n.root%lv.Cols)
	var out []child
	for i, b := range n.boxes {
		for _, d := range dirs {
			behind := [2]int{b[0] - d[0], b[1] - d[1]}
			target := [2]int{b[0] + d[0], b[1] + d[1]}
			if behind[0] < 0 || behind[1] < 0 || behind[0] >= lv.Rows || behind[1] >= lv.Cols {
				continue
			}
			if !reach[behind[0]*lv.Cols+behind[1]] {
				continue
			}
			if target[0] < 0 || target[1] < 0 || target[0] >= lv.Rows || target[1] >= lv.Cols {
				continue
			}
			if lv.Walls[model.Pos{R: target[0], C: target[1]}] {
				continue
			}
			if occupied(n.boxes, target) {
				continue
			}
			nb := make([][2]int, len(n.boxes))
			copy(nb, n.boxes)
			nb[i] = target
			nb = sortBoxes(nb)
			if deadlock.CountCorner(lv, nb) > 0 {
				continue
			}
			// 推动后玩家站在箱子原来的格子上。
			_, root := reachable(lv, nb, b[0], b[1])
			out = append(out, child{
				n:    node{boxes: nb, root: root},
				push: Push{FromR: b[0], FromC: b[1], ToR: target[0], ToC: target[1]},
			})
		}
	}
	return out
}

// Enumerate 返回最优推动数 L 与全部推动数为 L 的解（推动步序列）。
// 解数超过 maxSols 时截断并置 truncated。无解时返回错误。
func Enumerate(lv *model.Level, maxSols int) (L int, sols [][]Push, truncated bool, err error) {
	start := node{boxes: sortBoxes(nil)}
	start.boxes = make([][2]int, len(lv.Boxes))
	for i, b := range lv.Boxes {
		start.boxes[i] = [2]int{b.R, b.C}
	}
	start.boxes = sortBoxes(start.boxes)
	if deadlock.CountCorner(lv, start.boxes) > 0 {
		return 0, nil, false, fmt.Errorf("%w: 初始即角落死锁", model.ErrNoSolution)
	}
	_, start.root = reachable(lv, start.boxes, lv.Player.R, lv.Player.C)

	// 按推动数 BFS 分层，记录每个状态的深度，得到最短路径 DAG。
	depth := map[string]int{key(start): 0}
	layer := []node{start}
	L = -1
	for d := 0; L < 0; d++ {
		for _, n := range layer {
			if solved(lv, n.boxes) {
				L = d
				break
			}
		}
		if L >= 0 {
			break
		}
		var next []node
		for _, n := range layer {
			for _, ch := range expand(lv, n) {
				k := key(ch.n)
				if _, ok := depth[k]; ok {
					continue
				}
				depth[k] = d + 1
				next = append(next, ch.n)
			}
		}
		if len(next) == 0 {
			return 0, nil, false, fmt.Errorf("%w: 搜索耗尽", model.ErrNoSolution)
		}
		layer = next
	}

	// 在最短路径 DAG 上 DFS，枚举所有长度为 L 且终点已解的推动序列。
	// 推动序列确定唯一的箱子状态链，故不同路径对应不同序列。
	path := make([]Push, 0, L)
	var dfs func(n node, d int)
	dfs = func(n node, d int) {
		if truncated {
			return
		}
		if d == L {
			if solved(lv, n.boxes) {
				cp := make([]Push, L)
				copy(cp, path)
				sols = append(sols, cp)
				if len(sols) >= maxSols {
					truncated = true
				}
			}
			return
		}
		for _, ch := range expand(lv, n) {
			if depth[key(ch.n)] != d+1 {
				continue
			}
			path = append(path, ch.push)
			dfs(ch.n, d+1)
			path = path[:len(path)-1]
			if truncated {
				return
			}
		}
	}
	dfs(start, 0)
	return L, sols, truncated, nil
}
