// Command boxcap 测量 8×8 墙布局的可解箱数区间。
//
// 实验判据（按关卡数）：每个 (布局, 目标数 g, 箱数 b) 组合生成 N 个
// 相互独立的随机关卡，每个关卡只求解一次，可解率 = 可解关卡数 / N。
// 不按尝试次数：同一关卡不重试，也不按步数/推动次数统计。
// 状态数超限的关卡记为 unknown，计入分母（视为不可解）并单独上报。
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"hash/fnv"
	"math/rand"
	"os"
	"time"

	"golevel/internal/deadlock"
	"golevel/internal/grid"
	"golevel/internal/model"
	"golevel/internal/search"
)

const size = 8

var fixedLayouts = []struct {
	name  string
	lines []string
}{
	{"L1-open", []string{
		"########",
		"#      #",
		"#      #",
		"#      #",
		"#      #",
		"#      #",
		"#      #",
		"########",
	}},
	{"L2-door2", []string{
		"########",
		"#   #  #",
		"#   #  #",
		"#      #",
		"#      #",
		"#   #  #",
		"#   #  #",
		"########",
	}},
	{"L3-door1", []string{
		"########",
		"#   #  #",
		"#   #  #",
		"#      #",
		"#   #  #",
		"#   #  #",
		"#   #  #",
		"########",
	}},
	{"L4-maze", []string{
		"########",
		"#    # #",
		"# ## # #",
		"# #  # #",
		"# # ## #",
		"# #    #",
		"# ## # #",
		"########",
	}},
}

func parseWalls(lines []string) map[model.Pos]bool {
	walls := map[model.Pos]bool{}
	for r, ln := range lines {
		for c := 0; c < len(ln); c++ {
			if ln[c] == '#' {
				walls[model.Pos{R: r, C: c}] = true
			}
		}
	}
	return walls
}

func floorCells(walls map[model.Pos]bool) []model.Pos {
	var out []model.Pos
	for r := 0; r < size; r++ {
		for c := 0; c < size; c++ {
			p := model.Pos{R: r, C: c}
			if !walls[p] {
				out = append(out, p)
			}
		}
	}
	return out
}

// components 给每个地板格标连通分量号（只把墙当障碍）。
func components(walls map[model.Pos]bool) (map[model.Pos]int, int) {
	comp := map[model.Pos]int{}
	id := 0
	for r := 0; r < size; r++ {
		for c := 0; c < size; c++ {
			p := model.Pos{R: r, C: c}
			if walls[p] {
				continue
			}
			if _, ok := comp[p]; ok {
				continue
			}
			queue := []model.Pos{p}
			comp[p] = id
			for len(queue) > 0 {
				cur := queue[0]
				queue = queue[1:]
				for _, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
					q := model.Pos{R: cur.R + d[0], C: cur.C + d[1]}
					if q.R < 0 || q.C < 0 || q.R >= size || q.C >= size || walls[q] {
						continue
					}
					if _, ok := comp[q]; ok {
						continue
					}
					comp[q] = id
					queue = append(queue, q)
				}
			}
			id++
		}
	}
	return comp, id
}

// checkNecessary 可解的必要条件：
//  1. 箱子数不超过目标数；
//  2. 每箱都有通路：每个箱子所在地板连通分量内至少有一个目标，
//     且不在目标上的箱子须与玩家同分量（否则永远推不到）。
func checkNecessary(lv *model.Level, comp map[model.Pos]int) (bool, string) {
	if len(lv.Boxes) > len(lv.Goals) {
		return false, "箱子数超过目标数"
	}
	goalComp := map[int]bool{}
	for g := range lv.Goals {
		goalComp[comp[g]] = true
	}
	pc := comp[lv.Player]
	for _, b := range lv.Boxes {
		if !goalComp[comp[b]] {
			return false, "箱子所在区域无目标"
		}
		if !lv.Goals[b] && comp[b] != pc {
			return false, "箱子不在玩家可达区域"
		}
	}
	return true, ""
}

type stuck struct {
	R      int    `json:"r"`
	C      int    `json:"c"`
	Reason string `json:"reason"`
}

// stuckBoxes 找出卡住的箱子：角落死锁、所在区域无目标、贴墙滑段无目标、冻结箱对。
func stuckBoxes(lv *model.Level, comp map[model.Pos]int) []stuck {
	goalComp := map[int]bool{}
	for g := range lv.Goals {
		goalComp[comp[g]] = true
	}
	seen := map[model.Pos]bool{}
	var out []stuck
	add := func(p model.Pos, reason string) {
		if seen[p] {
			return
		}
		seen[p] = true
		out = append(out, stuck{R: p.R, C: p.C, Reason: reason})
	}
	for _, b := range lv.Boxes {
		if deadlock.Corner(lv, b) {
			add(b, "角落死锁")
			continue
		}
		if !goalComp[comp[b]] {
			add(b, "所在区域无目标")
			continue
		}
		if !lv.Goals[b] && slideDead(lv, b) {
			add(b, "贴墙滑段无目标")
			continue
		}
	}
	for i := range lv.Boxes {
		for j := i + 1; j < len(lv.Boxes); j++ {
			a, b := lv.Boxes[i], lv.Boxes[j]
			if deadlock.Frozen(lv, a, b) {
				if !lv.Goals[a] {
					add(a, "冻结箱对")
				}
				if !lv.Goals[b] {
					add(b, "冻结箱对")
				}
			}
		}
	}
	return out
}

// wallAt 判断某格是否为墙或越界（边界视同墙）。
func wallAt(lv *model.Level, r, c int) bool {
	if r < 0 || c < 0 || r >= lv.Rows || c >= lv.Cols {
		return true
	}
	return lv.Walls[model.Pos{R: r, C: c}]
}

// slideDead 贴墙滑段死锁：箱子一侧贴墙，沿墙两个方向滑到头都遇不到
// 目标或墙面缺口，则箱子永远离不开这段墙沿。对四个方向各查一次。
func slideDead(lv *model.Level, p model.Pos) bool {
	for _, side := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		dr, dc := side[0], side[1]
		if !wallAt(lv, p.R+dr, p.C+dc) {
			continue
		}
		dead := true
		for _, step := range [2][2]int{{-dc, -dr}, {dc, dr}} {
			q := p
			for {
				nr, nc := q.R+step[0], q.C+step[1]
				if wallAt(lv, nr, nc) {
					break
				}
				q = model.Pos{R: nr, C: nc}
				if lv.Goals[q] || !wallAt(lv, q.R+dr, q.C+dc) {
					dead = false
					break
				}
			}
			if !dead {
				break
			}
		}
		if dead {
			return true
		}
	}
	return false
}

// genLevel 在给定墙布局上随机放 g 个目标、b 个箱子和玩家。
// 目标互不同格；箱子互不同格、可落在目标上；玩家不在箱子上。
func genLevel(rng *rand.Rand, walls map[model.Pos]bool, g, b int) *model.Level {
	floors := floorCells(walls)
	lv := &model.Level{Rows: size, Cols: size, Walls: walls, Goals: map[model.Pos]bool{}}
	gp := rng.Perm(len(floors))
	for i := 0; i < g; i++ {
		lv.Goals[floors[gp[i]]] = true
	}
	bp := rng.Perm(len(floors))
	boxSet := map[model.Pos]bool{}
	for i := 0; i < b; i++ {
		p := floors[bp[i]]
		lv.Boxes = append(lv.Boxes, p)
		boxSet[p] = true
	}
	pp := rng.Perm(len(floors))
	for _, i := range pp {
		if !boxSet[floors[i]] {
			lv.Player = floors[i]
			break
		}
	}
	return lv
}

// randomWalls 生成外墙封闭、内部以 pWall 概率布墙且地板连通的随机布局。
func randomWalls(rng *rand.Rand, pWall float64) map[model.Pos]bool {
	for tries := 0; tries < 500; tries++ {
		walls := map[model.Pos]bool{}
		for r := 0; r < size; r++ {
			for c := 0; c < size; c++ {
				if r == 0 || c == 0 || r == size-1 || c == size-1 || rng.Float64() < pWall {
					walls[model.Pos{R: r, C: c}] = true
				}
			}
		}
		if _, n := components(walls); n == 1 {
			return walls
		}
	}
	return nil
}

type example struct {
	Level string  `json:"level"`
	Stuck []stuck `json:"stuck"`
}

type cellOut struct {
	G          int       `json:"g"`
	B          int       `json:"b"`
	N          int       `json:"n"`
	Solved     int       `json:"solved"`
	Unsolvable int       `json:"unsolvable"`
	Unknown    int       `json:"unknown"`
	NecFail    int       `json:"necFail"`
	Rate       float64   `json:"rate"`
	Examples   []example `json:"examples,omitempty"`
}

type layoutOut struct {
	Name  string         `json:"name"`
	Cells []cellOut      `json:"cells"`
	BMax  map[string]int `json:"bmaxByGoal"`
}

func cellSeed(base int64, layout string, g, b int) int64 {
	h := fnv.New64a()
	fmt.Fprintf(h, "%d/%s/%d/%d", base, layout, g, b)
	return int64(h.Sum64())
}

func runCell(baseSeed int64, layoutName string, walls map[model.Pos]bool, randomLayout bool, pWall float64, g, b, n, maxStates, maxExamples int) cellOut {
	rng := rand.New(rand.NewSource(cellSeed(baseSeed, layoutName, g, b)))
	res := cellOut{G: g, B: b, N: n}
	for i := 0; i < n; i++ {
		w := walls
		if randomLayout {
			w = randomWalls(rng, pWall)
			if w == nil {
				i--
				continue
			}
		}
		lv := genLevel(rng, w, g, b)
		comp, _ := components(w)
		ok := false
		if necOK, _ := checkNecessary(lv, comp); !necOK {
			res.NecFail++
		} else if _, err := search.SolveLimit(lv, maxStates); err == nil {
			ok = true
		} else if errors.Is(err, search.ErrTooManyStates) {
			res.Unknown++
			continue
		}
		if ok {
			res.Solved++
			continue
		}
		res.Unsolvable++
		if len(res.Examples) < maxExamples {
			res.Examples = append(res.Examples, example{
				Level: grid.Format(lv),
				Stuck: stuckBoxes(lv, comp),
			})
		}
	}
	res.Rate = float64(res.Solved) / float64(res.N)
	return res
}

func main() {
	n := flag.Int("n", 200, "每个 (g,b) 组合生成的随机关卡数")
	seed := flag.Int64("seed", 20261129, "随机种子")
	gmax := flag.Int("gmax", 8, "最大目标数")
	maxStates := flag.Int("max-states", 100000, "单关求解状态数上限")
	pWall := flag.Float64("pwall", 0.2, "随机布局的内部墙概率")
	mode := flag.String("mode", "all", "all | layouts | random")
	out := flag.String("out", "artifacts/boxcap-results.json", "结果输出路径")
	flag.Parse()

	type job struct {
		name   string
		walls  map[model.Pos]bool
		random bool
	}
	var jobs []job
	if *mode != "random" {
		for _, fl := range fixedLayouts {
			w := parseWalls(fl.lines)
			if _, nc := components(w); nc != 1 {
				fmt.Fprintf(os.Stderr, "布局 %s 地板不连通（%d 个分量）\n", fl.name, nc)
				os.Exit(1)
			}
			jobs = append(jobs, job{name: fl.name, walls: w})
		}
	}
	if *mode != "layouts" {
		jobs = append(jobs, job{name: fmt.Sprintf("RANDOM-p%.2f", *pWall), random: true})
	}

	start := time.Now()
	var layouts []layoutOut
	for _, jb := range jobs {
		lo := layoutOut{Name: jb.name, BMax: map[string]int{}}
		for g := 1; g <= *gmax; g++ {
			bmax := 0
			for b := 1; b <= g; b++ {
				res := runCell(*seed, jb.name, jb.walls, jb.random, *pWall, g, b, *n, *maxStates, 3)
				lo.Cells = append(lo.Cells, res)
				if res.Rate > 0.5 {
					bmax = b
				}
				fmt.Printf("%s g=%d b=%d solved=%d/%d (%.2f) necFail=%d unknown=%d\n",
					jb.name, g, b, res.Solved, res.N, res.Rate, res.NecFail, res.Unknown)
			}
			lo.BMax[fmt.Sprint(g)] = bmax
		}
		layouts = append(layouts, lo)
		fmt.Printf("== %s 区间: %v\n", jb.name, lo.BMax)
	}

	doc := map[string]any{
		"criterion": "按关卡数：每个 (布局,g,b) 生成 N 个独立随机关卡，每关求解一次，可解率=可解关卡数/N；不按尝试次数，不重试",
		"params": map[string]any{
			"size": size, "n": *n, "seed": *seed, "gmax": *gmax,
			"maxStates": *maxStates, "pWall": *pWall,
		},
		"necessaryConditions": []string{
			"箱子数不超过目标数",
			"每箱都有通路：每箱所在地板连通分量内至少有一个目标，且不在目标上的箱子与玩家同分量",
		},
		"layouts": layouts,
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "marshal:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*out, data, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "write:", err)
		os.Exit(1)
	}
	fmt.Printf("完成，耗时 %s，结果写入 %s\n", time.Since(start).Round(time.Second), *out)
}
