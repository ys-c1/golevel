// Package levelgen 生成随机关卡，可选生成左右自镜像的关卡，供实验分组使用。
package levelgen

import (
	"math/rand"
	"strings"
)

// Random 生成 rows x cols 的随机关卡文本，含 nBoxes 个箱子与目标。
// symmetric 为真时墙与目标关于竖直中轴镜像对称（此时 cols 必须为奇数，
// 奇数个箱子时允许一个目标落在中轴上）。返回的是未验证可解性的文本，
// 调用方负责解析与筛选。
func Random(rng *rand.Rand, rows, cols, nBoxes int, symmetric bool) string {
	if symmetric && cols%2 == 0 {
		panic("对称关卡要求奇数列")
	}
	g := make([][]byte, rows)
	for r := range g {
		g[r] = make([]byte, cols)
		for c := range g[r] {
			g[r][c] = ' '
		}
	}
	for c := 0; c < cols; c++ {
		g[0][c], g[rows-1][c] = '#', '#'
	}
	for r := 0; r < rows; r++ {
		g[r][0], g[r][cols-1] = '#', '#'
	}
	// 内部随机墙，密度约 1/8；对称关卡成对放置。
	for r := 1; r < rows-1; r++ {
		half := cols - 2
		if symmetric {
			half = cols / 2
		}
		for c := 1; c <= half; c++ {
			if rng.Intn(8) == 0 {
				g[r][c] = '#'
				if symmetric {
					g[r][cols-1-c] = '#'
				}
			}
		}
	}
	floor := func() [][2]int {
		var cells [][2]int
		for r := 1; r < rows-1; r++ {
			for c := 1; c < cols-1; c++ {
				if g[r][c] == ' ' {
					cells = append(cells, [2]int{r, c})
				}
			}
		}
		return cells
	}
	// 放目标：对称关卡按镜像对放，奇数个时一个落中轴。
	placed := 0
	for placed < nBoxes {
		cells := floor()
		if len(cells) == 0 {
			break
		}
		p := cells[rng.Intn(len(cells))]
		if !symmetric {
			g[p[0]][p[1]] = '.'
			placed++
			continue
		}
		if placed+2 <= nBoxes {
			q := [2]int{p[0], cols - 1 - p[1]}
			if q == p || g[q[0]][q[1]] != ' ' {
				continue // 成对放置不能落中轴或已有目标的格
			}
			g[p[0]][p[1]] = '.'
			g[q[0]][q[1]] = '.'
			placed += 2
		} else {
			// 剩余一个，必须放在中轴上。
			axis := [2]int{p[0], cols / 2}
			if g[axis[0]][axis[1]] != ' ' {
				continue
			}
			g[axis[0]][axis[1]] = '.'
			placed++
		}
	}
	// 放箱子与玩家。
	for i := 0; i < nBoxes; i++ {
		cells := floor()
		if len(cells) == 0 {
			break
		}
		p := cells[rng.Intn(len(cells))]
		g[p[0]][p[1]] = '$'
	}
	cells := floor()
	if len(cells) > 0 {
		p := cells[rng.Intn(len(cells))]
		g[p[0]][p[1]] = '@'
	}
	var sb strings.Builder
	for _, row := range g {
		sb.Write(row)
		sb.WriteByte('\n')
	}
	return sb.String()
}
