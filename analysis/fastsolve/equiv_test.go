package fastsolve_test

import (
	"testing"

	"golevel/analysis/fastsolve"
	"golevel/analysis/startpoint"
	"golevel/internal/grid"
	"golevel/internal/model"
	"golevel/internal/search"
)

// 小型关卡集：含单箱、双箱、分室、角落陷阱等结构。
var eqLevels = []string{
	"######\n#    #\n# @$.#\n#    #\n######\n",
	"#######\n#.    #\n# $#$ #\n#  @  #\n#    .#\n#######\n",
	"########\n#      #\n# $.   #\n#      #\n#######\n# $ .  #\n#      #\n#  @   #\n########\n",
	"########\n#  @   #\n# $  . #\n#  ##  #\n#  ##  #\n# .  $ #\n#      #\n########\n",
	"########\n#     ##\n# $ . ##\n#     ##\n#######\n#     ##\n# . $ ##\n#  @  ##\n########\n",
}

// TestEquivalentToSearch 在每个关卡的全部可行起点上，
// 逐格比对 fastsolve 与生产 search.Solve 的可解性结论。
//
// 说明：生产 search 的 BFS 以 (玩家格, 箱子布局) 为节点、其 pushes 字段
// 受状态键归并影响；fastsolve 按玩家连通块归并，BFS 层级恰为最少推动数。
// 两者的可解性结论必须一致（本实验只统计可解性）；最少推动数另由
// Python 独立实现交叉核对。
func TestEquivalentToSearch(t *testing.T) {
	for li, text := range eqLevels {
		lv, err := grid.Parse(text)
		if err != nil {
			t.Fatalf("level %d parse: %v", li, err)
		}
		for _, p := range startpoint.FeasibleStarts(lv) {
			variant := startpoint.WithPlayer(lv, p)
			gotOK, _ := fastsolve.Solvable(variant)
			_, err := search.Solve(variant)
			wantOK := err == nil
			if gotOK != wantOK {
				t.Fatalf("level %d start %v: fastsolve=%v search=%v", li, p, gotOK, wantOK)
			}
		}
	}
}

// TestComponentsExhaustive 确保组件归并覆盖全部可行起点且互不重叠。
func TestComponentsExhaustive(t *testing.T) {
	for li, text := range eqLevels {
		lv, err := grid.Parse(text)
		if err != nil {
			t.Fatalf("level %d parse: %v", li, err)
		}
		comps := startpoint.Components(lv)
		covered := map[model.Pos]bool{}
		for _, cp := range comps {
			for _, cell := range cp.Cells {
				if covered[cell] {
					t.Fatalf("level %d cell %v in two components", li, cell)
				}
				covered[cell] = true
			}
		}
		for _, p := range startpoint.FeasibleStarts(lv) {
			if !covered[p] {
				t.Fatalf("level %d start %v not covered", li, p)
			}
		}
	}
}
