// Package mirror 实现关卡的左右镜像变换与状态的规范化表示。
//
// 记网格为 G = {0..Rows-1} x {0..Cols-1}，镜像映射
//
//	sigma(r, c) = (r, Cols-1-c)
//
// 是 G 上的对合（sigma . sigma = id）。把它同时作用到墙集、目标集、
// 玩家与箱子上，就得到镜像关卡与镜像状态。引理与证明见 REPORT.md。
package mirror

import (
	"sort"

	"golevel/internal/model"
)

// Flip 把坐标映到其左右镜像位置。
func Flip(lv *model.Level, p model.Pos) model.Pos {
	return model.Pos{R: p.R, C: lv.Cols - 1 - p.C}
}

// Level 返回整关的镜像：墙与目标集逐点取镜像，玩家与箱子同样映射。
func Level(lv *model.Level) *model.Level {
	out := &model.Level{
		Rows:   lv.Rows,
		Cols:   lv.Cols,
		Walls:  make(map[model.Pos]bool, len(lv.Walls)),
		Goals:  make(map[model.Pos]bool, len(lv.Goals)),
		Player: Flip(lv, lv.Player),
	}
	for p := range lv.Walls {
		out.Walls[Flip(lv, p)] = true
	}
	for p := range lv.Goals {
		out.Goals[Flip(lv, p)] = true
	}
	for _, b := range lv.Boxes {
		out.Boxes = append(out.Boxes, Flip(lv, b))
	}
	sort.Slice(out.Boxes, func(i, j int) bool {
		if out.Boxes[i].R != out.Boxes[j].R {
			return out.Boxes[i].R < out.Boxes[j].R
		}
		return out.Boxes[i].C < out.Boxes[j].C
	})
	return out
}

// SelfMirror 判断关卡是否在左右镜像下不变，即 sigma(L) = L。
// 墙集与目标集都必须关于中轴对称；玩家与箱子的初值无关。
func SelfMirror(lv *model.Level) bool {
	for p := range lv.Walls {
		if !lv.Walls[Flip(lv, p)] {
			return false
		}
	}
	for p := range lv.Goals {
		if !lv.Goals[Flip(lv, p)] {
			return false
		}
	}
	return true
}

// Boxes 返回箱子坐标逐个镜像并按字典序排序后的结果。
func Boxes(lv *model.Level, boxes [][2]int) [][2]int {
	out := make([][2]int, len(boxes))
	for i, b := range boxes {
		out[i] = [2]int{b[0], lv.Cols - 1 - b[1]}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i][0] != out[j][0] {
			return out[i][0] < out[j][0]
		}
		return out[i][1] < out[j][1]
	})
	return out
}

// rawKey 是状态的字节编码：箱子先排序，再与玩家坐标拼接。
func rawKey(p model.Pos, boxes [][2]int) string {
	sorted := make([][2]int, len(boxes))
	copy(sorted, boxes)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i][0] != sorted[j][0] {
			return sorted[i][0] < sorted[j][0]
		}
		return sorted[i][1] < sorted[j][1]
	})
	buf := make([]byte, 0, 3+len(sorted)*2)
	buf = append(buf, byte(p.R), byte(p.C), 0)
	for _, b := range sorted {
		buf = append(buf, byte(b[0]), byte(b[1]))
	}
	return string(buf)
}

// Canon 返回状态的规范化键，每个状态只计算一次，之后直接哈希入索引。
//
// 关卡自镜像时，s 与 sigma(s) 等价，取两者编码的较小者作为等价类代表；
// 否则镜像落在另一关的状态空间里，类退化为单点，规范键即状态自身编码。
func Canon(lv *model.Level, selfMirror bool, p model.Pos, boxes [][2]int) string {
	k := rawKey(p, boxes)
	if !selfMirror {
		return k
	}
	mk := rawKey(Flip(lv, p), Boxes(lv, boxes))
	if mk < k {
		return mk
	}
	return k
}
