// Package fastsolve 是实验专用的可解性判定器。
//
// 与生产代码 internal/search 的区别仅在工程实现而非语义：
//   - 玩家位置按“当前箱子布局下的可达连通块”归并，状态数从
//     (箱子布局 × 玩家格) 压到 (箱子布局 × 连通块)；
//   - 角落死锁与冻结箱（deadlock.Frozen）剪枝，二者只删除真死锁状态；
//   - 紧凑状态键，避免每节点排序与字符串扩容。
//
// 判定结论与 search.Solve 等价，实验另用独立 Python 实现逐格交叉验证。
package fastsolve

import (
	"sort"

	"golevel/internal/deadlock"
	"golevel/internal/model"
)

var dirs = [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

type fnode struct {
	rep    model.Pos // 玩家可达连通块的代表格（行列最小）
	boxes  [][2]int
	pushes int
}

// Solvable 判定从给定关卡（含玩家起点）是否可解，返回 (可解, 最少推动数)。
func Solvable(lv *model.Level) (bool, int) {
	start := make([][2]int, len(lv.Boxes))
	for i, b := range lv.Boxes {
		start[i] = [2]int{b.R, b.C}
	}
	if deadlock.CountCorner(lv, start) > 0 || frozenDead(lv, start) {
		return false, -1
	}
	comp := playerComponent(lv, lv.Player, start)
	if len(comp) == 0 {
		return false, -1
	}
	root := fnode{rep: rep(comp), boxes: start}
	seen := map[string]bool{stateKey(root.rep, start): true}
	frontier := []fnode{root}
	for len(frontier) > 0 {
		cur := frontier[0]
		frontier = frontier[1:]
		if allOnGoal(lv, cur.boxes) {
			return true, cur.pushes
		}
		// 当前布局下玩家可达的全部格子；箱子视为障碍。
		reach := playerComponent(lv, cur.rep, cur.boxes)
		boxAt := map[[2]int]bool{}
		for _, b := range cur.boxes {
			boxAt[b] = true
		}
		// 从每个可达格枚举合法推动；推动后以箱子原格为种子重新归并。
		for p := range reach {
			for _, d := range dirs {
				np := [2]int{p.R + d[0], p.C + d[1]}
				if !boxAt[np] {
					continue
				}
				ahead := [2]int{np[0] + d[0], np[1] + d[1]}
				aq := model.Pos{R: ahead[0], C: ahead[1]}
				if ahead[0] < 0 || ahead[1] < 0 || ahead[0] >= lv.Rows || ahead[1] >= lv.Cols ||
					lv.Walls[aq] || boxAt[ahead] {
					continue
				}
				nboxes := make([][2]int, len(cur.boxes))
				copy(nboxes, cur.boxes)
				for i, b := range nboxes {
					if b == np {
						nboxes[i] = ahead
						break
					}
				}
				sort.Slice(nboxes, func(i, j int) bool {
					if nboxes[i][0] != nboxes[j][0] {
						return nboxes[i][0] < nboxes[j][0]
					}
					return nboxes[i][1] < nboxes[j][1]
				})
				if deadlock.CountCorner(lv, nboxes) > 0 || frozenDead(lv, nboxes) {
					continue
				}
				ncomp := playerComponent(lv, model.Pos{R: np[0], C: np[1]}, nboxes)
				nrep := rep(ncomp)
				k := stateKey(nrep, nboxes)
				if seen[k] {
					continue
				}
				seen[k] = true
				frontier = append(frontier, fnode{rep: nrep, boxes: nboxes, pushes: cur.pushes + 1})
			}
		}
	}
	return false, -1
}

// playerComponent 返回从 seed 出发、箱子视为障碍的可达格集合。
func playerComponent(lv *model.Level, seed model.Pos, boxes [][2]int) map[model.Pos]bool {
	boxAt := map[model.Pos]bool{}
	for _, b := range boxes {
		boxAt[model.Pos{R: b[0], C: b[1]}] = true
	}
	seen := map[model.Pos]bool{seed: true}
	queue := []model.Pos{seed}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, d := range dirs {
			nb := model.Pos{R: cur.R + d[0], C: cur.C + d[1]}
			if nb.R < 0 || nb.C < 0 || nb.R >= lv.Rows || nb.C >= lv.Cols ||
				lv.Walls[nb] || boxAt[nb] || seen[nb] {
				continue
			}
			seen[nb] = true
			queue = append(queue, nb)
		}
	}
	return seen
}

func rep(comp map[model.Pos]bool) model.Pos {
	var best model.Pos
	first := true
	for p := range comp {
		if first || p.R < best.R || (p.R == best.R && p.C < best.C) {
			best, first = p, false
		}
	}
	return best
}

func allOnGoal(lv *model.Level, boxes [][2]int) bool {
	for _, b := range boxes {
		if !lv.Goals[model.Pos{R: b[0], C: b[1]}] {
			return false
		}
	}
	return true
}

// frozenDead 检查当前布局是否存在冻结箱对（两箱贴墙夹住且都不在目标上）。
func frozenDead(lv *model.Level, boxes [][2]int) bool {
	for i := range boxes {
		for j := i + 1; j < len(boxes); j++ {
			a := model.Pos{R: boxes[i][0], C: boxes[i][1]}
			b := model.Pos{R: boxes[j][0], C: boxes[j][1]}
			if deadlock.Frozen(lv, a, b) {
				return true
			}
		}
	}
	return false
}

func stateKey(p model.Pos, boxes [][2]int) string {
	buf := make([]byte, 0, 2+len(boxes)*2)
	buf = append(buf, byte(p.R), byte(p.C))
	for _, b := range boxes {
		buf = append(buf, byte(b[0]), byte(b[1]))
	}
	return string(buf)
}
