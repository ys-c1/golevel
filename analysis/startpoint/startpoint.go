// Package startpoint 枚举玩家可行起点，并计算每个起点下的
// 可达区域与首次可推动箱子集合。
package startpoint

import (
	"sort"

	"golevel/internal/grid"
	"golevel/internal/model"
)

// Push 描述一次可行的首次推动：箱子坐标与推动方向（u/d/l/r）。
type Push struct {
	Box model.Pos
	Dir string
}

var dirs = []struct {
	d   [2]int
	ch  string
}{
	{[2]int{-1, 0}, "u"},
	{[2]int{1, 0}, "d"},
	{[2]int{0, -1}, "l"},
	{[2]int{0, 1}, "r"},
}

// FeasibleStarts 返回全部可行玩家起点：非墙且未被初始箱子占据的格子。
func FeasibleStarts(lv *model.Level) []model.Pos {
	boxAt := map[model.Pos]bool{}
	for _, b := range lv.Boxes {
		boxAt[b] = true
	}
	out := make([]model.Pos, 0, lv.Rows*lv.Cols)
	for r := 0; r < lv.Rows; r++ {
		for c := 0; c < lv.Cols; c++ {
			p := model.Pos{R: r, C: c}
			if lv.Walls[p] || boxAt[p] {
				continue
			}
			out = append(out, p)
		}
	}
	return out
}

// Reachable 从玩家位置做洪水填充，箱子视为障碍，返回可走到的格子集合。
func Reachable(lv *model.Level, player model.Pos) map[model.Pos]bool {
	boxAt := map[model.Pos]bool{}
	for _, b := range lv.Boxes {
		boxAt[b] = true
	}
	seen := map[model.Pos]bool{player: true}
	queue := []model.Pos{player}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, nb := range grid.Neighbors(lv, cur) {
			if boxAt[nb] || seen[nb] {
				continue
			}
			seen[nb] = true
			queue = append(queue, nb)
		}
	}
	return seen
}

// PushableBoxes 返回该玩家起点下，开局即可完成的全部首次推动。
// 箱子 b 沿方向 d 可推动，当且仅当玩家能走到 b-d，且 b+d 是空格。
func PushableBoxes(lv *model.Level, player model.Pos) []Push {
	reach := Reachable(lv, player)
	boxAt := map[model.Pos]bool{}
	for _, b := range lv.Boxes {
		boxAt[b] = true
	}
	var out []Push
	for _, b := range lv.Boxes {
		for _, dir := range dirs {
			behind := model.Pos{R: b.R - dir.d[0], C: b.C - dir.d[1]}
			ahead := model.Pos{R: b.R + dir.d[0], C: b.C + dir.d[1]}
			if !reach[behind] {
				continue
			}
			if ahead.R < 0 || ahead.C < 0 || ahead.R >= lv.Rows || ahead.C >= lv.Cols {
				continue
			}
			if lv.Walls[ahead] || boxAt[ahead] {
				continue
			}
			out = append(out, Push{Box: b, Dir: dir.ch})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Box != out[j].Box {
			if out[i].Box.R != out[j].Box.R {
				return out[i].Box.R < out[j].Box.R
			}
			return out[i].Box.C < out[j].Box.C
		}
		return out[i].Dir < out[j].Dir
	})
	return out
}

// PushableBoxSet 去重返回首次可推动的箱子坐标集合（不论方向）。
func PushableBoxSet(lv *model.Level, player model.Pos) []model.Pos {
	ps := PushableBoxes(lv, player)
	seen := map[model.Pos]bool{}
	var out []model.Pos
	for _, p := range ps {
		if !seen[p.Box] {
			seen[p.Box] = true
			out = append(out, p.Box)
		}
	}
	return out
}

// Component 是按初始可达区域归并后的起点等价类。
type Component struct {
	ID      int
	Cells   []model.Pos
	Pushes  []Push
}

// Components 把全部可行起点按“初始可达区域”归并：
// 同一连通块内的起点共享同一个首次可推动箱子集合。
func Components(lv *model.Level) []Component {
	starts := FeasibleStarts(lv)
	done := map[model.Pos]bool{}
	var comps []Component
	id := 0
	for _, s := range starts {
		if done[s] {
			continue
		}
		reach := Reachable(lv, s)
		cells := make([]model.Pos, 0, len(reach))
		for p := range reach {
			cells = append(cells, p)
			done[p] = true
		}
		sort.Slice(cells, func(i, j int) bool {
			if cells[i].R != cells[j].R {
				return cells[i].R < cells[j].R
			}
			return cells[i].C < cells[j].C
		})
		comps = append(comps, Component{
			ID:     id,
			Cells:  cells,
			Pushes: PushableBoxes(lv, cells[0]),
		})
		id++
	}
	sort.Slice(comps, func(i, j int) bool {
		return comps[i].Cells[0].R < comps[j].Cells[0].R ||
			(comps[i].Cells[0].R == comps[j].Cells[0].R && comps[i].Cells[0].C < comps[j].Cells[0].C)
	})
	for i := range comps {
		comps[i].ID = i
	}
	return comps
}

// WithPlayer 返回把玩家起点换成 p 的关卡副本（墙、目标、箱子均不变）。
func WithPlayer(lv *model.Level, p model.Pos) *model.Level {
	cp := *lv
	cp.Walls = lv.Walls
	cp.Goals = lv.Goals
	cp.Boxes = append([]model.Pos(nil), lv.Boxes...)
	cp.Player = p
	return &cp
}
