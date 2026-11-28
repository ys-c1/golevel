// Package levelgen 用一个确定性伪随机生成器造推箱子关卡。
//
// 生成器是“由代码与参数完全决定的采样函数”：给定生成算法（本包代码）、
// 生成参数（尺寸 W×H、箱子数 K、内墙密度 WallP、贴墙间距 Clearance）与
// 一段随机数流，就得到确定的关卡序列。种子只是选取随机数流的标签，
// 不改变算法，也不改变参数。因此“可解率”作为这个采样分布上的总体
// 比例，只由算法与参数（含尺寸）决定，与种子无关；不同种子的实测
// 比例之差只是有限样本的抽样误差。完整论证见 artifacts/solvability/REPORT.md。
//
// 为保证跨 Go 版本逐位可复现，这里不用 math/rand，而用 SplitMix64
// （Steele, Lea & Flood 2014）。同一 seed 在任何 Go 版本上给出同一
// 随机数流，从而给出同一批关卡。
package levelgen

import "golevel/internal/model"

// Spec 是一组关卡的生成参数。W、H 指内部可走区域（不含外墙）。
type Spec struct {
	W, H      int
	Boxes     int
	WallP     float64
	Clearance int
	Seed      int64
}

// rng 是 SplitMix64 状态。零值不可用，须经 newRNG 初始化。
type rng struct{ state uint64 }

func newRNG(seed int64) *rng { return &rng{state: uint64(seed)} }

// next 返回 64 位输出。SplitMix64 的常量与步骤是固定的。
func (r *rng) next() uint64 {
	r.state += 0x9E3779B97F4A7C15
	z := r.state
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}

// float64 返回 [0,1) 上的均匀值，取输出的高 53 位。
func (r *rng) float64() float64 { return float64(r.next()>>11) / (1 << 53) }

// intn 返回 [0,n) 上的均匀整数；用拒绝采样消除取模偏差。
func (r *rng) intn(n int) int {
	if n <= 0 {
		panic("levelgen: intn 需 n>0")
	}
	un := uint64(n)
	limit := ^uint64(0) - (^uint64(0) % un)
	for {
		if v := r.next(); v < limit {
			return int(v % un)
		}
	}
}

// shuffle 做 Fisher–Yates 洗牌。
func (r *rng) shuffle(n int, swap func(i, j int)) {
	for i := n - 1; i > 0; i-- {
		swap(i, r.intn(i+1))
	}
}

// Random 用给定随机源生成一关；返回 nil 表示本次抽样放不下。
//
// 步骤完全确定：
//  1. 外圈实心墙，内区每格以 WallP 独立成墙；
//  2. 自由格需与任意墙（外墙或内墙）保持 Clearance 格距离；
//  3. 从自由格中无放回抽取 2K+1 格：前 K 为箱子，接着 K 为目标，
//     最后一格为玩家。
func (s Spec) Random(r *rng) *model.Level {
	rows, cols := s.H+2, s.W+2
	lv := &model.Level{
		Rows: rows, Cols: cols,
		Walls: make(map[model.Pos]bool),
		Goals: make(map[model.Pos]bool),
	}
	for r0 := 0; r0 < rows; r0++ {
		for c := 0; c < cols; c++ {
			p := model.Pos{R: r0, C: c}
			if r0 == 0 || c == 0 || r0 == rows-1 || c == cols-1 {
				lv.Walls[p] = true
				continue
			}
			if r.float64() < s.WallP {
				lv.Walls[p] = true
			}
		}
	}
	clearanceOK := func(p model.Pos) bool {
		for d := 1; d <= s.Clearance; d++ {
			if lv.Walls[model.Pos{R: p.R - d, C: p.C}] ||
				lv.Walls[model.Pos{R: p.R + d, C: p.C}] ||
				lv.Walls[model.Pos{R: p.R, C: p.C - d}] ||
				lv.Walls[model.Pos{R: p.R, C: p.C + d}] {
				return false
			}
		}
		return true
	}
	var free []model.Pos
	for r0 := 1; r0 < rows-1; r0++ {
		for c := 1; c < cols-1; c++ {
			p := model.Pos{R: r0, C: c}
			if lv.Walls[p] || !clearanceOK(p) {
				continue
			}
			free = append(free, p)
		}
	}
	if len(free) < 2*s.Boxes+1 {
		return nil
	}
	r.shuffle(len(free), func(i, j int) { free[i], free[j] = free[j], free[i] })
	lv.Boxes = append(lv.Boxes, free[:s.Boxes]...)
	for i := 0; i < s.Boxes; i++ {
		lv.Goals[free[s.Boxes+i]] = true
	}
	lv.Player = free[2*s.Boxes]
	return lv
}

// Generate 用 Spec.Seed 造一个独立随机源，连续产出 count 关。
// 放不下的抽样不占名额但消耗随机数；因此同 Spec 同 count 永远得到
// 同一批关卡。注意：同一种子配不同尺寸会共用随机数流前缀（见 REPORT）。
func (s Spec) Generate(count int) []*model.Level {
	r := newRNG(s.Seed)
	out := make([]*model.Level, 0, count)
	for len(out) < count {
		if lv := s.Random(r); lv != nil {
			out = append(out, lv)
		}
	}
	return out
}
