package api

import (
	"sort"

	"golevel/internal/deadlock"
)

// CheckerFor 暴露判据给测试与实验程序，避免测试直接依赖 internal。
func CheckerFor(lv *Level, mode DeadlockMode) *deadlock.Checker {
	return deadlock.NewChecker(lv, mode)
}

// MakeState 把坐标列表转成按行列排序的 [2]int 切片，便于测试构造状态。
func MakeState(boxes []Pos) [][2]int {
	out := make([][2]int, len(boxes))
	for i, b := range boxes {
		out[i] = [2]int{b.R, b.C}
	}
	return MakeStateFromInts(out)
}

// MakeStateFromInts 把 [2]int 坐标切片排序，便于比较与作为 map 键。
func MakeStateFromInts(boxes [][2]int) [][2]int {
	out := make([][2]int, len(boxes))
	copy(out, boxes)
	sort.Slice(out, func(i, j int) bool {
		if out[i][0] != out[j][0] {
			return out[i][0] < out[j][0]
		}
		return out[i][1] < out[j][1]
	})
	return out
}
