package levelbank

import (
	"testing"

	"golevel/internal/model"
	"golevel/internal/symmetry"
)

// TestGroupsValid 检查每组关卡能被解析的约束满足：箱子数等于目标数，玩家恰一个。
func TestGroupsValid(t *testing.T) {
	seen := map[string]bool{}
	for _, g := range Groups() {
		if len(g.Level.Boxes) != len(g.Level.Goals) {
			t.Fatalf("%s: 箱子 %d 目标 %d", g.Key, len(g.Level.Boxes), len(g.Level.Goals))
		}
		if len(g.Level.Boxes) == 0 {
			t.Fatalf("%s: 没有箱子", g.Key)
		}
		p := g.Level.Player
		if p.R <= 0 || p.C <= 0 || p.R >= g.Level.Rows-1 || p.C >= g.Level.Cols-1 {
			t.Fatalf("%s: 玩家不在房间内", g.Key)
		}
		if g.Level.Walls[p] {
			t.Fatalf("%s: 玩家在墙里", g.Key)
		}
		boxes := map[model.Pos]bool{}
		for _, b := range g.Level.Boxes {
			if boxes[b] {
				t.Fatalf("%s: 箱子重叠在 %v", g.Key, b)
			}
			boxes[b] = true
		}
		// 箱子不能一开始就在目标上，否则初始即完成。
		for _, b := range g.Level.Boxes {
			if g.Level.Goals[b] {
				t.Fatalf("%s: 箱子 %v 已在目标上", g.Key, b)
			}
		}
		if seen[g.Key] {
			t.Fatalf("组键 %s 重复", g.Key)
		}
		seen[g.Key] = true
	}
}

// TestGroupStabilizers 四组稳定子大小应为 1、2、4、8。
func TestGroupStabilizers(t *testing.T) {
	want := []int{1, 2, 4, 8}
	for i, g := range Groups() {
		got := len(symmetry.Stabilizer(g.Level))
		if got != want[i] || got != g.ExpectStab {
			t.Fatalf("%s: |Stab| = %d，预期 %d（设计值 %d）", g.Key, got, want[i], g.ExpectStab)
		}
	}
}
