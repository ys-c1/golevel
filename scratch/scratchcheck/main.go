// 临时验证程序：对比现有 move-BFS 与独立实现的 push 最优 BFS。
package main

import (
	"fmt"
	"math/rand"
	"sort"

	"golevel/api"
	"golevel/internal/deadlock"
	"golevel/internal/model"
)

// 随机生成房间：outer×outer 外墙，内部放 nWalls 面内墙，k 个箱子/目标/玩家。
func gen(rng *rand.Rand, outer, nWalls, k int) string {
	interior := outer - 2
	cells := make([]model.Pos, 0, interior*interior)
	for r := 1; r < outer-1; r++ {
		for c := 1; c < outer-1; c++ {
			cells = append(cells, model.Pos{R: r, C: c})
		}
	}
	shuffle := func() {
		rng.Shuffle(len(cells), func(i, j int) { cells[i], cells[j] = cells[j], cells[i] })
	}
	shuffle()
	walls := map[model.Pos]bool{}
	for _, p := range cells[:nWalls] {
		walls[p] = true
	}
	free := cells[nWalls:]
	shuffle()
	if len(free) < 2*k+1 {
		return ""
	}
	boxes := free[:k]
	goals := free[k : 2*k]
	player := free[2*k]
	grid := make([][]byte, outer)
	for r := range grid {
		grid[r] = make([]byte, outer)
		for c := range grid[r] {
			grid[r][c] = ' '
		}
	}
	for r := 0; r < outer; r++ {
		grid[r][0] = '#'
		grid[r][outer-1] = '#'
		grid[0][r] = '#'
		grid[outer-1][r] = '#'
	}
	for p := range walls {
		grid[p.R][p.C] = '#'
	}
	for _, p := range goals {
		grid[p.R][p.C] = '.'
	}
	for _, p := range boxes {
		if grid[p.R][p.C] == '.' {
			grid[p.R][p.C] = '*'
		} else {
			grid[p.R][p.C] = '$'
		}
	}
	grid[player.R][player.C] = '@'
	var out string
	for _, row := range grid {
		out += string(row) + "\n"
	}
	return out
}

func pkey(p model.Pos, boxes [][2]int) string {
	sorted := make([][2]int, len(boxes))
	copy(sorted, boxes)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i][0] != sorted[j][0] {
			return sorted[i][0] < sorted[j][0]
		}
		return sorted[i][1] < sorted[j][1]
	})
	buf := make([]byte, 0, 4+len(sorted)*4)
	buf = append(buf, byte(p.R), byte(p.C), 0)
	for _, b := range sorted {
		buf = append(buf, byte(b[0]), byte(b[1]))
	}
	return string(buf)
}

type pnode struct {
	player model.Pos
	boxes  [][2]int
	pushes int
}

// pushOptimal：在 (玩家位置, 箱子配置) 状态空间上对推动边做 BFS。
// 先求可达玩家格（零推动边），再从每个可达格枚举推动边，保证 pushes 严格逐层。
func pushOptimal(lv *model.Level) (int, bool) {
	start := make([][2]int, len(lv.Boxes))
	for i, b := range lv.Boxes {
		start[i] = [2]int{b.R, b.C}
	}
	if deadlock.CountCorner(lv, start) > 0 {
		return 0, false
	}
	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	isBox := func(boxes [][2]int, r, c int) int {
		for i, b := range boxes {
			if b[0] == r && b[1] == c {
				return i
			}
		}
		return -1
	}
	solved := func(boxes [][2]int) bool {
		for _, b := range boxes {
			if !lv.Goals[model.Pos{R: b[0], C: b[1]}] {
				return false
			}
		}
		return true
	}
	blocked := func(r, c int) bool {
		if r < 0 || c < 0 || r >= lv.Rows || c >= lv.Cols {
			return true
		}
		return lv.Walls[model.Pos{R: r, C: c}]
	}
	root := pnode{player: lv.Player, boxes: start}
	seen := map[string]bool{pkey(root.player, root.boxes): true}
	frontier := []pnode{root}
	for len(frontier) > 0 {
		cur := frontier[0]
		frontier = frontier[1:]
		if solved(cur.boxes) {
			return cur.pushes, true
		}
		// 玩家可达格（不推箱）。
		reach := map[model.Pos]bool{cur.player: true}
		queue := []model.Pos{cur.player}
		for len(queue) > 0 {
			p := queue[0]
			queue = queue[1:]
			for _, d := range dirs {
				np := model.Pos{R: p.R + d[0], C: p.C + d[1]}
				if blocked(np.R, np.C) || isBox(cur.boxes, np.R, np.C) >= 0 || reach[np] {
					continue
				}
				reach[np] = true
				queue = append(queue, np)
			}
		}
		// 从每个可达格枚举推动。
		for p := range reach {
			for _, d := range dirs {
				np := model.Pos{R: p.R + d[0], C: p.C + d[1]}
				idx := isBox(cur.boxes, np.R, np.C)
				if idx < 0 {
					continue
				}
				bp := model.Pos{R: np.R + d[0], C: np.C + d[1]}
				if blocked(bp.R, bp.C) || isBox(cur.boxes, bp.R, bp.C) >= 0 {
					continue
				}
				nb := make([][2]int, len(cur.boxes))
				copy(nb, cur.boxes)
				nb[idx] = [2]int{bp.R, bp.C}
				if deadlock.CountCorner(lv, nb) > 0 {
					continue
				}
				k := pkey(np, nb)
				if seen[k] {
					continue
				}
				seen[k] = true
				frontier = append(frontier, pnode{player: np, boxes: nb, pushes: cur.pushes + 1})
			}
		}
	}
	return 0, false
}

func main() {
	rng := rand.New(rand.NewSource(20261129))
	mismatch := 0
	solvedN := 0
	var firstDiff string
	var oldP, newP int
	for k := 2; k <= 3; k++ {
		for i := 0; i < 400; i++ {
			text := gen(rng, 8, 3, k)
			lv, err := api.Parse(text)
			if err != nil {
				continue
			}
			res, err := api.Solve(lv, api.DefaultOptions())
			opt, ok := pushOptimal(lv)
			if err != nil {
				if ok {
					fmt.Println("旧求解器报无解但独立求解器可解，异常")
				}
				continue
			}
			if !ok {
				fmt.Println("旧求解器可解但独立求解器报无解，异常")
				continue
			}
			solvedN++
			if res.Pushes != opt {
				mismatch++
				if firstDiff == "" {
					firstDiff = text
					oldP, newP = res.Pushes, opt
				}
			}
		}
	}
	fmt.Printf("可解关卡=%d 推动次数不一致=%d\n", solvedN, mismatch)
	if firstDiff != "" {
		fmt.Printf("首个差异关卡（旧=%d 最优=%d）:\n%s\n", oldP, newP, firstDiff)
	}
}
