package pushsolve

import (
	"testing"

	"golevel/internal/levelgen"
	"golevel/internal/search"
)

// TestAgreesWithSearch 在可解 / 不可解两类上把本包的推动级判定与仓库
// 自带的推动最优搜索（逐步 BFS，保证完备）对照。尺寸取小，保证
// 搜索可穷尽，测试在默认 go test 下也能跑完。
func TestAgreesWithSearch(t *testing.T) {
	specs := []levelgen.Spec{
		{W: 7, H: 5, Boxes: 2, WallP: 0.15, Clearance: 0, Seed: 11},
		{W: 8, H: 5, Boxes: 2, WallP: 0.15, Clearance: 0, Seed: 12},
		{W: 7, H: 5, Boxes: 3, WallP: 0.12, Clearance: 0, Seed: 13},
		{W: 8, H: 6, Boxes: 2, WallP: 0.10, Clearance: 1, Seed: 14},
	}
	n := 0
	for _, sp := range specs {
		for i, lv := range sp.Generate(40) {
			got := Solve(lv)
			_, err := search.Solve(lv)
			want := Solvable
			if err != nil {
				want = Unsolvable
			}
			if got != want {
				t.Fatalf("spec %+v 第 %d 关：pushsolve=%v search=%v", sp, i, got, want)
			}
			n++
		}
	}
	if n == 0 {
		t.Fatal("没有对照样本")
	}
	t.Logf("对照 %d 关一致", n)
}
