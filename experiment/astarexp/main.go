// 实验台：在与 internal/search 相同的状态图（四邻域、每步移动代价 1、
// 角落死锁剪枝）上跑 A*，对比两种启发式的展开次数。
// 不修改仓库原有代码，只通过 module 内部路径复用 grid 解析器。
package main

import (
	"container/heap"
	"fmt"
	"math"
	"sort"

	"golevel/internal/deadlock"
	"golevel/internal/grid"
	"golevel/internal/model"
)

type heurKind int

const (
	hManhattan heurKind = iota
	hEuclidean
	hSquared // 真正不一致的对照：平方欧氏
)

type state struct {
	player model.Pos
	boxes  [][2]int
}

func stateKey(p model.Pos, boxes [][2]int) string {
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

type entry struct {
	key string
	st  state
	g   int
	f   float64
	pi  int // heap index
}

type pq []*entry

func (q pq) Len() int { return len(q) }
func (q pq) Less(i, j int) bool {
	if q[i].f != q[j].f {
		return q[i].f < q[j].f
	}
	return q[i].g < q[j].g // f 相同时先展开 g 大者更贴近常见实现，这里取 g 小，确定性即可
}
func (q pq) Swap(i, j int)      { q[i], q[j] = q[j], q[i]; q[i].pi, q[j].pi = i, j }
func (q *pq) Push(x any)        { e := x.(*entry); e.pi = len(*q); *q = append(*q, e) }
func (q *pq) Pop() any          { old := *q; n := len(old); e := old[n-1]; *q = old[:n-1]; return e }

type stats struct {
	goalG      int
	pops       int // 出队总次数
	expansions int // 首次展开（closed 中没有）的次数
	reexpands  int // 重复展开（出队时已在 closed 中）的次数
	inserts    int // 入队次数
	turns      int // 解路径移动方向变化次数（拐角数）
}

var dirs = []struct {
	d  [2]int
	ch byte
}{
	{[2]int{-1, 0}, 'u'},
	{[2]int{1, 0}, 'd'},
	{[2]int{0, -1}, 'l'},
	{[2]int{0, 1}, 'r'},
}

func boxIndex(boxes [][2]int, p model.Pos) int {
	for i, b := range boxes {
		if b[0] == p.R && b[1] == p.C {
			return i
		}
	}
	return -1
}

func isSolved(lv *model.Level, boxes [][2]int) bool {
	for _, b := range boxes {
		if !lv.Goals[model.Pos{R: b[0], C: b[1]}] {
			return false
		}
	}
	return true
}

func neighbors(lv *model.Level, cur state) []state {
	out := make([]state, 0, 4)
	for _, dir := range dirs {
		np := model.Pos{R: cur.player.R + dir.d[0], C: cur.player.C + dir.d[1]}
		if np.R < 0 || np.C < 0 || np.R >= lv.Rows || np.C >= lv.Cols || lv.Walls[np] {
			continue
		}
		boxes := make([][2]int, len(cur.boxes))
		copy(boxes, cur.boxes)
		if idx := boxIndex(boxes, np); idx >= 0 {
			bp := model.Pos{R: np.R + dir.d[0], C: np.C + dir.d[1]}
			if bp.R < 0 || bp.C < 0 || bp.R >= lv.Rows || bp.C >= lv.Cols || lv.Walls[bp] {
				continue
			}
			if boxIndex(boxes, bp) >= 0 {
				continue
			}
			boxes[idx] = [2]int{bp.R, bp.C}
		}
		if deadlock.CountCorner(lv, boxes) > 0 {
			continue
		}
		out = append(out, state{player: np, boxes: boxes})
	}
	return out
}

// h = Σ_箱子 min_目标 d(箱, 目标)，d 由 kind 决定。
func heuristic(lv *model.Level, boxes [][2]int, kind heurKind) float64 {
	goals := make([]model.Pos, 0, len(lv.Goals))
	for g := range lv.Goals {
		goals = append(goals, g)
	}
	var h float64
	for _, b := range boxes {
		best := math.Inf(1)
		for _, g := range goals {
			dr, dc := float64(b[0]-g.R), float64(b[1]-g.C)
			var d float64
			switch kind {
			case hManhattan:
				d = math.Abs(dr) + math.Abs(dc)
			case hEuclidean:
				d = math.Hypot(dr, dc)
			case hSquared:
				d = dr*dr + dc*dc
			}
			if d < best {
				best = d
			}
		}
		h += best
	}
	return h
}

func astar(lv *model.Level, kind heurKind) (stats, error) {
	var st stats
	start := state{player: lv.Player, boxes: make([][2]int, len(lv.Boxes))}
	for i, b := range lv.Boxes {
		start.boxes[i] = [2]int{b.R, b.C}
	}
	sk := stateKey(start.player, start.boxes)
	gScore := map[string]int{sk: 0}
	parent := map[string]struct {
		from string
		dir  byte
	}{}
	closed := map[string]bool{}
	q := &pq{{key: sk, st: start, g: 0, f: heuristic(lv, start.boxes, kind)}}
	heap.Init(q)

	var goalKey string
	for q.Len() > 0 {
		cur := heap.Pop(q).(*entry)
		st.pops++
		if closed[cur.key] {
			st.reexpands++
			continue // 标准 A*：一致启发式下永不发生
		}
		closed[cur.key] = true
		st.expansions++
		if isSolved(lv, cur.st.boxes) {
			goalKey = cur.key
			st.goalG = cur.g
			break
		}
		for _, nb := range neighbors(lv, cur.st) {
			nk := stateKey(nb.player, nb.boxes)
			ng := cur.g + 1
			if old, ok := gScore[nk]; ok && ng >= old {
				continue
			}
			gScore[nk] = ng
			parent[nk] = struct {
				from string
				dir  byte
			}{cur.key, lastDir(cur.st, nb)}
			heap.Push(q, &entry{
				key: nk,
				st:  nb,
				g:   ng,
				f:   float64(ng) + heuristic(lv, nb.boxes, kind),
			})
			st.inserts++
		}
	}
	if goalKey == "" {
		return st, fmt.Errorf("搜索耗尽")
	}
	// 回溯路径，数拐角
	var path []byte
	for k := goalKey; k != sk; {
		p := parent[k]
		path = append(path, p.dir)
		k = p.from
	}
	for i := 1; i < len(path); i++ {
		if path[i] != path[i-1] {
			st.turns++
		}
	}
	return st, nil
}

func lastDir(a, b state) byte {
	for _, dir := range dirs {
		if a.player.R+dir.d[0] == b.player.R && a.player.C+dir.d[1] == b.player.C {
			return dir.ch
		}
	}
	return 0
}

// BFS 基线，核对 A* 找到的 g 是否为真实最短移动距离。
func bfs(lv *model.Level) int {
	start := state{player: lv.Player, boxes: make([][2]int, len(lv.Boxes))}
	for i, b := range lv.Boxes {
		start.boxes[i] = [2]int{b.R, b.C}
	}
	seen := map[string]bool{stateKey(start.player, start.boxes): true}
	frontier := []state{start}
	dist := map[string]int{stateKey(start.player, start.boxes): 0}
	for len(frontier) > 0 {
		cur := frontier[0]
		frontier = frontier[1:]
		ck := stateKey(cur.player, cur.boxes)
		if isSolved(lv, cur.boxes) {
			return dist[ck]
		}
		for _, nb := range neighbors(lv, cur) {
			nk := stateKey(nb.player, nb.boxes)
			if seen[nk] {
				continue
			}
			seen[nk] = true
			dist[nk] = dist[ck] + 1
			frontier = append(frontier, nb)
		}
	}
	return -1
}

func main() {
	levels := map[string]string{
		// 目标列与墙之间留一列，目标格本身不落在房间四角；箱与目标同行，直行即可。
		"L1-3箱-直行": "##########\n#        #\n# $    . #\n# $    . #\n# $    . #\n# @      #\n#        #\n##########\n",
		// 目标沿对角线错开，箱子需要绕行，路径上产生拐角。
		"L2-3箱-拐角": "###########\n#         #\n# $       #\n# $     . #\n# $    .  #\n# @   .   #\n#         #\n#         #\n###########\n",
		"L3-4箱-直行": "########\n#      #\n# $  . #\n# $  . #\n# $  . #\n# $  . #\n# @    #\n########\n",
		"L4-4箱-拐角": "#########\n#       #\n# $   . #\n# $  .  #\n# $ .   #\n# $     #\n# @ .   #\n#       #\n#########\n",
	}
	names := []string{"L1-3箱-直行", "L2-3箱-拐角", "L3-4箱-直行", "L4-4箱-拐角"}
	kinds := []struct {
		k heurKind
		n string
	}{
		{hManhattan, "Manhattan"},
		{hEuclidean, "Euclidean"},
		{hSquared, "平方欧氏(对照)"},
	}
	fmt.Printf("%-12s | %-14s | %5s | %8s | %8s | %8s | %7s | %5s\n",
		"关卡", "启发式", "BFS距离", "目标g", "首次展开", "重复展开", "入队", "拐角")
	for _, name := range names {
		lv, err := grid.Parse(levels[name])
		if err != nil {
			panic(err)
		}
		base := bfs(lv)
		for _, kd := range kinds {
			st, err := astar(lv, kd.k)
			if err != nil {
				fmt.Printf("%-12s | %-14s | ERROR %v\n", name, kd.n, err)
				continue
			}
			opt := "OK"
			if st.goalG != base {
				opt = fmt.Sprintf("非最优!BFS=%d", base)
			}
			fmt.Printf("%-12s | %-14s | %5d | %8d | %8d | %8d | %7d | %5d  %s\n",
				name, kd.n, base, st.goalG, st.expansions, st.reexpands, st.inserts, st.turns, opt)
		}
		fmt.Println("-----------+----------------+-------+----------+----------+----------+---------+------")
	}
}
