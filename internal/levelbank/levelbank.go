// Package levelbank 定义用于对称性去重实验的四组基准关卡。
//
// 四组关卡的稳定子大小依次为 1、2、4、8，互不相同；
// 每组取 8 个 D4 变换副本时，去重后的副本数依次为 8、4、2、1。
package levelbank

import (
	"sort"

	"golevel/internal/model"
)

// Group 是一组基准关卡及其设计说明。
type Group struct {
	Key         string // A/B/C/D
	Name        string // 中文说明
	ExpectStab  int    // 设计上应有的稳定子大小
	ExpectOrbit int    // 设计上应有的轨道大小（8/ExpectStab）
	Level       *model.Level
}

// Groups 返回四组基准关卡，顺序固定。
func Groups() []Group {
	return []Group{
		{
			Key: "A", Name: "无对称：只有恒等元映回自身", ExpectStab: 1, ExpectOrbit: 8,
			Level: openSquare(9,
				[]model.Pos{{R: 2, C: 3}, {R: 6, C: 4}},
				[]model.Pos{{R: 3, C: 2}, {R: 5, C: 6}},
				model.Pos{R: 4, C: 4}),
		},
		{
			Key: "B", Name: "左右镜像：两关互为镜像，确属同一关", ExpectStab: 2, ExpectOrbit: 4,
			Level: openSquare(9,
				[]model.Pos{{R: 2, C: 3}, {R: 2, C: 5}},
				[]model.Pos{{R: 6, C: 3}, {R: 6, C: 5}},
				model.Pos{R: 4, C: 4}),
		},
		{
			Key: "C", Name: "仅四个旋转（C4）：没有任何镜像固定它", ExpectStab: 4, ExpectOrbit: 2,
			Level: openSquare(9,
				[]model.Pos{{R: 2, C: 3}, {R: 3, C: 6}, {R: 6, C: 5}, {R: 5, C: 2}},
				[]model.Pos{{R: 2, C: 2}, {R: 2, C: 6}, {R: 6, C: 6}, {R: 6, C: 2}},
				model.Pos{R: 4, C: 4}),
		},
		{
			Key: "D", Name: "全 D4：八个变换全部映回自身", ExpectStab: 8, ExpectOrbit: 1,
			Level: openSquare(9,
				[]model.Pos{{R: 2, C: 4}, {R: 4, C: 6}, {R: 6, C: 4}, {R: 4, C: 2}},
				[]model.Pos{{R: 2, C: 2}, {R: 2, C: 6}, {R: 6, C: 6}, {R: 6, C: 2}},
				model.Pos{R: 4, C: 4}),
		},
	}
}

// openSquare 构造 n×n 的方形房间：最外圈是墙，内部全空。
func openSquare(n int, boxes, goals []model.Pos, player model.Pos) *model.Level {
	lv := &model.Level{
		Rows:   n,
		Cols:   n,
		Walls:  map[model.Pos]bool{},
		Goals:  map[model.Pos]bool{},
		Player: player,
	}
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if r == 0 || c == 0 || r == n-1 || c == n-1 {
				lv.Walls[model.Pos{R: r, C: c}] = true
			}
		}
	}
	lv.Boxes = append(lv.Boxes, boxes...)
	sort.Slice(lv.Boxes, func(i, j int) bool {
		if lv.Boxes[i].R != lv.Boxes[j].R {
			return lv.Boxes[i].R < lv.Boxes[j].R
		}
		return lv.Boxes[i].C < lv.Boxes[j].C
	})
	for _, g := range goals {
		lv.Goals[g] = true
	}
	return lv
}
