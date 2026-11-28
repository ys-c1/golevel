package search

import (
	"testing"

	"golevel/internal/grid"
)

const symLevel = "#######\n#  .  #\n#  $  #\n#  @  #\n#  $  #\n#  .  #\n#######\n"

// 自镜像关卡上，压缩索引应保持最优解且状态数不增。
func TestCompressedKeepsOptimum(t *testing.T) {
	lv, err := grid.Parse(symLevel)
	if err != nil {
		t.Fatal(err)
	}
	rp, sp, err := SolveIndexed(lv, false, 0)
	if err != nil {
		t.Fatal(err)
	}
	rm, sm, err := SolveIndexed(lv, true, 0)
	if err != nil {
		t.Fatal(err)
	}
	if rp.Pushes != rm.Pushes {
		t.Fatalf("压缩改变最优解: %d != %d", rp.Pushes, rm.Pushes)
	}
	if sm.States > sp.States {
		t.Fatalf("压缩后状态数应不增: %d > %d", sm.States, sp.States)
	}
	t.Logf("states plain=%d mirror=%d ratio=%.3f collisions=%d",
		sp.States, sm.States, float64(sp.States)/float64(sm.States), sm.Collisions)
}
