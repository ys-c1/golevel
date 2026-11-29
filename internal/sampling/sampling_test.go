package sampling

import (
	"math"
	"math/rand"
	"testing"
)

func TestSampleDeterministic(t *testing.T) {
	cfg := DefaultConfig()
	for i := 0; i < 50; i++ {
		a := Generate(cfg, rand.New(rand.NewSource(SubSeed(20261129, i))))
		b := Generate(cfg, rand.New(rand.NewSource(SubSeed(20261129, i))))
		if a == nil || b == nil {
			t.Fatalf("样本 %d 生成失败", i)
		}
		if a.Rows != b.Rows || a.Cols != b.Cols || a.Player != b.Player || len(a.Boxes) != len(b.Boxes) {
			t.Fatalf("样本 %d 两次生成不一致", i)
		}
		for j := range a.Boxes {
			if a.Boxes[j] != b.Boxes[j] {
				t.Fatalf("样本 %d 箱子 %d 不一致", i, j)
			}
		}
	}
}

func TestSampleIndependentOfTotal(t *testing.T) {
	// 第 i 张关卡只依赖 (seed, i)：先抽 3 张与先抽 1 张，第 0 张必须相同。
	cfg := DefaultConfig()
	solo := Generate(cfg, rand.New(rand.NewSource(SubSeed(7, 0))))
	if solo == nil {
		t.Fatal("生成失败")
	}
	rng := rand.New(rand.NewSource(SubSeed(7, 0)))
	again := Generate(cfg, rng)
	_ = Generate(cfg, rand.New(rand.NewSource(SubSeed(7, 1))))
	_ = Generate(cfg, rand.New(rand.NewSource(SubSeed(7, 2))))
	if again.Player != solo.Player || len(again.Boxes) != len(solo.Boxes) {
		t.Fatal("同一 (seed, i) 的关卡应逐位相同")
	}
}

func TestGeneratedLevelWellFormed(t *testing.T) {
	cfg := DefaultConfig()
	for i := 0; i < 200; i++ {
		lv := Generate(cfg, rand.New(rand.NewSource(SubSeed(99, i))))
		if lv == nil {
			t.Fatalf("样本 %d 生成失败", i)
		}
		// 连通性由 Generate 内部保证，这里验证基本良构性。
		if len(lv.Boxes) != len(lv.Goals) {
			t.Fatalf("样本 %d 箱子与目标数不等", i)
		}
		for _, b := range lv.Boxes {
			if lv.Walls[b] {
				t.Fatalf("样本 %d 箱子落在墙上", i)
			}
			if lv.Goals[b] {
				t.Fatalf("样本 %d 初始即有箱子在目标上", i)
			}
		}
		if lv.Walls[lv.Player] {
			t.Fatalf("样本 %d 玩家落在墙上", i)
		}
	}
}

func TestWaldKnownValue(t *testing.T) {
	// p̂=0.5, n=1000：宽度 = 2·z·0.5/√1000 = z/√1000。
	iv := Wald(500, 1000, Z95)
	want := Z95 / math.Sqrt(1000)
	if math.Abs(iv.Width-want) > 1e-12 {
		t.Fatalf("宽度=%v 期望=%v", iv.Width, want)
	}
	if math.Abs(iv.Hi-0.5-(want/2)) > 1e-12 || math.Abs(iv.Lo-0.5+(want/2)) > 1e-12 {
		t.Fatal("区间端点不对称")
	}
}

func TestMinN(t *testing.T) {
	// 95%、p=0.5、目标宽度 0.02：n = z²/0.02² ≈ 9603.65，向上取整 9604。
	if got := MinN(0.02, Z95, 0.5); got != 9604 {
		t.Fatalf("MinN=%d 期望 9604", got)
	}
}

func TestBootstrapReproducible(t *testing.T) {
	a := Bootstrap(616, 1000, 2000, 45063, 0.05)
	b := Bootstrap(616, 1000, 2000, 45063, 0.05)
	if a != b {
		t.Fatal("同一重抽种子应得到同一区间")
	}
	if a.Lo >= 0.616 || a.Hi <= 0.616 {
		t.Fatal("区间应覆盖点估计")
	}
}

func TestFitSqrtNExact(t *testing.T) {
	// 严格满足 w = 2/√n 的点，拟合应还原 a=2、残差为 0。
	ns := []int{100, 400}
	ws := []float64{2 / math.Sqrt(100), 2 / math.Sqrt(400)}
	fit := FitSqrtN(ns, ws)
	if math.Abs(fit.A-2) > 1e-12 || fit.MaxAbsError > 1e-12 {
		t.Fatalf("拟合结果 %+v", fit)
	}
}
