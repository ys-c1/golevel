package stats

import (
	"math"
	"testing"
)

func TestWilsonKnown(t *testing.T) {
	// 50/100 的 Wilson 95% 区间约为 [0.4038, 0.5962]。
	lo, hi := Wilson(50, 100, Z95)
	if math.Abs(lo-0.4038) > 5e-4 || math.Abs(hi-0.5962) > 5e-4 {
		t.Fatalf("Wilson(50,100) = [%.4f,%.4f]", lo, hi)
	}
	// 极端 0/10 仍落在 [0,1] 内，上界约 0.2775。
	lo, hi = Wilson(0, 10, Z95)
	if lo != 0 || math.Abs(hi-0.2775) > 1e-3 {
		t.Fatalf("Wilson(0,10) = [%.4f,%.4f]", lo, hi)
	}
}

func TestWilsonShrinks(t *testing.T) {
	w1 := Width(Wilson(40, 100, Z95))
	w2 := Width(Wilson(400, 1000, Z95))
	w3 := Width(Wilson(4000, 10000, Z95))
	if !(w1 > w2 && w2 > w3) {
		t.Fatalf("区间应随样本量收缩: %v %v %v", w1, w2, w3)
	}
	// 样本量扩大 100 倍，宽度约缩小到 1/10。
	if r := w1 / w3; math.Abs(r-10) > 0.6 {
		t.Fatalf("宽度比应约为 10，得到 %.2f", r)
	}
}

func TestChiSquareSF(t *testing.T) {
	cases := []struct {
		x    float64
		df   int
		want float64
	}{
		{3.841, 1, 0.05},
		{5.991, 2, 0.05},
		{11.070, 5, 0.05},
		{0, 3, 1},
	}
	for _, c := range cases {
		if got := ChiSquareSF(c.x, c.df); math.Abs(got-c.want) > 2e-3 {
			t.Errorf("ChiSquareSF(%v,%d)=%.4f want≈%.3f", c.x, c.df, got, c.want)
		}
	}
}

func TestTwoProportionZ(t *testing.T) {
	// 相同比例，p 应接近 1。
	if _, p := TwoProportionZ(50, 100, 100, 200); p < 0.99 {
		t.Fatalf("同比例 p 应接近 1，得到 %.3f", p)
	}
	// 明显差异，p 应很小。
	if _, p := TwoProportionZ(20, 100, 60, 100); p > 1e-6 {
		t.Fatalf("显著差异 p 应很小，得到 %.3g", p)
	}
}
