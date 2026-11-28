// 在四关完整可达状态图上逐边核验一致性不等式 h(u) <= h(v) + c(u,v)，c=1。
package main

import (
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
	buf := make([]byte, 0, 4+len(sorted)*8)
	buf = append(buf, byte(p.R), byte(p.C), 0)
	for _, b := range sorted {
		buf = append(buf, byte(b[0]), byte(b[1]))
	}
	return string(buf)
}

var dirs = [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

func boxIndex(boxes [][2]int, p model.Pos) int {
	for i, b := range boxes {
		if b[0] == p.R && b[1] == p.C {
			return i
		}
	}
	return -1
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

func goalList(lv *model.Level) []model.Pos {
	gs := make([]model.Pos, 0, len(lv.Goals))
	for g := range lv.Goals {
		gs = append(gs, g)
	}
	return gs
}

func hval(lv *model.Level, boxes [][2]int, goals []model.Pos, kind int) float64 {
	var total float64
	for _, b := range boxes {
		best := math.Inf(1)
		for _, g := range goals {
			dr, dc := float64(b[0]-g.R), float64(b[1]-g.C)
			var d float64
			switch kind {
			case 0: // Manhattan
				d = math.Abs(dr) + math.Abs(dc)
			case 1: // Euclidean
				d = math.Hypot(dr, dc)
			case 2: // 平方欧氏（对照）
				d = dr*dr + dc*dc
			}
			if d < best {
				best = d
			}
		}
		total += best
	}
	return total
}

func check(lv *model.Level, name string) {
	start := state{player: lv.Player, boxes: make([][2]int, len(lv.Boxes))}
	for i, b := range lv.Boxes {
		start.boxes[i] = [2]int{b.R, b.C}
	}
	goals := goalList(lv)
	seen := map[string]state{stateKey(start.player, start.boxes): start}
	frontier := []state{start}
	edges := 0
	vio := [3]int{}
	worst := [3]float64{}
	var firstVio [3]string
	for len(frontier) > 0 {
		cur := frontier[0]
		frontier = frontier[1:]
		hu := [3]float64{
			hval(lv, cur.boxes, goals, 0),
			hval(lv, cur.boxes, goals, 1),
			hval(lv, cur.boxes, goals, 2),
		}
		for _, nb := range neighbors(lv, cur) {
			edges++
			for k := 0; k < 3; k++ {
				hv := hval(lv, nb.boxes, goals, k)
				if d := hu[k] - hv; d > worst[k] {
					worst[k] = d
				}
				if hu[k] > hv+1.0+1e-12 {
					vio[k]++
					if firstVio[k] == "" {
						firstVio[k] = fmt.Sprintf("h(u)=%.3f -> h(v)=%.3f (超出%.3f)", hu[k], hv, hu[k]-hv-1)
					}
				}
			}
			nk := stateKey(nb.player, nb.boxes)
			if _, ok := seen[nk]; !ok {
				seen[nk] = nb
				frontier = append(frontier, nb)
			}
		}
	}
	labels := [3]string{"Manhattan", "Euclidean", "平方欧氏"}
	fmt.Printf("%-12s 可达状态=%-7d 边=%-8d\n", name, len(seen), edges)
	for k := 0; k < 3; k++ {
		extra := ""
		if firstVio[k] != "" {
			extra = " 例: " + firstVio[k]
		}
		fmt.Printf("               %-9s 违例边=%-7d max(h(u)-h(v))=%.4f%s\n", labels[k], vio[k], worst[k], extra)
	}
}

func main() {
	levels := map[string]string{
		"L1-3箱-直行": "##########\n#        #\n# $    . #\n# $    . #\n# $    . #\n# @      #\n#        #\n##########\n",
		"L2-3箱-拐角": "###########\n#         #\n# $       #\n# $     . #\n# $    .  #\n# @   .   #\n#         #\n#         #\n###########\n",
		"L3-4箱-直行": "########\n#      #\n# $  . #\n# $  . #\n# $  . #\n# $  . #\n# @    #\n########\n",
		"L4-4箱-拐角": "#########\n#       #\n# $   . #\n# $  .  #\n# $ .   #\n# $     #\n# @ .   #\n#       #\n#########\n",
	}
	// L1/L3 的完整可达图规模适中；L2/L4 由 A* 实验（重新展开计数）覆盖。
	for _, n := range []string{"L1-3箱-直行", "L3-4箱-直行"} {
		lv, err := grid.Parse(levels[n])
		if err != nil {
			panic(err)
		}
		check(lv, n)
	}
}
