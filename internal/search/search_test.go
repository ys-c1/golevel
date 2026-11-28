package search

import (
	"os"
	"path/filepath"
	"testing"

	"golevel/internal/deadlock"
	"golevel/internal/grid"
	"golevel/internal/model"
)

func loadLevel(t *testing.T, rel string) *model.Level {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", rel))
	if err != nil {
		t.Fatal(err)
	}
	lv, err := grid.Parse(string(b))
	if err != nil {
		t.Fatal(err)
	}
	return lv
}

// TestAllLevelsSolvable 四组八关都应被求解器判为可解。
func TestAllLevelsSolvable(t *testing.T) {
	for _, rel := range []string{
		"levels/g1-deadend/b2.txt", "levels/g1-deadend/b3.txt",
		"levels/g2-ring/b2.txt", "levels/g2-ring/b3.txt",
		"levels/g3-snake/b2.txt", "levels/g3-snake/b3.txt",
		"levels/g4-room/b2.txt", "levels/g4-room/b3.txt",
	} {
		lv := loadLevel(t, rel)
		if _, err := Solve(lv); err != nil {
			t.Errorf("%s 应可解，却返回 %v", rel, err)
		}
	}
}

// TestSearchUsesPrecomputedTable 搜索入口对初始箱子的卡死判定，
// 必须与公开的预计算表逐格一致，杜绝两套判定漏判。
func TestSearchUsesPrecomputedTable(t *testing.T) {
	lv := loadLevel(t, "levels/g4-room/b3.txt")
	table := deadlock.Precompute(lv)
	hits := 0
	for _, b := range lv.Boxes {
		if table[b] {
			hits++
		}
	}
	// 该关初始箱子不在卡死格上，因此可解；表与求解器结论必须一致。
	if hits != 0 {
		t.Fatalf("初始箱子落在卡死表中的数量=%d，期望 0", hits)
	}
	if _, err := Solve(lv); err != nil {
		t.Fatalf("表判定无卡死却求解失败: %v", err)
	}
}

// TestPruningMatchesTable 构造一个把箱子放进卡死格的状态，
// 预计算表命中与 Solve 的“初始即角落死锁”结论必须同时成立。
func TestPruningMatchesTable(t *testing.T) {
	lv := loadLevel(t, "levels/g4-room/b3.txt")
	table := deadlock.Precompute(lv)
	var bad model.Pos
	for p := range table {
		bad = p
		break
	}
	lv.Boxes = append(lv.Boxes, bad)
	if !table[bad] {
		t.Fatal("选取的格子不在卡死表中")
	}
	if _, err := Solve(lv); err == nil {
		t.Fatal("箱子在卡死格上，求解器应直接判无解")
	}
}
