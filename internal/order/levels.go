package order

import (
	"golevel/internal/grid"
	"golevel/internal/model"
)

// 四组关卡的设计约定：
//   - 箱子与目标都按行列排序编号，箱子 i 固定配对目标 i；
//   - 准备室为三行高的开放空间，箱子在中间行，玩家可绕到任意箱子的
//     上/下方；「竖井」是宽度 1 的下行通道，顶部投放口与准备室相连；
//   - 后入的浅位箱子会把竖井占住，深位箱子无法再穿过它，因此同一竖井
//     内存在严格先后约束（深者先入），这就是「中途通道被另一箱子堵住」。
//
// L1：3 箱共用 1 条竖井（两条先后约束，只剩 1 条可行次序）。
// L2：3 箱，2 箱共竖井 + 1 箱独立目标（1 条先后约束，可行次序 3 条）。
// L3：4 箱分成 2 条竖井（2 条互相独立的先后约束，可行次序 6 条）。
// L4：4 箱共用 1 条竖井（三条先后约束，只剩 1 条可行次序）。

// Levels 构造并解析四组关卡。
func Levels() ([]Entry, error) {
	specs := []struct {
		name string
		text string
		ord  []Constraint
	}{
		{
			name: "L1-3箱单竖井",
			text: l1,
			ord: []Constraint{
				{Before: 2, After: 1, Cell: model.Pos{R: 4, C: 1}},
				{Before: 1, After: 0, Cell: model.Pos{R: 3, C: 1}},
			},
		},
		{
			name: "L2-3箱竖井加独立箱",
			text: l2,
			ord: []Constraint{
				{Before: 1, After: 0, Cell: model.Pos{R: 3, C: 1}},
			},
		},
		{
			name: "L3-4箱双竖井",
			text: l3,
			ord: []Constraint{
				{Before: 2, After: 0, Cell: model.Pos{R: 5, C: 1}},
				{Before: 3, After: 1, Cell: model.Pos{R: 5, C: 8}},
			},
		},
		{
			name: "L4-4箱单竖井",
			text: l4,
			ord: []Constraint{
				{Before: 3, After: 2, Cell: model.Pos{R: 5, C: 1}},
				{Before: 2, After: 1, Cell: model.Pos{R: 4, C: 1}},
				{Before: 1, After: 0, Cell: model.Pos{R: 3, C: 1}},
			},
		},
	}
	out := make([]Entry, 0, len(specs))
	for _, s := range specs {
		lv, err := grid.Parse(s.text)
		if err != nil {
			return nil, err
		}
		out = append(out, Entry{Name: s.name, Level: lv, Order: s.ord, Map: s.text})
	}
	return out, nil
}

// L1：竖井在 c1，投放口 r3c1，目标 r3c1、r4c1、r5c1（箱0/1/2 由浅到深）。
const l1 = "" +
	"########\n" +
	"#      #\n" +
	"# $$$@ #\n" +
	"#.     #\n" +
	"#.######\n" +
	"#.######\n" +
	"########\n"

// L2：竖井两目标 r3c1、r4c1（箱0 浅、箱1 深，约束 1≺0）；独立目标 r4c6（箱2）。
const l2 = "" +
	"#########\n" +
	"#       #\n" +
	"# $$$@  #\n" +
	"#.      #\n" +
	"#.####.##\n" +
	"#########\n"

// L3：左竖井目标 r4c1、r5c1（箱0 浅、箱2 深）；
// 右竖井目标 r4c8、r5c8（箱1 浅、箱3 深），两口在 r3 接入准备室。
const l3 = "" +
	"##########\n" +
	"#        #\n" +
	"# $$$$@  #\n" +
	"#        #\n" +
	"#.######.#\n" +
	"#.######.#\n" +
	"##########\n"

// L4：竖井在 c1，投放口 r3c1，目标 r3c1..r6c1（箱0..3 由浅到深）。
const l4 = "" +
	"#########\n" +
	"#       #\n" +
	"# $$$$@ #\n" +
	"#.      #\n" +
	"#.#######\n" +
	"#.#######\n" +
	"#.#######\n" +
	"#########\n"
