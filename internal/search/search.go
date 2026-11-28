// Package search 用广度优先找最少推动次数的解。
package search

import (
	"fmt"
	"hash/fnv"
	"runtime"

	"golevel/internal/deadlock"
	"golevel/internal/grid"
	"golevel/internal/mirror"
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

// IndexStats 是去重索引的统计量。
type IndexStats struct {
	States     int   // 进入索引的（规范化后）状态数
	Collisions int   // 哈希冲突次数：不同规范键得到同一哈希
	HeapBytes  int64 // 搜索期间堆分配的增量（实测）
	Truncated  bool  // 达到状态上限而中止
}

// Solve 返回最少推动次数的解，无解时返回错误。
func Solve(lv *model.Level) (Result, error) {
	res, _, err := SolveIndexed(lv, false, 0)
	return res, err
}

// SolveIndexed 同 Solve，但可选择按镜像等价类去重，并返回索引统计。
//
// useMirror 为真且关卡自镜像时，索引键取 canon(s) = min(key(s), key(sigma s))，
// 即对每个状态做一次规范化再哈希（FNV-64a）。maxStates > 0 时限制入索引的
// 状态数，超限即中止并在统计里标记 Truncated。
func SolveIndexed(lv *model.Level, useMirror bool, maxStates int) (Result, IndexStats, error) {
	var st IndexStats
	self := useMirror && mirror.SelfMirror(lv)
	start := make([][2]int, len(lv.Boxes))
	for i, b := range lv.Boxes {
		start[i] = [2]int{b.R, b.C}
	}
	if deadlock.CountCorner(lv, start) > 0 {
		return Result{}, st, fmt.Errorf("%w: 初始即角落死锁", model.ErrNoSolution)
	}
	runtime.GC()
	runtime.ReadMemStats(&heapBase)

	frontier := []node{{player: lv.Player, boxes: start}}
	seen := map[string]struct{}{}
	hashes := map[uint64]string{}
	index := func(k string) bool {
		h := fnv.New64a()
		h.Write([]byte(k))
		sum := h.Sum64()
		if prev, ok := hashes[sum]; ok && prev != k {
			st.Collisions++
		} else if !ok {
			hashes[sum] = k
		}
		if _, ok := seen[k]; ok {
			return false
		}
		seen[k] = struct{}{}
		st.States++
		return true
	}
	index(mirror.Canon(lv, self, lv.Player, start))
	dirs := []struct {
		d  [2]int
		ch string
	}{
		{[2]int{-1, 0}, "u"},
		{[2]int{1, 0}, "d"},
		{[2]int{0, -1}, "l"},
		{[2]int{0, 1}, "r"},
	}
	finish := func() {
		runtime.GC()
		var m1 runtime.MemStats
		runtime.ReadMemStats(&m1)
		st.HeapBytes = int64(m1.HeapAlloc) - int64(heapBase.HeapAlloc)
		runtime.KeepAlive(seen)
		runtime.KeepAlive(hashes)
	}
	for len(frontier) > 0 {
		cur := frontier[0]
		frontier = frontier[1:]
		if solved(lv, cur.boxes) {
			finish()
			return Result{Pushes: cur.pushes, Moves: cur.moves}, st, nil
		}
		if maxStates > 0 && st.States >= maxStates {
			st.Truncated = true
			finish()
			return Result{}, st, fmt.Errorf("%w: 达到状态上限 %d", model.ErrNoSolution, maxStates)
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
			if !index(mirror.Canon(lv, self, np, boxes)) {
				continue
			}
			frontier = append(frontier, node{player: np, boxes: boxes, pushes: pushes, moves: cur.moves + 1})
		}
	}
	finish()
	return Result{}, st, fmt.Errorf("%w: 搜索耗尽", model.ErrNoSolution)
}

var heapBase runtime.MemStats

// NeighborCount 返回某格的可行方向数，用于统计窄道。
func NeighborCount(lv *model.Level, p model.Pos) int {
	return len(grid.Neighbors(lv, p))
}
