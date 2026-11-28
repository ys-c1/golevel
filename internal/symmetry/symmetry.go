// Package symmetry 提供关卡与状态的左右镜像变换。
//
// 镜像变换 m 把列坐标 c 映射为 Cols-1-c，行坐标不变。它是一个对合：
// m(m(x)) = x，且保持推动次数与移动次数不变。
package symmetry

import (
	"golevel/internal/grid"
	"golevel/internal/model"
)

// Mirror 把关卡做左右镜像：行不变，列 c -> Cols-1-c。
func Mirror(lv *model.Level) *model.Level {
	out := &model.Level{
		Rows:   lv.Rows,
		Cols:   lv.Cols,
		Walls:  make(map[model.Pos]bool, len(lv.Walls)),
		Goals:  make(map[model.Pos]bool, len(lv.Goals)),
		Player: model.Pos{R: lv.Player.R, C: lv.Cols - 1 - lv.Player.C},
		Boxes:  make([]model.Pos, len(lv.Boxes)),
	}
	for p := range lv.Walls {
		out.Walls[model.Pos{R: p.R, C: lv.Cols - 1 - p.C}] = true
	}
	for p := range lv.Goals {
		out.Goals[model.Pos{R: p.R, C: lv.Cols - 1 - p.C}] = true
	}
	for i, b := range lv.Boxes {
		out.Boxes[i] = model.Pos{R: b.R, C: lv.Cols - 1 - b.C}
	}
	return out
}

// MirrorState 把搜索状态（玩家与箱子）做同样的左右镜像。
func MirrorState(lv *model.Level, player model.Pos, boxes [][2]int) (model.Pos, [][2]int) {
	mp := model.Pos{R: player.R, C: lv.Cols - 1 - player.C}
	mb := make([][2]int, len(boxes))
	for i, b := range boxes {
		mb[i] = [2]int{b[0], lv.Cols - 1 - b[1]}
	}
	return mp, mb
}

// MirrorLetter 对调左右方向字母，上下不变。
// u->u, d->d, l->r, r->l；其他字符原样返回。
func MirrorLetter(ch byte) byte {
	switch ch {
	case 'l':
		return 'r'
	case 'r':
		return 'l'
	default:
		return ch // u、d 及未知字符保持不变
	}
}

// MirrorPath 对整条移动/推动序列逐字母做左右对调，顺序不变。
func MirrorPath(path []string) []string {
	out := make([]string, len(path))
	for i, s := range path {
		b := []byte(s)
		for j, c := range b {
			b[j] = MirrorLetter(c)
		}
		out[i] = string(b)
	}
	return out
}

// Symmetric 判断关卡是否左右自对称，即镜像后与原关卡逐格相同。
func Symmetric(lv *model.Level) bool {
	return grid.Format(lv) == grid.Format(Mirror(lv))
}

// Canonical 返回关卡的规范化（canonical）文本与其镜像方向位。
//
// 取原关卡文本与镜像关卡文本中字典序较小者作为规范化键，方向位
// orient 为 0 表示原关卡即规范形，为 1 表示规范形是其镜像。
// 合并缓存必须按规范形重新哈希，镜像关卡与原关卡才能命中同一索引。
func Canonical(lv *model.Level) (text string, orient int) {
	a := grid.Format(lv)
	b := grid.Format(Mirror(lv))
	if a <= b {
		return a, 0
	}
	return b, 1
}
