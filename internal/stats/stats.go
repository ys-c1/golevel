// Package stats 提供比例区间与独立性检验，供可解率实验使用。
package stats

import "math"

// Z95 是 95% 置信水平对应的双侧正态分位数。
const Z95 = 1.959963984540054

// Wilson 返回二项比例 k/n 的 Wilson 得分区间。
// 相比正态近似，它在比例接近 0 或 1、样本较小时仍给出落在 [0,1] 内
// 且覆盖率更接近名义水平的区间。
func Wilson(k, n int, z float64) (lo, hi float64) {
	if n <= 0 {
		return 0, 1
	}
	p := float64(k) / float64(n)
	nf := float64(n)
	z2 := z * z
	denom := 1 + z2/nf
	center := (p + z2/(2*nf)) / denom
	half := (z / denom) * math.Sqrt(p*(1-p)/nf+z2/(4*nf*nf))
	lo = center - half
	hi = center + half
	if lo < 0 {
		lo = 0
	}
	if hi > 1 {
		hi = 1
	}
	return lo, hi
}

// Width 是区间宽度。
func Width(lo, hi float64) float64 { return hi - lo }

// ChiSquareSF 返回卡方分布的上尾概率 P(X >= x)，自由度 df。
func ChiSquareSF(x float64, df int) float64 {
	if x <= 0 {
		return 1
	}
	if df <= 0 {
		return math.NaN()
	}
	return regGammaQ(float64(df)/2, x/2)
}

// regGammaQ 是正则化上不完全伽马函数 Q(a,x)=Γ(a,x)/Γ(a)。
// 采用级数（x<a+1）与连分式（x>=a+1）两段，见 Numerical Recipes 6.2。
func regGammaQ(a, x float64) float64 {
	if x < 0 || a <= 0 {
		return math.NaN()
	}
	if x == 0 {
		return 1
	}
	if x < a+1 {
		return 1 - regGammaPseries(a, x)
	}
	return regGammaQcf(a, x)
}

func regGammaPseries(a, x float64) float64 {
	sum := 1 / a
	term := sum
	ap := a
	for n := 0; n < 1000; n++ {
		ap++
		term *= x / ap
		sum += term
		if math.Abs(term) < math.Abs(sum)*1e-15 {
			break
		}
	}
	return sum * math.Exp(-x+a*math.Log(x)-lgamma(a))
}

func regGammaQcf(a, x float64) float64 {
	const tiny = 1e-300
	b := x + 1 - a
	c := 1 / tiny
	d := 1 / b
	h := d
	for i := 1; i <= 1000; i++ {
		an := -float64(i) * (float64(i) - a)
		b += 2
		d = an*d + b
		if math.Abs(d) < tiny {
			d = tiny
		}
		c = b + an/c
		if math.Abs(c) < tiny {
			c = tiny
		}
		d = 1 / d
		del := d * c
		h *= del
		if math.Abs(del-1) < 1e-15 {
			break
		}
	}
	return math.Exp(-x+a*math.Log(x)-lgamma(a)) * h
}

func lgamma(x float64) float64 {
	v, _ := math.Lgamma(x)
	return v
}

// TwoProportionZ 返回两比例之差 (p1-p2) 的 z 统计量与双侧 p 值。
func TwoProportionZ(k1, n1, k2, n2 int) (z, p float64) {
	if n1 == 0 || n2 == 0 {
		return 0, 1
	}
	p1 := float64(k1) / float64(n1)
	p2 := float64(k2) / float64(n2)
	pool := float64(k1+k2) / float64(n1+n2)
	se := math.Sqrt(pool * (1 - pool) * (1/float64(n1) + 1/float64(n2)))
	if se == 0 {
		return 0, 1
	}
	z = (p1 - p2) / se
	p = 2 * (1 - normCDF(math.Abs(z)))
	return z, p
}

func normCDF(x float64) float64 { return 0.5 * (1 + math.Erf(x/math.Sqrt2)) }
