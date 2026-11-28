// Package grid 负责关卡的解析与格式化。
package grid

import (
	"fmt"
	"sort"
	"strings"

	"golevel/internal/model"
)

const (
	Wall   = '#'
	Floor  = ' '
	Goal   = '.'
	Box    = '$'
	Player = '@'
	BoxOn  = '*'
	PlayOn = '+'
)

// Parse 解析文本关卡，字符含义遵循推箱子惯例。
func Parse(text string) (*model.Level, error) {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	if len(lines) == 0 {
		return nil, fmt.Errorf("%w: 空关卡", model.ErrBadLevel)
	}
	rows := len(lines)
	cols := 0
	for _, ln := range lines {
		if len(ln) > cols {
			cols = len(ln)
		}
	}
	lv := &model.Level{Rows: rows, Cols: cols, Walls: map[model.Pos]bool{}, Goals: map[model.Pos]bool{}}
	players := 0
	for r, ln := range lines {
		for c := 0; c < cols; c++ {
			ch := byte(Floor)
			if c < len(ln) {
				ch = ln[c]
			}
			p := model.Pos{R: r, C: c}
			switch ch {
			case Wall:
				lv.Walls[p] = true
			case Goal:
				lv.Goals[p] = true
			case Box:
				lv.Boxes = append(lv.Boxes, p)
			case Player:
				lv.Player = p
				players++
			case BoxOn:
				lv.Boxes = append(lv.Boxes, p)
				lv.Goals[p] = true
			case PlayOn:
				lv.Player = p
				lv.Goals[p] = true
				players++
			}
		}
	}
	if players != 1 {
		return nil, fmt.Errorf("%w: 玩家数量=%d", model.ErrBadLevel, players)
	}
	if len(lv.Boxes) != len(lv.Goals) {
		return nil, fmt.Errorf("%w: 箱子=%d 目标=%d", model.ErrBadLevel, len(lv.Boxes), len(lv.Goals))
	}
	sort.Slice(lv.Boxes, func(i, j int) bool {
		if lv.Boxes[i].R != lv.Boxes[j].R {
			return lv.Boxes[i].R < lv.Boxes[j].R
		}
		return lv.Boxes[i].C < lv.Boxes[j].C
	})
	return lv, nil
}

// Format 把关卡还原成文本。
func Format(lv *model.Level) string {
	grid := make([][]byte, lv.Rows)
	for r := range grid {
		grid[r] = make([]byte, lv.Cols)
		for c := range grid[r] {
			grid[r][c] = Floor
		}
	}
	for p := range lv.Walls {
		grid[p.R][p.C] = Wall
	}
	for p := range lv.Goals {
		grid[p.R][p.C] = Goal
	}
	for _, b := range lv.Boxes {
		if lv.Goals[b] {
			grid[b.R][b.C] = BoxOn
		} else {
			grid[b.R][b.C] = Box
		}
	}
	if lv.Goals[lv.Player] {
		grid[lv.Player.R][lv.Player.C] = PlayOn
	} else {
		grid[lv.Player.R][lv.Player.C] = Player
	}
	var sb strings.Builder
	for _, row := range grid {
		sb.Write(row)
		sb.WriteByte('\n')
	}
	return sb.String()
}

// Neighbors 返回四邻域中非墙的格子。
func Neighbors(lv *model.Level, p model.Pos) []model.Pos {
	out := make([]model.Pos, 0, 4)
	for _, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		q := model.Pos{R: p.R + d[0], C: p.C + d[1]}
		if q.R < 0 || q.C < 0 || q.R >= lv.Rows || q.C >= lv.Cols {
			continue
		}
		if lv.Walls[q] {
			continue
		}
		out = append(out, q)
	}
	return out
}
