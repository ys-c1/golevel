package main

import "testing"

// TestAllLevelsSolvableAndVerified 四档宽度关卡均可解，且动作序列经独立复现合法、终局正确。
func TestAllLevelsSolvableAndVerified(t *testing.T) {
	for _, lv := range levels() {
		sol, err := lv.solvePushOptimal()
		if err != nil {
			t.Fatalf("%s 应可解，实际: %v", lv.Name, err)
		}
		p, m, _, verr := lv.verify(sol.Sequence)
		if verr != nil {
			t.Fatalf("%s 序列非法: %v", lv.Name, verr)
		}
		if p != sol.Pushes || m != sol.Moves {
			t.Fatalf("%s 复现计数不符: 复现(%d,%d) 搜索(%d,%d)",
				lv.Name, p, m, sol.Pushes, sol.Moves)
		}
		if len(lv.Boxes) != 3 {
			t.Fatalf("%s 应固定三箱，实际 %d", lv.Name, len(lv.Boxes))
		}
	}
}

// TestPushMeetsManhattanLowerBound 直通道单调指派下，最少推动数恰好等于曼哈顿下界 D，
// 即不存在为绕行额外付出的“浪费推动”。
func TestPushMeetsManhattanLowerBound(t *testing.T) {
	for _, lv := range levels() {
		sol, err := lv.solvePushOptimal()
		if err != nil {
			t.Fatal(err)
		}
		D := lv.manhattanLowerBound()
		if sol.Pushes < D {
			t.Fatalf("%s 推动数 %d 不可能低于曼哈顿下界 %d", lv.Name, sol.Pushes, D)
		}
		if sol.Pushes != D {
			t.Fatalf("%s 期望推动=下界=%d，实际 %d（出现额外推动）", lv.Name, D, sol.Pushes)
		}
	}
}

// TestConstantGeometryWidthInvariance 宽 2/3/4 箱与目标坐标逐格相同（D 恒等），
// 仅通道宽度不同；实测推动数与步数应完全一致，证明直通道加宽到存在绕行行后不再改变结果。
func TestConstantGeometryWidthInvariance(t *testing.T) {
	got := map[int]solution{}
	var D0 int
	for _, lv := range levels() {
		if lv.Width < 2 {
			continue
		}
		sol, err := lv.solvePushOptimal()
		if err != nil {
			t.Fatal(err)
		}
		got[lv.Width] = sol
		D := lv.manhattanLowerBound()
		if D0 == 0 {
			D0 = D
		} else if D != D0 {
			t.Fatalf("几何恒定族的曼哈顿下界应一致，宽 %d 得 D=%d，期望 %d", lv.Width, D, D0)
		}
	}
	base := got[2]
	for w := 3; w <= 4; w++ {
		if got[w].Pushes != base.Pushes || got[w].Moves != base.Moves {
			t.Fatalf("宽 %d 结果 (%d推,%d步) 与宽 2 (%d推,%d步) 不一致",
				w, got[w].Pushes, got[w].Moves, base.Pushes, base.Moves)
		}
	}
}

// TestWidth2HasNoVerticalPush 几何事实：宽 2 矩形通道中纵向推动不可能（玩家无法站到墙外侧），
// 最少解应只含横向推动。
func TestWidth2HasNoVerticalPush(t *testing.T) {
	for _, lv := range levels() {
		if lv.Width != 2 {
			continue
		}
		sol, err := lv.solvePushOptimal()
		if err != nil {
			t.Fatal(err)
		}
		m := analyzeSequence(sol.Sequence, sol.Pushes, sol.Moves)
		if m.VerticalPushes != 0 {
			t.Fatalf("宽 2 不应有纵向推动，实际 %d 次", m.VerticalPushes)
		}
		if m.HorizontalPushes != sol.Pushes {
			t.Fatalf("宽 2 所有推动都应是横向，横推 %d 总推 %d", m.HorizontalPushes, sol.Pushes)
		}
	}
}

// TestWidth1IsSpecialStructure 宽 1 是带天井/目标井的专用结构，与矩形族不同，
// 其曼哈顿下界与矩形族（18）不同，需单独按实测值报告。
func TestWidth1IsSpecialStructure(t *testing.T) {
	for _, lv := range levels() {
		if lv.Width != 1 {
			continue
		}
		sol, err := lv.solvePushOptimal()
		if err != nil {
			t.Fatal(err)
		}
		if got := lv.manhattanLowerBound(); got == 18 {
			t.Fatalf("宽 1 专用结构的 D 不应等于矩形族的 18，实际 %d", got)
		}
		m := analyzeSequence(sol.Sequence, sol.Pushes, sol.Moves)
		if m.VerticalPushes == 0 {
			t.Fatalf("宽 1 错箱依赖天井，应包含纵向推动，实际 0 次")
		}
	}
}
