// 受控拐角实验：单箱走廊，最优解的移动方向变化次数（拐角数）是强制的。
// 对 k=0（直廊）和 k=1（一个拐角）分别跑两种启发式，看重复展开次数。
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
	buf := make([]byte, 0, 12)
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
	pi  int
}
type pq []*entry

func (q pq) Len() int      { return len(q) }
func (q pq) Less(i, j int) bool {
	if q[i].f != q[j].f {
		return q[i].f < q[j].f
	}
	return q[i].g < q[j].g
}
func (q pq) Swap(i, j int) { q[i], q[j] = q[j], q[i]; q[i].pi, q[j].pi = i, j }
func (q *pq) Push(x any)   { e := x.(*entry); e.pi = len(*q); *q = append(*q, e) }
func (q *pq) Pop() any     { old := *q; n := len(old); e := old[n-1]; *q = old[:n-1]; return e }

var dirs = [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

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
	for _, d := range dirs {
		np := model.Pos{R: cur.player.R + d[0], C: cur.player.C + d[1]}
		if np.R < 0 || np.C < 0 || np.R >= lv.Rows || np.C >= lv.Cols || lv.Walls[np] {
			continue
		}
		boxes := make([][2]int, len(cur.boxes))
		copy(boxes, cur.boxes)
		if idx := boxIndex(boxes, np); idx >= 0 {
			bp := model.Pos{R: np.R + d[0], C: np.C + d[1]}
			if bp.R < 0 || bp.C < 0 || bp.R >= lv.Rows || bp.C >= lv.Cols || lv.Walls[bp] || boxIndex(boxes, bp) >= 0 {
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

func h(lv *model.Level, boxes [][2]int, euclid bool) float64 {
	var total float64
	for _, b := range boxes {
		best := math.Inf(1)
		for g := range lv.Goals {
			dr, dc := float64(b[0]-g.R), float64(b[1]-g.C)
			var d float64
			if euclid {
				d = math.Hypot(dr, dc)
			} else {
				d = math.Abs(dr) + math.Abs(dc)
			}
			if d < best {
				best = d
			}
		}
		total += best
	}
	return total
}

func run(lv *model.Level, euclid bool) (g, exp, reexp, turns int) {
	start := state{player: lv.Player, boxes: make([][2]int, len(lv.Boxes))}
	for i, b := range lv.Boxes {
		start.boxes[i] = [2]int{b.R, b.C}
	}
	sk := stateKey(start.player, start.boxes)
	gScore := map[string]int{sk: 0}
	parent := map[string]string{}
	dirTo := map[string][2]int{}
	closed := map[string]bool{}
	q := &pq{{key: sk, st: start, f: h(lv, start.boxes, euclid)}}
	heap.Init(q)
	var goal string
	for q.Len() > 0 {
		cur := heap.Pop(q).(*entry)
		if closed[cur.key] {
			reexp++
			continue
		}
		closed[cur.key] = true
		exp++
		if isSolved(lv, cur.st.boxes) {
			goal = cur.key
			g = cur.g
			break
		}
		for _, nb := range neighbors(lv, cur.st) {
			nk := stateKey(nb.player, nb.boxes)
			ng := cur.g + 1
			if old, ok := gScore[nk]; ok && ng >= old {
				continue
			}
			gScore[nk] = ng
			parent[nk] = cur.key
			dirTo[nk] = [2]int{nb.player.R - cur.st.player.R, nb.player.C - cur.st.player.C}
			heap.Push(q, &entry{key: nk, st: nb, g: ng, f: float64(ng) + h(lv, nb.boxes, euclid)})
		}
	}
	var path [][2]int
	for k := goal; k != sk; k = parent[k] {
		path = append(path, dirTo[k])
	}
	for i := 1; i < len(path); i++ {
		if path[i] != path[i-1] {
			turns++
		}
	}
	return
}

func main() {
	corridors := map[string]string{
		"k=0 直廊": "#######\n#     #\n# @$. #\n#     #\n#######\n",
		"k=1 拐角": "#######\n#    .#\n#     #\n# @$  #\n#     #\n#######\n",
	}
	fmt.Printf("%-10s | %-9s | %4s | %6s | %8s | %5s\n", "走廊", "启发式", "g", "首次展开", "重复展开", "拐角")
	for name, text := range corridors {
		lv, err := grid.Parse(text)
		if err != nil {
			panic(err)
		}
		for _, euclid := range []bool{false, true} {
			label := "Manhattan"
			if euclid {
				label = "Euclidean"
			}
			g, exp, reexp, turns := run(lv, euclid)
			fmt.Printf("%-10s | %-9s | %4d | %6d | %8d | %5d\n", name, label, g, exp, reexp, turns)
		}
	}
}
