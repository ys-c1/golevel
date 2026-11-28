// Package model 定义关卡与状态，供各层共用。
package model

import "errors"

var (
	ErrBadLevel   = errors.New("关卡非法")
	ErrNoSolution = errors.New("无解")
)

// Pos 是网格坐标，行列均从零起。
type Pos struct{ R, C int }

// Level 是静态关卡，Walls 与 Goals 以坐标集合表示。
type Level struct {
	Rows, Cols int
	Walls      map[Pos]bool
	Goals      map[Pos]bool
	Player     Pos
	Boxes      []Pos
}

// State 是可搜索的状态，箱子按坐标排序存放以便比较。
type State struct {
	Player Pos
	Boxes  [][2]int
}

// Squares 返回地图内的全部空地（非墙），箱子、目标与玩家都不影响结果。
func (lv *Level) Squares() []Pos {
	out := make([]Pos, 0, lv.Rows*lv.Cols)
	for r := 0; r < lv.Rows; r++ {
		for c := 0; c < lv.Cols; c++ {
			if !lv.Walls[Pos{R: r, C: c}] {
				out = append(out, Pos{R: r, C: c})
			}
		}
	}
	return out
}
