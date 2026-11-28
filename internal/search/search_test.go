package search

import (
	"testing"

	"golevel/internal/grid"
	"golevel/internal/model"
	"golevel/internal/symmetry"
)

const oneBox = "######\n#    #\n# @$.#\n#    #\n######\n"

func mustParse(t *testing.T, text string) *model.Level {
	t.Helper()
	lv, err := grid.Parse(text)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	return lv
}

// 解出的路径复放后应到达全目标状态，且推动数与统计一致。
func TestSolvePathReplay(t *testing.T) {
	lv := mustParse(t, oneBox)
	res, st, err := SolveWithStats(lv)
	if err != nil {
		t.Fatalf("应可解: %v", err)
	}
	if len(res.Path) != res.Moves {
		t.Fatalf("路径长度 %d 应等于移动数 %d", len(res.Path), res.Moves)
	}
	_, boxes, pushes, err := Replay(lv, res.Path)
	if err != nil {
		t.Fatalf("路径复放失败: %v", err)
	}
	if pushes != res.Pushes {
		t.Fatalf("复放推动数 %d 与结果 %d 不一致", pushes, res.Pushes)
	}
	for _, b := range boxes {
		if !lv.Goals[model.Pos{R: b[0], C: b[1]}] {
			t.Fatal("复放终态仍有箱子不在目标上")
		}
	}
	if st.Explored <= 0 {
		t.Fatal("Explored 应为正")
	}
}

// 镜像关卡上，对调后的序列必须可复放并同样达成目标，推动数不变。
func TestMirroredSolutionReplay(t *testing.T) {
	lv := mustParse(t, oneBox)
	mirror := symmetry.Mirror(lv)
	res, err := Solve(lv)
	if err != nil {
		t.Fatalf("应可解: %v", err)
	}
	mPath := symmetry.MirrorPath(res.Path)
	_, boxes, pushes, err := Replay(mirror, mPath)
	if err != nil {
		t.Fatalf("镜像序列在镜像关卡上复放失败: %v", err)
	}
	if pushes != res.Pushes {
		t.Fatalf("镜像不应改变推动次数: %d vs %d", pushes, res.Pushes)
	}
	for _, b := range boxes {
		if !mirror.Goals[model.Pos{R: b[0], C: b[1]}] {
			t.Fatal("镜像序列复放终态未达成目标")
		}
	}
}

// 镜像对经 CanonicalBatch 只搜索一次，第二次命中缓存且路径方向正确。
func TestCanonicalBatchMergesMirrorPair(t *testing.T) {
	lv := mustParse(t, oneBox)
	mirror := symmetry.Mirror(lv)

	batch := NewCanonicalBatch()
	r1, err := batch.Solve(lv)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := batch.Solve(mirror)
	if err != nil {
		t.Fatal(err)
	}
	st := batch.Stats()
	if st.Levels != 2 || st.CacheHit != 1 {
		t.Fatalf("镜像对应命中 1 次缓存, 实际 %+v", st)
	}
	if r1.Pushes != r2.Pushes {
		t.Fatal("镜像解推动次数应相等")
	}
	if _, _, _, err := Replay(mirror, r2.Path); err != nil {
		t.Fatalf("缓存还原的镜像路径非法: %v", err)
	}
	// 两次搜索的状态数应等于一次独立搜索。
	_, solo, err := SolveWithStats(lv)
	if err != nil {
		t.Fatal(err)
	}
	if st.Explored != solo.Explored {
		t.Fatalf("合并后累计状态数 %d 应等于单次搜索 %d", st.Explored, solo.Explored)
	}
}

// 自对称关卡单独成类，合并对它没有缓存命中。
func TestCanonicalBatchSymmetricLevelNoHit(t *testing.T) {
	sym := mustParse(t, "#######\n#     #\n#  @  #\n#  $  #\n#  .  #\n#     #\n#######\n")
	batch := NewCanonicalBatch()
	if _, err := batch.Solve(sym); err != nil {
		t.Fatal(err)
	}
	if st := batch.Stats(); st.CacheHit != 0 {
		t.Fatalf("自对称关卡不应产生镜像缓存命中, 实际 %+v", st)
	}
}
