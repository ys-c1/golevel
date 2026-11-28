// Package symmetry 处理关卡在二面体群 D4 下的等价变换。
//
// D4 共 8 个元素：4 个旋转（0°、90°、180°、270°）与 4 个镜像
// （左右、上下、主对角、副对角）。把 8 个变换逐个作用在关卡上，
// 作用后与原关卡逐格相同的变换构成稳定子；其余变换把关卡送到同一
// 等价类的其他成员。轨道大小与稳定子大小满足 |G| = |Orbit|·|Stab|。
package symmetry

import (
	"sort"
	"strconv"
	"strings"

	"golevel/internal/model"
)

// Transform 是 D4 的一个元素。
type Transform int

const (
	Identity       Transform = iota // 恒等
	Rot90                           // 顺时针 90°
	Rot180                          // 180°
	Rot270                          // 顺时针 270°（即逆时针 90°）
	MirrorLR                        // 左右镜像：列 c -> Cols-1-c
	MirrorTB                        // 上下镜像：行 r -> Rows-1-r
	MirrorDiag                      // 主对角镜像：转置 (r,c) -> (c,r)
	MirrorAntiDiag                  // 副对角镜像：(r,c) -> (Cols-1-c, Rows-1-r)
)

// All 按固定顺序列出全部 8 个变换。
var All = [...]Transform{
	Identity, Rot90, Rot180, Rot270,
	MirrorLR, MirrorTB, MirrorDiag, MirrorAntiDiag,
}

// MirrorsOnly 只含恒等与 4 个镜像，用于演示“只验镜像”漏掉了旋转。
var MirrorsOnly = [...]Transform{Identity, MirrorLR, MirrorTB, MirrorDiag, MirrorAntiDiag}

// RotationsOnly 只含 4 个旋转，用于演示“只验旋转”漏掉了镜像。
var RotationsOnly = [...]Transform{Identity, Rot90, Rot180, Rot270}

func (t Transform) String() string {
	switch t {
	case Identity:
		return "id"
	case Rot90:
		return "rot90"
	case Rot180:
		return "rot180"
	case Rot270:
		return "rot270"
	case MirrorLR:
		return "mirror-LR"
	case MirrorTB:
		return "mirror-TB"
	case MirrorDiag:
		return "mirror-diag"
	case MirrorAntiDiag:
		return "mirror-antidiag"
	}
	return "unknown"
}

// IsRotation 报告 t 是否为旋转（含恒等元）。
func (t Transform) IsRotation() bool {
	return t == Identity || t == Rot90 || t == Rot180 || t == Rot270
}

// MapPos 把源网格（rows 行 cols 列）中的坐标 p 映到变换后的坐标，
// 同时返回变换后网格的行列数。转置类变换会交换行列。
func MapPos(t Transform, rows, cols int, p model.Pos) (q model.Pos, outRows, outCols int) {
	switch t {
	case Identity:
		return p, rows, cols
	case Rot90:
		return model.Pos{R: p.C, C: rows - 1 - p.R}, cols, rows
	case Rot180:
		return model.Pos{R: rows - 1 - p.R, C: cols - 1 - p.C}, rows, cols
	case Rot270:
		return model.Pos{R: cols - 1 - p.C, C: p.R}, cols, rows
	case MirrorLR:
		return model.Pos{R: p.R, C: cols - 1 - p.C}, rows, cols
	case MirrorTB:
		return model.Pos{R: rows - 1 - p.R, C: p.C}, rows, cols
	case MirrorDiag:
		return model.Pos{R: p.C, C: p.R}, cols, rows
	case MirrorAntiDiag:
		return model.Pos{R: cols - 1 - p.C, C: rows - 1 - p.R}, cols, rows
	}
	panic("symmetry: 未知变换")
}

// Apply 把变换作用到整个关卡，返回新关卡（不修改入参）。
func Apply(lv *model.Level, t Transform) *model.Level {
	_, outRows, outCols := MapPos(t, lv.Rows, lv.Cols, model.Pos{})
	out := &model.Level{
		Rows:  outRows,
		Cols:  outCols,
		Walls: make(map[model.Pos]bool, len(lv.Walls)),
		Goals: make(map[model.Pos]bool, len(lv.Goals)),
	}
	for p := range lv.Walls {
		q, _, _ := MapPos(t, lv.Rows, lv.Cols, p)
		out.Walls[q] = true
	}
	for p := range lv.Goals {
		q, _, _ := MapPos(t, lv.Rows, lv.Cols, p)
		out.Goals[q] = true
	}
	q, _, _ := MapPos(t, lv.Rows, lv.Cols, lv.Player)
	out.Player = q
	out.Boxes = make([]model.Pos, len(lv.Boxes))
	for i, b := range lv.Boxes {
		q, _, _ := MapPos(t, lv.Rows, lv.Cols, b)
		out.Boxes[i] = q
	}
	sort.Slice(out.Boxes, func(i, j int) bool {
		if out.Boxes[i].R != out.Boxes[j].R {
			return out.Boxes[i].R < out.Boxes[j].R
		}
		return out.Boxes[i].C < out.Boxes[j].C
	})
	return out
}

// Equal 判断两个关卡是否逐格相同（行列、墙、目标、箱子、玩家都一致）。
func Equal(a, b *model.Level) bool {
	if a.Rows != b.Rows || a.Cols != b.Cols || a.Player != b.Player {
		return false
	}
	if len(a.Boxes) != len(b.Boxes) || len(a.Walls) != len(b.Walls) || len(a.Goals) != len(b.Goals) {
		return false
	}
	for p := range a.Walls {
		if !b.Walls[p] {
			return false
		}
	}
	for p := range a.Goals {
		if !b.Goals[p] {
			return false
		}
	}
	return sameBoxes(a.Boxes, b.Boxes)
}

// sameBoxes 比较两个箱子集合是否相同，不依赖顺序。
func sameBoxes(a, b []model.Pos) bool {
	if len(a) != len(b) {
		return false
	}
	set := make(map[model.Pos]bool, len(a))
	for _, p := range a {
		set[p] = true
	}
	for _, p := range b {
		if !set[p] {
			return false
		}
	}
	return true
}

// Key 把关卡编码成可比较的字符串，行列数写进前缀。
// 每格用一位字符表示位掩码：1=墙 2=目标 4=箱子 8=玩家。
func Key(lv *model.Level) string {
	box := make(map[model.Pos]bool, len(lv.Boxes))
	for _, b := range lv.Boxes {
		box[b] = true
	}
	var sb strings.Builder
	sb.WriteString(strconv.Itoa(lv.Rows))
	sb.WriteByte('x')
	sb.WriteString(strconv.Itoa(lv.Cols))
	sb.WriteByte(':')
	for r := 0; r < lv.Rows; r++ {
		for c := 0; c < lv.Cols; c++ {
			p := model.Pos{R: r, C: c}
			var v byte
			if lv.Walls[p] {
				v |= 1
			}
			if lv.Goals[p] {
				v |= 2
			}
			if box[p] {
				v |= 4
			}
			if p == lv.Player {
				v |= 8
			}
			sb.WriteByte('a' + v)
		}
	}
	return sb.String()
}

// Images 返回 8 个变换作用后的关卡，顺序与 All 一致。
func Images(lv *model.Level) []*model.Level {
	out := make([]*model.Level, 0, len(All))
	for _, t := range All {
		out = append(out, Apply(lv, t))
	}
	return out
}

// DistinctCount 统计 transforms 作用后得到的互不相同的关卡数。
// 对全部 8 个变换而言，这就是轨道大小。
func DistinctCount(lv *model.Level, transforms []Transform) int {
	seen := make(map[string]bool, len(transforms))
	for _, t := range transforms {
		seen[Key(Apply(lv, t))] = true
	}
	return len(seen)
}

// OrbitSize 是关卡在 D4 下的轨道大小，即 8 个变换后互不相同的关卡数。
func OrbitSize(lv *model.Level) int { return DistinctCount(lv, All[:]) }

// Stabilizer 返回把关卡映回自身的全部变换，恒等元总在其中。
func Stabilizer(lv *model.Level) []Transform {
	var out []Transform
	for _, t := range All {
		if Equal(Apply(lv, t), lv) {
			out = append(out, t)
		}
	}
	return out
}

// StabilizerWithin 只检查 subset 里的变换，返回其中把关卡映回自身的那些。
// subset 必须是 All 的子集，返回顺序沿用 subset 的顺序。
func StabilizerWithin(lv *model.Level, subset []Transform) []Transform {
	out := make([]Transform, 0, len(subset))
	for _, t := range subset {
		if Equal(Apply(lv, t), lv) {
			out = append(out, t)
		}
	}
	return out
}

// Canonical 返回整条轨道上字典序最小的编码，可作为等价类的代表。
func Canonical(lv *model.Level) string {
	best := Key(Apply(lv, Identity))
	for _, t := range All {
		k := Key(Apply(lv, t))
		if k < best {
			best = k
		}
	}
	return best
}

// DedupRatio 是 8 个变换副本中去重后可省去的比例：1 - 轨道大小/8。
func DedupRatio(lv *model.Level) float64 {
	return 1 - float64(OrbitSize(lv))/float64(len(All))
}

// Orbits 把一组关卡按 Canonical 编码分组，返回各等价类的成员下标。
// 顺序按首次出现；组内下标升序。
func Orbits(levels []*model.Level) [][]int {
	index := make(map[string]int, len(levels))
	var out [][]int
	for i, lv := range levels {
		k := Canonical(lv)
		j, ok := index[k]
		if !ok {
			index[k] = len(out)
			out = append(out, []int{i})
			continue
		}
		out[j] = append(out[j], i)
	}
	return out
}
