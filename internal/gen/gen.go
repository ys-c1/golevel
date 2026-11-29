// Package gen 生成随机关卡，供可逆性统计实验使用。
package gen

import (
	"math/rand"

	"golevel/internal/model"
)

// Random 用逆推法生成 rows×cols（含外墙）的随机关卡：
// 先把箱子摆在目标上，再随机"拉箱"（推动的逆操作）打乱，
// 因此生成的关卡必定可解，统计可逆比例时不会被无解关卡稀释。
// 内墙以 wallProb 概率独立散布；目标不放在角落格——
// 角落格上的目标会让最后一推必然不可逆，属于平凡情形，
// 与死锁关卡一样应在统计前排除。多次尝试失败返回 false。
func Random(rng *rand.Rand, rows, cols, boxes int, wallProb float64) (string, bool) {
	need := 1 + 2*boxes
	for try := 0; try < 500; try++ {
		walls := make(map[model.Pos]bool)
		var floors []model.Pos
		for r := 0; r < rows; r++ {
			for c := 0; c < cols; c++ {
				p := model.Pos{R: r, C: c}
				if r == 0 || c == 0 || r == rows-1 || c == cols-1 || rng.Float64() < wallProb {
					walls[p] = true
				} else {
					floors = append(floors, p)
				}
			}
		}
		if len(floors) < need {
			continue
		}
		// 目标候选格：非角落的地板格。
		var goalCells []model.Pos
		for _, p := range floors {
			if !cornerCell(walls, p, rows, cols) {
				goalCells = append(goalCells, p)
			}
		}
		if len(goalCells) < boxes {
			continue
		}
		var goals []model.Pos
		for _, i := range rng.Perm(len(goalCells)) {
			if len(goals) == boxes {
				break
			}
			goals = append(goals, goalCells[i])
		}
		// 初始：箱子全在目标上，玩家随机站在空格。
		boxAt := map[model.Pos]bool{}
		boxList := make([]model.Pos, len(goals))
		copy(boxList, goals)
		for _, b := range boxList {
			boxAt[b] = true
		}
		var free []model.Pos
		for _, p := range floors {
			if !boxAt[p] {
				free = append(free, p)
			}
		}
		if len(free) == 0 {
			continue
		}
		player := free[rng.Intn(len(free))]
		// 随机拉箱打乱；拉是推的逆：玩家贴箱站定，退一步，箱子跟到玩家原处。
		pulls := 50 + 10*boxes
		for step := 0; step < pulls; step++ {
			reach := reachable(walls, boxAt, player, rows, cols)
			type pull struct {
				box model.Pos
				d   model.Pos
			}
			var opts []pull
			for _, b := range boxList {
				for _, d := range [4]model.Pos{{R: -1}, {R: 1}, {C: -1}, {C: 1}} {
					stand := model.Pos{R: b.R - d.R, C: b.C - d.C}
					land := model.Pos{R: b.R - 2*d.R, C: b.C - 2*d.C}
					if reach[stand] && openCell(walls, boxAt, land, rows, cols) {
						opts = append(opts, pull{box: b, d: d})
					}
				}
			}
			if len(opts) == 0 {
				break
			}
			pl := opts[rng.Intn(len(opts))]
			delete(boxAt, pl.box)
			nb := model.Pos{R: pl.box.R - pl.d.R, C: pl.box.C - pl.d.C}
			boxAt[nb] = true
			for i, b := range boxList {
				if b == pl.box {
					boxList[i] = nb
				}
			}
			player = model.Pos{R: pl.box.R - 2*pl.d.R, C: pl.box.C - 2*pl.d.C}
		}
		goalSet := map[model.Pos]bool{}
		for _, g := range goals {
			goalSet[g] = true
		}
		grid := make([][]byte, rows)
		for r := 0; r < rows; r++ {
			grid[r] = make([]byte, cols)
			for c := 0; c < cols; c++ {
				p := model.Pos{R: r, C: c}
				switch {
				case walls[p]:
					grid[r][c] = '#'
				case goalSet[p]:
					grid[r][c] = '.'
				default:
					grid[r][c] = ' '
				}
			}
		}
		for _, b := range boxList {
			if goalSet[b] {
				grid[b.R][b.C] = '*'
			} else {
				grid[b.R][b.C] = '$'
			}
		}
		if goalSet[player] {
			grid[player.R][player.C] = '+'
		} else {
			grid[player.R][player.C] = '@'
		}
		text := ""
		for _, row := range grid {
			text += string(row) + "\n"
		}
		return text, true
	}
	return "", false
}

// reachable 洪水填充玩家不推箱能走到的格子。
func reachable(walls, boxAt map[model.Pos]bool, start model.Pos, rows, cols int) map[model.Pos]bool {
	seen := map[model.Pos]bool{start: true}
	queue := []model.Pos{start}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, d := range [4]model.Pos{{R: -1}, {R: 1}, {C: -1}, {C: 1}} {
			q := model.Pos{R: p.R + d.R, C: p.C + d.C}
			if seen[q] || !openCell(walls, boxAt, q, rows, cols) {
				continue
			}
			seen[q] = true
			queue = append(queue, q)
		}
	}
	return seen
}

// openCell 报告格子是否界内、非墙、无箱。
func openCell(walls, boxAt map[model.Pos]bool, p model.Pos, rows, cols int) bool {
	if p.R < 0 || p.C < 0 || p.R >= rows || p.C >= cols {
		return false
	}
	return !walls[p] && !boxAt[p]
}

// cornerCell 判断格子是否处于角落：两个相邻正交方向都是墙或界外。
func cornerCell(walls map[model.Pos]bool, p model.Pos, rows, cols int) bool {
	blocked := func(r, c int) bool {
		if r < 0 || c < 0 || r >= rows || c >= cols {
			return true
		}
		return walls[model.Pos{R: r, C: c}]
	}
	up := blocked(p.R-1, p.C)
	down := blocked(p.R+1, p.C)
	left := blocked(p.R, p.C-1)
	right := blocked(p.R, p.C+1)
	return (up && left) || (up && right) || (down && left) || (down && right)
}
