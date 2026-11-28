package deadlock

import (
	"testing"

	"golevel/internal/grid"
	"golevel/internal/model"
)

const cornerLevel = "#####\n#@  #\n# $ #\n#  .#\n#####\n"

// TestPrecomputeMatchesPredicate 强制预计算表与逐格 Corner 谓词完全一致，
// 这是“预计算表与搜索判定保持一致、否则会漏判”的回归保护。
func TestPrecomputeMatchesPredicate(t *testing.T) {
	lv, err := grid.Parse(cornerLevel)
	if err != nil {
		t.Fatal(err)
	}
	table := Precompute(lv)
	for r := 0; r < lv.Rows; r++ {
		for c := 0; c < lv.Cols; c++ {
			p := model.Pos{R: r, C: c}
			if lv.Walls[p] {
				if table[p] {
					t.Fatalf("墙格 %v 不应进表", p)
				}
				continue
			}
			if got, want := table[p], Corner(lv, p); got != want {
				t.Fatalf("格 %v 表=%v 谓词=%v，两套判定不一致", p, got, want)
			}
		}
	}
}

// TestWallOnly 证明卡死表只由墙与目标布局决定、与箱子/玩家位置无关：
// 改空箱子与玩家后，预计算表必须逐格相同。
func TestWallOnly(t *testing.T) {
	lv, err := grid.Parse(cornerLevel)
	if err != nil {
		t.Fatal(err)
	}
	base := Precompute(lv)
	lv.Boxes = nil
	lv.Player = model.Pos{R: 1, C: 1}
	again := Precompute(lv)
	if len(again) != len(base) {
		t.Fatalf("改动箱子/玩家后集合大小改变: %d != %d", len(again), len(base))
	}
	for p := range base {
		if !again[p] {
			t.Fatalf("格 %v 在改动箱子/玩家后离开集合，集合并非墙布局决定", p)
		}
	}
}

// TestGoalRemovesCorner 目标格即使夹在两墙之间也不是卡死位置。
func TestGoalRemovesCorner(t *testing.T) {
	lv, err := grid.Parse("####\n#@.#\n#$ #\n####\n")
	if err != nil {
		t.Fatal(err)
	}
	// (1,2) 上方与右侧都是墙，但它是目标。
	if Corner(lv, model.Pos{R: 1, C: 2}) {
		t.Fatal("目标上的角落不应判卡死")
	}
	// (2,2) 下方与右侧是墙且非目标，应判卡死。
	if !Corner(lv, model.Pos{R: 2, C: 2}) {
		t.Fatal("非目标墙角应判卡死")
	}
}
