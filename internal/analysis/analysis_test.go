package analysis

import (
	"os"
	"path/filepath"
	"testing"

	"golevel/api"
	"golevel/internal/model"
)

// loadLevel 从 levels/ 读取一关；测试工作目录为模块根。
func loadLevel(t *testing.T, rel string) *model.Level {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", rel))
	if err != nil {
		t.Fatal(err)
	}
	lv, err := api.Parse(string(b))
	if err != nil {
		t.Fatal(err)
	}
	return lv
}

// expect 是一关的结构断言。
type expect struct {
	file       string
	boxes      int
	freezeSize int
	turns      int
	holds      bool
	extras     []model.Pos
}

func TestFourGroups(t *testing.T) {
	cases := []expect{
		{"levels/g1-deadend/b2.txt", 2, 2, 4, true, nil},
		{"levels/g1-deadend/b3.txt", 3, 3, 4, true, nil},
		{"levels/g2-ring/b2.txt", 2, 4, 4, true, nil},
		{"levels/g2-ring/b3.txt", 3, 4, 4, true, nil},
		{"levels/g3-snake/b2.txt", 2, 3, 4, true, nil},
		{"levels/g3-snake/b3.txt", 3, 3, 4, true, nil},
		{"levels/g4-room/b2.txt", 2, 4, 2, false, []model.Pos{{R: 3, C: 1}, {R: 5, C: 1}}},
		{"levels/g4-room/b3.txt", 3, 4, 2, false, []model.Pos{{R: 3, C: 1}, {R: 5, C: 1}}},
	}
	for _, tc := range cases {
		lv := loadLevel(t, tc.file)
		rep := Build(tc.file, lv)
		bd := rep.CheckBound()
		if rep.Boxes != tc.boxes {
			t.Errorf("%s 箱子数=%d 期望 %d", tc.file, rep.Boxes, tc.boxes)
		}
		if len(rep.Freeze) != tc.freezeSize {
			t.Errorf("%s |S|=%d 期望 %d", tc.file, len(rep.Freeze), tc.freezeSize)
		}
		if len(rep.Turns) != tc.turns {
			t.Errorf("%s T=%d 期望 %d", tc.file, len(rep.Turns), tc.turns)
		}
		if bd.Holds != tc.holds {
			t.Errorf("%s 上界判定=%v 期望 %v", tc.file, bd.Holds, tc.holds)
		}
		if !samePos(bd.Extras, tc.extras) {
			t.Errorf("%s 越界格子=%v 期望 %v", tc.file, bd.Extras, tc.extras)
		}
		// 越界格子必须确实是卡死格且不是拐点。
		turnSet := map[model.Pos]bool{}
		for _, p := range rep.Turns {
			turnSet[p] = true
		}
		freezeSet := map[model.Pos]bool{}
		for _, p := range rep.Freeze {
			freezeSet[p] = true
		}
		for _, p := range bd.Extras {
			if turnSet[p] || !freezeSet[p] {
				t.Errorf("%s 越界格 %v 不满足“在 S 中且不在拐点中”", tc.file, p)
			}
		}
	}
}

// TestRowMajor 验证所有输出坐标切片按行优先排序。
func TestRowMajor(t *testing.T) {
	lv := loadLevel(t, "levels/g4-room/b3.txt")
	rep := Build("g4", lv)
	for name, ps := range map[string][]model.Pos{
		"Freeze": rep.Freeze, "Turns": rep.Turns, "DeadEnds": rep.DeadEnds,
		"DeadSquares": rep.DeadSquares,
	} {
		for i := 1; i < len(ps); i++ {
			a, b := ps[i-1], ps[i]
			if a.R > b.R || (a.R == b.R && a.C > b.C) {
				t.Fatalf("%s 未按行优先排序: %v 在 %v 前", name, a, b)
			}
		}
	}
}

// TestFreezeSubsetDeadSquares 验证卡死位置都是（简单）死格：S ⊆ D。
func TestFreezeSubsetDeadSquares(t *testing.T) {
	for _, rel := range []string{
		"levels/g1-deadend/b2.txt", "levels/g1-deadend/b3.txt",
		"levels/g2-ring/b2.txt", "levels/g2-ring/b3.txt",
		"levels/g3-snake/b2.txt", "levels/g3-snake/b3.txt",
		"levels/g4-room/b2.txt", "levels/g4-room/b3.txt",
	} {
		lv := loadLevel(t, rel)
		rep := Build(rel, lv)
		dead := map[model.Pos]bool{}
		for _, p := range rep.DeadSquares {
			dead[p] = true
		}
		for _, p := range rep.Freeze {
			if !dead[p] {
				t.Errorf("%s 卡死格 %v 不在死格集合 D 中，S⊄D", rel, p)
			}
		}
	}
}

// TestWallDeterminesFreeze 卡死集合只依赖墙与目标：把箱子清空、玩家挪走后，
// 同一关卡的 S 必须逐格不变，证明它与箱子初始位置、玩家位置无关。
func TestWallDeterminesFreeze(t *testing.T) {
	for _, rel := range []string{
		"levels/g1-deadend/b2.txt", "levels/g1-deadend/b3.txt",
		"levels/g2-ring/b2.txt", "levels/g2-ring/b3.txt",
		"levels/g3-snake/b2.txt", "levels/g3-snake/b3.txt",
		"levels/g4-room/b2.txt", "levels/g4-room/b3.txt",
	} {
		lv := loadLevel(t, rel)
		before := Build(rel, lv).Freeze
		lv.Boxes = nil
		lv.Player = model.Pos{R: 1, C: 1}
		after := Build(rel+"-nobox", lv).Freeze
		if !samePos(before, after) {
			t.Errorf("%s 清空箱子、移动玩家后 S 改变: %v vs %v", rel, before, after)
		}
	}
}

// TestGoalsRemoveSquares 目标格会把对应外角从 S 中移除：
// g1 两关墙相同，b2 在 (1,5) 放了目标而 b3 没有，
// 因此 (1,5) 只出现在 b3 的 S 中，b2 中被目标“摘出”。
func TestGoalsRemoveSquares(t *testing.T) {
	b2 := Build("b2", loadLevel(t, "levels/g1-deadend/b2.txt"))
	b3 := Build("b3", loadLevel(t, "levels/g1-deadend/b3.txt"))
	sq := model.Pos{R: 1, C: 5}
	inB2, inB3 := false, false
	for _, p := range b2.Freeze {
		if p == sq {
			inB2 = true
		}
	}
	for _, p := range b3.Freeze {
		if p == sq {
			inB3 = true
		}
	}
	if inB2 || !inB3 {
		t.Fatalf("格 %v 应只在 b3 的 S 中（b2 该格是目标）: b2=%v b3=%v", sq, inB2, inB3)
	}
}

func samePos(a, b []model.Pos) bool {
	if len(a) != len(b) {
		return false
	}
	bs := map[model.Pos]bool{}
	for _, p := range b {
		bs[p] = true
	}
	for _, p := range a {
		if !bs[p] {
			return false
		}
	}
	return true
}
