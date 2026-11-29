package startpoint_test

import (
	"fmt"
	"testing"

	"golevel/analysis/startpoint"
	"golevel/internal/grid"
	"golevel/internal/model"
)

const proofText = `########
#   #  #
#   #  #
#   #$ #
# @ #. #
#   #  #
#   #  #
########
`

func TestFeasibleStartsExcludeWallsAndBoxes(t *testing.T) {
	lv, err := grid.Parse(proofText)
	if err != nil {
		t.Fatal(err)
	}
	starts := startpoint.FeasibleStarts(lv)
	boxAt := map[model.Pos]bool{}
	for _, b := range lv.Boxes {
		boxAt[b] = true
	}
	for _, p := range starts {
		if lv.Walls[p] {
			t.Fatalf("起点 %v 落在墙上", p)
		}
		if boxAt[p] {
			t.Fatalf("起点 %v 落在箱子上", p)
		}
	}
	// 8x8=64 格，外墙 28 格，内墙 6 格，箱 1 格，可行起点应为 29。
	if len(starts) != 29 {
		t.Fatalf("可行起点数=%d，期望 29", len(starts))
	}
}

func TestComponentsSplitByWall(t *testing.T) {
	lv, _ := grid.Parse(proofText)
	comps := startpoint.Components(lv)
	if len(comps) != 2 {
		t.Fatalf("连通块数=%d，期望 2", len(comps))
	}
	total := 0
	for _, cp := range comps {
		total += len(cp.Cells)
	}
	if total != 29 {
		t.Fatalf("连通块覆盖起点=%d，期望 29", total)
	}
}

func TestPushableSetDiffersAcrossComponents(t *testing.T) {
	lv, _ := grid.Parse(proofText)
	comps := startpoint.Components(lv)
	sets := make([]string, len(comps))
	for i, cp := range comps {
		boxes := startpoint.PushableBoxSet(lv, cp.Cells[0])
		sets[i] = fmtPositions(boxes)
	}
	if sets[0] == sets[1] {
		t.Fatalf("两连通块首次可推动集合不应相同: %v", sets)
	}
	// 左室（含参考起点 (4,1)）推不到任何箱子。
	left := comps[0]
	if len(startpoint.PushableBoxSet(lv, left.Cells[0])) != 0 {
		t.Fatal("左室首次可推动集合应为空")
	}
}

func fmtPositions(ps []model.Pos) string {
	out := ""
	for _, p := range ps {
		out += fmt.Sprintf("(%d,%d);", p.R, p.C)
	}
	return out
}
