// memprobe 是内存测量探针，不属于生产代码。
// 它在同一状态图上分别跑前向（推箱）与后向（拉箱）分层 BFS，
// 逐层统计新增节点、原始转移数与堆占用，供深度/内存方案取数。
package main

import (
	"sort"

	"golevel/internal/deadlock"
	"golevel/internal/model"
)

type fstate struct {
	player model.Pos
	boxes  [][2]int
}

// stateKey 与 internal/search 的 key 同构：玩家两字节 + 每箱两字节。
func stateKey(s fstate) string {
	sorted := make([][2]int, len(s.boxes))
	copy(sorted, s.boxes)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i][0] != sorted[j][0] {
			return sorted[i][0] < sorted[j][0]
		}
		return sorted[i][1] < sorted[j][1]
	})
	buf := make([]byte, 0, 3+len(sorted)*2)
	buf = append(buf, byte(s.player.R), byte(s.player.C), 0)
	for _, b := range sorted {
		buf = append(buf, byte(b[0]), byte(b[1]))
	}
	return string(buf)
}

func decodeKey(lv *model.Level, k string) fstate {
	s := fstate{player: model.Pos{R: int(k[0]), C: int(k[1])}}
	for i := 3; i+1 < len(k); i += 2 {
		s.boxes = append(s.boxes, [2]int{int(k[i]), int(k[i+1])})
	}
	return s
}

func boxAt(boxes [][2]int, p model.Pos) int {
	for i, b := range boxes {
		if b[0] == p.R && b[1] == p.C {
			return i
		}
	}
	return -1
}

var dirs = [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

func inFloor(lv *model.Level, p model.Pos) bool {
	return p.R >= 0 && p.C >= 0 && p.R < lv.Rows && p.C < lv.Cols && !lv.Walls[p]
}

// forwardSucc 生成前向后继：四邻域走步，遇箱则推，沿用角落死锁剪枝。
func forwardSucc(lv *model.Level, s fstate) []fstate {
	out := make([]fstate, 0, 4)
	for _, d := range dirs {
		np := model.Pos{R: s.player.R + d[0], C: s.player.C + d[1]}
		if !inFloor(lv, np) {
			continue
		}
		boxes := make([][2]int, len(s.boxes))
		copy(boxes, s.boxes)
		if idx := boxAt(boxes, np); idx >= 0 {
			bp := model.Pos{R: np.R + d[0], C: np.C + d[1]}
			if !inFloor(lv, bp) || boxAt(boxes, bp) >= 0 {
				continue
			}
			boxes[idx] = [2]int{bp.R, bp.C}
		}
		if deadlock.CountCorner(lv, boxes) > 0 {
			continue
		}
		out = append(out, fstate{player: np, boxes: boxes})
	}
	return out
}

// backwardSucc 生成后向前驱，即前向动作的精确逆动作。
// 两类：普通走步的逆仍是走步；推箱的逆是拉箱——
// 玩家从 q 退到 q-d，位于 q+d 的箱子被拉回 q。
func backwardSucc(lv *model.Level, s fstate) []fstate {
	out := make([]fstate, 0, 4)
	for _, d := range dirs {
		// 逆走步：玩家去相邻空格。
		np := model.Pos{R: s.player.R + d[0], C: s.player.C + d[1]}
		if inFloor(lv, np) && boxAt(s.boxes, np) < 0 {
			out = append(out, fstate{player: np, boxes: s.boxes})
		}
		// 逆推（拉箱）：q+d 有箱，q-d 是玩家退路且无箱无墙。
		bp := model.Pos{R: s.player.R + d[0], C: s.player.C + d[1]}
		idx := boxAt(s.boxes, bp)
		if idx < 0 {
			continue
		}
		back := model.Pos{R: s.player.R - d[0], C: s.player.C - d[1]}
		if !inFloor(lv, back) || boxAt(s.boxes, back) >= 0 {
			continue
		}
		boxes := make([][2]int, len(s.boxes))
		copy(boxes, s.boxes)
		boxes[idx] = [2]int{s.player.R, s.player.C} // 箱子拉到玩家原位
		if deadlock.CountCorner(lv, boxes) > 0 {
			continue
		}
		out = append(out, fstate{player: back, boxes: boxes})
	}
	return out
}

// layerStat 是一层 BFS 结束后的统计。
type layerStat struct {
	Depth       int // 层号，根为 0
	CumNodes    int // 截至本层的去重节点总数
	RawTrans    int // 本层扩展产生的原始转移数
	NewNodes    int // 本层新接受的去重节点数
	HeapBytes   int // 本层结束后的堆占用（GC 后）
}

type bfsReport struct {
	Dir    string
	Keys   map[string]struct{} // 最终去重集合，供汇合校验
	Layers []layerStat
}

type succFunc func(lv *model.Level, s fstate) []fstate

// layeredBFS 从根集合出发做分层 BFS，maxDepth 为最大层号。
// roots 为第 0 层；每扩一层记录一次统计。
func layeredBFS(lv *model.Level, dir string, roots []fstate, maxDepth int, succ succFunc) bfsReport {
	seen := make(map[string]struct{})
	frontier := make([]string, 0, len(roots))
	for _, r := range roots {
		k := stateKey(r)
		if _, ok := seen[k]; !ok {
			seen[k] = struct{}{}
			frontier = append(frontier, k)
		}
	}
	rep := bfsReport{Dir: dir, Keys: seen}
	rep.Layers = append(rep.Layers, layerStat{Depth: 0, CumNodes: len(seen), HeapBytes: heapLive()})
	for d := 0; d < maxDepth; d++ {
		raw, accepted := 0, 0
		next := make([]string, 0, len(frontier)*2)
		for _, k := range frontier {
			for _, ns := range succ(lv, decodeKey(lv, k)) {
				raw++
				nk := stateKey(ns)
				if _, ok := seen[nk]; ok {
					continue
				}
				seen[nk] = struct{}{}
				next = append(next, nk)
				accepted++
			}
		}
		frontier = next
		rep.Layers = append(rep.Layers, layerStat{
			Depth:     d + 1,
			CumNodes: len(seen),
			RawTrans: raw,
			NewNodes: accepted,
			HeapBytes: heapLive(),
		})
		if len(frontier) == 0 {
			break
		}
	}
	return rep
}

// depthBFS 返回 key -> 首次出现层号。
func depthBFS(lv *model.Level, roots []fstate, maxDepth int, succ succFunc) map[string]int {
	seen := make(map[string]int)
	frontier := make([]string, 0, len(roots))
	for _, r := range roots {
		k := stateKey(r)
		if _, ok := seen[k]; !ok {
			seen[k] = 0
			frontier = append(frontier, k)
		}
	}
	for d := 0; d < maxDepth; d++ {
		next := make([]string, 0)
		for _, k := range frontier {
			for _, ns := range succ(lv, decodeKey(lv, k)) {
				nk := stateKey(ns)
				if _, ok := seen[nk]; ok {
					continue
				}
				seen[nk] = d + 1
				next = append(next, nk)
			}
		}
		frontier = next
		if len(frontier) == 0 {
			break
		}
	}
	return seen
}

// meet 跑双向 BFS，返回使前向层号+后向层号最小的汇合键与层号和。
func meet(lv *model.Level, maxDepth int) (bestSum int, fDepth, bDepth int, hit bool) {
	f := depthBFS(lv, []fstate{{player: lv.Player, boxes: posBoxes(lv.Boxes)}}, maxDepth, forwardSucc)
	b := depthBFS(lv, backwardRoots(lv), maxDepth, backwardSucc)
	bestSum = -1
	for k, df := range f {
		db, ok := b[k]
		if !ok {
			continue
		}
		if bestSum < 0 || df+db < bestSum {
			bestSum, fDepth, bDepth, hit = df+db, df, db, true
		}
	}
	return
}

func posBoxes(in []model.Pos) [][2]int {
	out := make([][2]int, len(in))
	for i, p := range in {
		out[i] = [2]int{p.R, p.C}
	}
	return out
}

// backwardRoots 以后向目标构型（箱子全在目标位）为根，
// 玩家可取任意非墙格，因为走步 BFS 会覆盖全部玩家位置。
func backwardRoots(lv *model.Level) []fstate {
	boxes := make([][2]int, 0, len(lv.Goals))
	for g := range lv.Goals {
		boxes = append(boxes, [2]int{g.R, g.C})
	}
	sort.Slice(boxes, func(i, j int) bool {
		if boxes[i][0] != boxes[j][0] {
			return boxes[i][0] < boxes[j][0]
		}
		return boxes[i][1] < boxes[j][1]
	})
	roots := make([]fstate, 0)
	for r := 0; r < lv.Rows; r++ {
		for c := 0; c < lv.Cols; c++ {
			p := model.Pos{R: r, C: c}
			if !inFloor(lv, p) || boxAt(boxes, p) >= 0 {
				continue
			}
			roots = append(roots, fstate{player: p, boxes: boxes})
		}
	}
	return roots
}
