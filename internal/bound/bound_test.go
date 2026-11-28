package bound

import (
	"math/rand"
	"testing"

	"golevel/internal/grid"
	"golevel/internal/search"
)

func TestAssignOneBox(t *testing.T) {
	lv, err := grid.Parse("######\n#    #\n# @$.#\n#    #\n######\n")
	if err != nil {
		t.Fatal(err)
	}
	l0, err := Assign(lv)
	if err != nil {
		t.Fatal(err)
	}
	if l0 != 1 {
		t.Fatalf("L0 应为 1，得 %d", l0)
	}
}

func TestAssignPicksMatching(t *testing.T) {
	// 箱 (2,1) 到目标 (2,3)/(3,3) 的距离为 2/3，
	// 箱 (3,2) 到两目标的距离为 2/1，最优指派为 2+1=3。
	lv, err := grid.Parse("#####\n#@  #\n#$ .#\n# $.#\n#####\n")
	if err != nil {
		t.Fatal(err)
	}
	l0, err := Assign(lv)
	if err != nil {
		t.Fatal(err)
	}
	if l0 != 3 {
		t.Fatalf("L0 应为 3，得 %d", l0)
	}
}

func TestTurnarounds(t *testing.T) {
	// 箱 0：右右左 → min(r,l)=1；箱 1：上下 → min(u,d)=1；合计 T=2。
	tn, err := Turnarounds([]string{"0:r", "0:r", "0:l", "1:u", "1:d"})
	if err != nil {
		t.Fatal(err)
	}
	if tn != 2 {
		t.Fatalf("T 应为 2，得 %d", tn)
	}
	tn, err = Turnarounds([]string{"0:r", "0:r", "1:u"})
	if err != nil {
		t.Fatal(err)
	}
	if tn != 0 {
		t.Fatalf("无反向推动时 T 应为 0，得 %d", tn)
	}
	if _, err = Turnarounds([]string{"0:x"}); err == nil {
		t.Fatal("非法方向应报错")
	}
}

// 对若干生成关卡验证恒等式推得的性质：抬高后下界不超过实测推动数，
// 且原下界也不超过实测推动数。
func TestRaisedBoundHolds(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	for _, mode := range []int{Width2, Width3, WidthMixed} {
		checked := 0
		for i := 0; i < 200 && checked < 5; i++ {
			lv := GenCorridor(rng, GenOptions{Mode: mode, Boxes: 2 + rng.Intn(2)})
			res, err := search.SolveCap(lv, 2000000)
			if err != nil || res.Pushes == 0 {
				continue
			}
			l0, l1, _, err := Raised(lv, res.Path)
			if err != nil {
				t.Fatal(err)
			}
			if l0 > res.Pushes {
				t.Fatalf("mode=%d: 原下界 %d 超过实测 %d", mode, l0, res.Pushes)
			}
			if l1 > res.Pushes {
				t.Fatalf("mode=%d: 抬高后下界 %d 超过实测 %d", mode, l1, res.Pushes)
			}
			checked++
		}
		if checked == 0 {
			t.Fatalf("mode=%d: 没有生成任何可解关卡", mode)
		}
	}
}

func TestGenCorridorRoundTrip(t *testing.T) {
	rng := rand.New(rand.NewSource(11))
	lv := GenCorridor(rng, GenOptions{Mode: WidthMixed})
	again, err := grid.Parse(grid.Format(lv))
	if err != nil {
		t.Fatalf("生成关卡无法解析: %v", err)
	}
	if len(again.Boxes) != len(lv.Boxes) || len(again.Goals) != len(lv.Goals) {
		t.Fatal("往返后箱或目标数量变化")
	}
}
