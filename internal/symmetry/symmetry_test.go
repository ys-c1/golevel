package symmetry

import (
	"math"
	"testing"

	"golevel/internal/grid"
	"golevel/internal/model"
)

// 种子关卡（按稳定子大小分层，全部由测试实际计算验证而非假定）：
const (
	// 无任何非平凡对称：稳定子 1，轨道 8（6 行 × 5 列，矩形且布局不对称）。
	asymSeed1 = "#####\n#   #\n#@$.#\n# $ #\n# . #\n#####\n"
	asymSeed2 = "#######\n#     #\n# @$. #\n#     #\n#  $. #\n#######\n"
	// 仅左右镜像（flipVertical）对称：稳定子 2，轨道 4（6 行 × 5 列矩形，
	// 不支持交换行列的变换，故两个对角线镜像与 90° 旋转均不在稳定子内；
	// 上下两半布局不同，rot180 与上下镜像也不在稳定子内）。
	stab2Seed = "#####\n#   #\n#$ $#\n# @ #\n#. .#\n#####\n"
	// 上下/左右镜像与 rot180 对称（Klein 四元群），90° 旋转不对称：稳定子 4，轨道 2。
	stab4Seed = "#####\n#*$*#\n#.@.#\n#*$*#\n#####\n"
	// 完全 D4 对称（含 90° 旋转与对角线镜像）：稳定子 8，轨道 1。
	stab8SeedA = "#####\n#* *#\n# @ #\n#* *#\n#####\n"
	stab8SeedB = "#####\n#$.$#\n#.@.#\n#$.$#\n#####\n"
)

func mustParse(t *testing.T, text string) *model.Level {
	t.Helper()
	lv, err := grid.Parse(text)
	if err != nil {
		t.Fatalf("解析关卡失败: %v\n%s", err, text)
	}
	return lv
}

// orbitDedup 用轨道并集法去重（每条轨道取一个代表），与规范化键法相互独立。
func orbitDedup(levels []*model.Level) int {
	covered := map[string]bool{}
	classes := 0
	for _, lv := range levels {
		s := grid.Format(lv)
		if covered[s] {
			continue
		}
		classes++
		for _, member := range Orbit(lv) {
			covered[grid.Format(member)] = true
		}
	}
	return classes
}

// TestOrbitStabilizerRelation 验证轨道—稳定子倒数关系，
// 并确认每个关卡的等价类大小只能是 8、4、2、1 之一。
func TestOrbitStabilizerRelation(t *testing.T) {
	cases := []struct {
		name        string
		text        string
		wantStab    int
		wantOrbit   int
		wantSelfSym bool
	}{
		{"asym-1", asymSeed1, 1, 8, false},
		{"asym-2", asymSeed2, 1, 8, false},
		{"stab-2", stab2Seed, 2, 4, true},
		{"stab-4", stab4Seed, 4, 2, true},
		{"stab-8a", stab8SeedA, 8, 1, true},
		{"stab-8b", stab8SeedB, 8, 1, true},
	}
	allowedOrbit := map[int]bool{8: true, 4: true, 2: true, 1: true}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lv := mustParse(t, tc.text)
			stab := StabilizerSize(lv)
			orbit := OrbitSize(lv)
			// 倒数关系：|Orb|·|Stab| = 8。
			if stab*orbit != 8 {
				t.Fatalf("轨道×稳定子=%d，应等于群阶 8（stab=%d orbit=%d）", stab*orbit, stab, orbit)
			}
			// 稳定子阶必须整除 8，故轨道大小只能是 8/4/2/1。
			if 8%stab != 0 || !allowedOrbit[orbit] {
				t.Fatalf("非法的等价类大小: stab=%d orbit=%d", stab, orbit)
			}
			if stab != tc.wantStab || orbit != tc.wantOrbit {
				t.Fatalf("stab=%d(想 %d) orbit=%d(想 %d)", stab, tc.wantStab, orbit, tc.wantOrbit)
			}
			if got := len(Orbit(lv)); got != orbit {
				t.Fatalf("实际轨道元素数 %d 与轨道大小 %d 不一致", got, orbit)
			}
			if IsSelfSymmetric(lv) != tc.wantSelfSym {
				t.Fatalf("自对称判定=%v，想 %v", IsSelfSymmetric(lv), tc.wantSelfSym)
			}
		})
	}
}

// TestCanonicalKey 验证规范化键在全部八个变换下保持不变。
func TestCanonicalKey(t *testing.T) {
	for _, text := range []string{asymSeed1, stab2Seed, stab4Seed, stab8SeedA} {
		lv := mustParse(t, text)
		want := Canonical(lv)
		for _, k := range D4 {
			if got := Canonical(Apply(lv, k)); got != want {
				t.Fatalf("变换 %s 后规范化键不一致", k.Name)
			}
		}
	}
}

// rawGroup 是一组对 D4 封闭的原始关卡集合。
type rawGroup struct {
	name  string
	seeds []*model.Level
}

func (g rawGroup) expand(t *testing.T) []*model.Level {
	t.Helper()
	var out []*model.Level
	for _, seed := range g.seeds {
		out = append(out, Orbit(seed)...)
	}
	return out
}

// TestDedupAcrossFourGroups 对四组原始集合逐组统计去重关卡数、折算比例、
// 自对称关卡数与比例误差，并核对比例与理论区间 [1/8, 1] 相扣。
func TestDedupAcrossFourGroups(t *testing.T) {
	groups := []rawGroup{
		// 比例最低：两个无对称轨道，N=16, M=2, 比例 1/8（区间下界）。
		{name: "G1-全不对称", seeds: []*model.Level{
			mustParse(t, asymSeed1), mustParse(t, asymSeed2),
		}},
		// 一个无对称轨道（8）+ 一个稳定子 2 轨道（4）：N=12, M=2, 比例 1/6。
		{name: "G2-混合低比例", seeds: []*model.Level{
			mustParse(t, asymSeed1), mustParse(t, stab2Seed),
		}},
		// 一个稳定子 2 轨道（4）+ 一个稳定子 4 轨道（2）：N=6, M=2, 比例 1/3。
		{name: "G3-自对称偏高", seeds: []*model.Level{
			mustParse(t, stab2Seed), mustParse(t, stab4Seed),
		}},
		// 比例最高：两个完全自对称关卡，N=2, M=2, 比例 1（区间上界）。
		{name: "G4-全自对称", seeds: []*model.Level{
			mustParse(t, stab8SeedA), mustParse(t, stab8SeedB),
		}},
	}
	// 每组的精确折算比例（有理数），与区间 [1/8, 1] 相扣且逐组递增。
	wantRatio := []float64{1.0 / 8.0, 1.0 / 6.0, 1.0 / 3.0, 1.0}

	const eps = 1e-12
	prevRatio := 0.0
	for i, g := range groups {
		raw := g.expand(t)
		N := len(raw)

		// 封闭性校验：对任一元素再施加任一变换，结果仍在集合内。
		index := map[string]bool{}
		for _, lv := range raw {
			index[grid.Format(lv)] = true
		}
		for _, lv := range raw {
			for _, k := range D4 {
				if !index[grid.Format(Apply(lv, k))] {
					t.Fatalf("%s 不对 D4 封闭：变换 %s 后关卡脱离集合", g.name, k.Name)
				}
			}
		}

		// 两种相互独立的去重法必须给出同一数量。
		M1 := DedupCount(raw)
		M2 := orbitDedup(raw)
		if M1 != M2 {
			t.Fatalf("%s 去重数量不一致: 规范化键法=%d 轨道并集法=%d", g.name, M1, M2)
		}
		M := M1

		// 理论折算：M = (1/8) Σ|Stab(x)|，与实际去重数对照，误差记一个数。
		stabSum := 0
		selfSym := 0
		var selfSymLevels []string
		for _, lv := range raw {
			s := StabilizerSize(lv)
			stabSum += s
			if IsSelfSymmetric(lv) {
				selfSym++
				selfSymLevels = append(selfSymLevels, grid.Format(lv))
			}
		}
		theoryM := float64(stabSum) / 8.0
		ratio := float64(M) / float64(N)
		theoryRatio := theoryM / float64(N)
		// 比例误差：实测折算比例与该组精确理论比例之差的绝对值，每组记一个数。
		ratioErr := math.Abs(ratio - wantRatio[i])
		if math.Abs(theoryM-float64(M)) > eps {
			t.Fatalf("%s 理论折算 M=%.4f 与实际 M=%d 不符", g.name, theoryM, M)
		}
		if math.Abs(theoryRatio-wantRatio[i]) > eps {
			t.Fatalf("%s 稳定子折算比例 %.4f 与精确比例 %.4f 不符", g.name, theoryRatio, wantRatio[i])
		}
		if ratioErr > eps {
			t.Fatalf("%s 比例误差 %g 超出容差", g.name, ratioErr)
		}

		// 区间核对：1/8 ≤ M/N ≤ 1。
		if ratio < 1.0/8.0-eps || ratio > 1.0+eps {
			t.Fatalf("%s 折算比例 %g 落在区间 [1/8, 1] 之外", g.name, ratio)
		}
		// 四组比例逐组对照，应严格单调升高并与区间相扣。
		if i > 0 && ratio <= prevRatio {
			t.Fatalf("%s 比例 %g 未高于前一组 %g，逐组对照不成立", g.name, ratio, prevRatio)
		}
		prevRatio = ratio

		selfRatio := float64(selfSym) / float64(N)
		t.Logf("%s: 原始 N=%d 去重 M=%d 折算比例=%.4f（精确理论 %.4f，比例误差=%g）自对称关卡=%d 占比=%.4f",
			g.name, N, M, ratio, wantRatio[i], ratioErr, selfSym, selfRatio)
		for _, s := range selfSymLevels {
			t.Logf("  自对称关卡（稳定子>1）:\n%s", s)
		}
	}
}
