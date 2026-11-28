package bound

import (
	"math/rand"
	"sort"

	"golevel/internal/model"
)

// 通道宽度档位。
const (
	WidthMixed = 0 // 2 格与 3 格逐列混合
	Width2     = 2
	Width3     = 3
)

// GenOptions 是通道关卡生成参数，零值字段取默认。
type GenOptions struct {
	Mode   int // Width2、Width3 或 WidthMixed
	MinLen int // 通道长度下限，默认 8
	MaxLen int // 通道长度上限，默认 12
	Boxes  int // 箱子数，默认 3
	Pulls  int // 反向拉箱次数，默认 40
}

func (o GenOptions) withDefaults() GenOptions {
	if o.MinLen <= 0 {
		o.MinLen = 8
	}
	if o.MaxLen < o.MinLen {
		o.MaxLen = o.MinLen + 4
	}
	if o.Boxes <= 0 {
		o.Boxes = 3
	}
	if o.Pulls <= 0 {
		o.Pulls = 40
	}
	return o
}

// GenCorridor 生成一个保证可解的直通道关卡：通道宽由 Mode 决定，
// 混合档逐列取 2 或 3 格。先在目标上摆好箱子，再做若干次随机
// 反向拉箱（拉的逆操作即合法的推），因此逆序回放必可解。
func GenCorridor(rng *rand.Rand, opt GenOptions) *model.Level {
	opt = opt.withDefaults()
	length := opt.MinLen + rng.Intn(opt.MaxLen-opt.MinLen+1)
	height := make([]int, length)
	maxH := 0
	for c := range height {
		switch opt.Mode {
		case Width2:
			height[c] = 2
		case Width3:
			height[c] = 3
		default:
			height[c] = Width2 + rng.Intn(2)
		}
		if height[c] > maxH {
			maxH = height[c]
		}
	}
	rows, cols := maxH+2, length+2
	lv := &model.Level{Rows: rows, Cols: cols, Walls: map[model.Pos]bool{}, Goals: map[model.Pos]bool{}}
	floor := []model.Pos{}
	for c := 1; c <= length; c++ {
		for r := 1; r <= maxH; r++ {
			p := model.Pos{R: r, C: c}
			if r <= height[c-1] {
				floor = append(floor, p)
			} else {
				lv.Walls[p] = true
			}
		}
	}
	for r := 0; r < rows; r++ {
		lv.Walls[model.Pos{R: r, C: 0}] = true
		lv.Walls[model.Pos{R: r, C: cols - 1}] = true
	}
	for c := 0; c < cols; c++ {
		lv.Walls[model.Pos{R: 0, C: c}] = true
		lv.Walls[model.Pos{R: rows - 1, C: c}] = true
	}
	perm := rng.Perm(len(floor))
	for i := 0; i < opt.Boxes && i < len(floor); i++ {
		lv.Goals[floor[perm[i]]] = true
	}
	boxes := map[model.Pos]bool{}
	for g := range lv.Goals {
		boxes[g] = true
	}
	var player model.Pos
	for {
		p := floor[rng.Intn(len(floor))]
		if !boxes[p] {
			player = p
			break
		}
	}
	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	for i := 0; i < opt.Pulls; i++ {
		reach := reachable(lv, boxes, player)
		player = reach[rng.Intn(len(reach))]
		var pulls [][2]int
		for _, d := range dirs {
			b := model.Pos{R: player.R + d[0], C: player.C + d[1]}
			back := model.Pos{R: player.R - d[0], C: player.C - d[1]}
			if !boxes[b] || boxes[back] || lv.Walls[back] {
				continue
			}
			if back.R < 0 || back.C < 0 || back.R >= rows || back.C >= cols {
				continue
			}
			pulls = append(pulls, d)
		}
		if len(pulls) == 0 {
			continue
		}
		d := pulls[rng.Intn(len(pulls))]
		b := model.Pos{R: player.R + d[0], C: player.C + d[1]}
		delete(boxes, b)
		boxes[player] = true
		player = model.Pos{R: player.R - d[0], C: player.C - d[1]}
	}
	lv.Player = player
	for b := range boxes {
		lv.Boxes = append(lv.Boxes, b)
	}
	sort.Slice(lv.Boxes, func(i, j int) bool {
		if lv.Boxes[i].R != lv.Boxes[j].R {
			return lv.Boxes[i].R < lv.Boxes[j].R
		}
		return lv.Boxes[i].C < lv.Boxes[j].C
	})
	return lv
}

// reachable 返回玩家在箱子阻挡下可走的格子（含当前格）。
func reachable(lv *model.Level, boxes map[model.Pos]bool, start model.Pos) []model.Pos {
	seen := map[model.Pos]bool{start: true}
	queue := []model.Pos{start}
	out := []model.Pos{start}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			np := model.Pos{R: cur.R + d[0], C: cur.C + d[1]}
			if np.R < 0 || np.C < 0 || np.R >= lv.Rows || np.C >= lv.Cols {
				continue
			}
			if lv.Walls[np] || boxes[np] || seen[np] {
				continue
			}
			seen[np] = true
			out = append(out, np)
			queue = append(queue, np)
		}
	}
	return out
}
