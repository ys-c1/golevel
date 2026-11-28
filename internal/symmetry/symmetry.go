// Package symmetry 实现关卡在二面体群 D4（四个旋转与四个镜像，共 8 个变换）
// 下的等价判定、稳定子与轨道计算。
//
// 轨道—稳定子定理：对任一关卡 x，其轨道大小（去重后等价类大小）满足
//
//	|Orb(x)| · |Stab(x)| = |D4| = 8
//
// D4 的子群阶只能整除 8，故稳定子大小 |Stab(x)| ∈ {1,2,4,8}，
// 对应等价类大小 |Orb(x)| ∈ {8,4,2,1}，不存在其他取值。
// 对 D4 封闭的原始集合（含 N 个关卡），去重后等价类数 M 满足
//
//	M = Σ_x 1/|Orb(x)| = (1/8) Σ_x |Stab(x)|，  故 N/8 ≤ M ≤ N，
//
// 折算比例 M/N ∈ [1/8, 1]：下界在全部关卡无自对称时取到，
// 上界在全部关卡完全自对称（每个等价类只含自身）时取到。
package symmetry

import (
	"sort"

	"golevel/internal/grid"
	"golevel/internal/model"
)

// Kind 标记一个变换是否交换行列方向（90°/270° 旋转与两条对角线反射会交换宽高）。
type Kind struct {
	Name    string
	SwapDim bool
	Map     func(r, c, rows, cols int) (int, int)
}

// D4 的八个元素：恒等、三个旋转、两个轴向镜像、两个对角线镜像。
var D4 = [8]Kind{
	{Name: "identity", SwapDim: false, Map: func(r, c, _, _ int) (int, int) { return r, c }},
	{Name: "rot90", SwapDim: true, Map: func(r, c, rows, _ int) (int, int) { return c, rows - 1 - r }},
	{Name: "rot180", SwapDim: false, Map: func(r, c, rows, cols int) (int, int) { return rows - 1 - r, cols - 1 - c }},
	{Name: "rot270", SwapDim: true, Map: func(r, c, _, cols int) (int, int) { return cols - 1 - c, r }},
	{Name: "flipHorizontal", SwapDim: false, Map: func(r, c, rows, _ int) (int, int) { return rows - 1 - r, c }},
	{Name: "flipVertical", SwapDim: false, Map: func(r, c, _, cols int) (int, int) { return r, cols - 1 - c }},
	{Name: "transpose", SwapDim: true, Map: func(r, c, _, _ int) (int, int) { return c, r }},
	{Name: "antiTranspose", SwapDim: true, Map: func(r, c, rows, cols int) (int, int) { return cols - 1 - c, rows - 1 - r }},
}

// Apply 对关卡施加指定 D4 变换，返回新关卡（宽高随变换相应交换）。
func Apply(lv *model.Level, k Kind) *model.Level {
	out := &model.Level{
		Walls: map[model.Pos]bool{},
		Goals: map[model.Pos]bool{},
	}
	if k.SwapDim {
		out.Rows, out.Cols = lv.Cols, lv.Rows
	} else {
		out.Rows, out.Cols = lv.Rows, lv.Cols
	}
	mapPos := func(p model.Pos) model.Pos {
		nr, nc := k.Map(p.R, p.C, lv.Rows, lv.Cols)
		return model.Pos{R: nr, C: nc}
	}
	for p := range lv.Walls {
		out.Walls[mapPos(p)] = true
	}
	for p := range lv.Goals {
		out.Goals[mapPos(p)] = true
	}
	out.Player = mapPos(lv.Player)
	out.Boxes = make([]model.Pos, len(lv.Boxes))
	for i, p := range lv.Boxes {
		out.Boxes[i] = mapPos(p)
	}
	sort.Slice(out.Boxes, func(i, j int) bool {
		if out.Boxes[i].R != out.Boxes[j].R {
			return out.Boxes[i].R < out.Boxes[j].R
		}
		return out.Boxes[i].C < out.Boxes[j].C
	})
	return out
}

// Canonical 返回关卡在 D4 下的规范化键：八个变换文本中字典序最小者。
// 同属一个等价类的关卡必然得到相同的键。
func Canonical(lv *model.Level) string {
	key := grid.Format(lv)
	for _, k := range D4[1:] {
		if s := grid.Format(Apply(lv, k)); s < key {
			key = s
		}
	}
	return key
}

// StabilizerSize 返回稳定子大小，即 D4 中使关卡变换后与自身完全相同的元素数，
// 取值只可能是 1、2、4、8。
func StabilizerSize(lv *model.Level) int {
	base := grid.Format(lv)
	n := 1 // 恒等变换必然在稳定子中
	for _, k := range D4[1:] {
		if grid.Format(Apply(lv, k)) == base {
			n++
		}
	}
	return n
}

// OrbitSize 返回等价类（轨道）大小，按轨道—稳定子定理为 8/|Stab|，
// 取值只可能是 8、4、2、1。
func OrbitSize(lv *model.Level) int {
	return 8 / StabilizerSize(lv)
}

// IsSelfSymmetric 判断关卡是否自对称，即稳定子中含有非恒等变换（轨道小于 8）。
func IsSelfSymmetric(lv *model.Level) bool {
	return StabilizerSize(lv) > 1
}

// Orbit 返回关卡轨道中互不相同的全部关卡，结果对 D4 封闭。
func Orbit(lv *model.Level) []*model.Level {
	seen := map[string]bool{}
	var out []*model.Level
	for _, k := range D4 {
		t := Apply(lv, k)
		if s := grid.Format(t); !seen[s] {
			seen[s] = true
			out = append(out, t)
		}
	}
	return out
}

// DedupCount 按 D4 等价类对关卡集合去重，返回去重后的等价类数量。
func DedupCount(levels []*model.Level) int {
	seen := map[string]bool{}
	for _, lv := range levels {
		seen[Canonical(lv)] = true
	}
	return len(seen)
}
