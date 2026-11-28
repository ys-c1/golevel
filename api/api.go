// Package api 是 golevel 的对外入口。
package api

import (
	"fmt"

	"golevel/internal/deadlock"
	"golevel/internal/grid"
	"golevel/internal/model"
	"golevel/internal/search"
)

// 类型别名。
type (
	Pos     = model.Pos
	Level   = model.Level
	Result  = search.Result
)

var (
	ErrBadLevel   = model.ErrBadLevel
	ErrNoSolution = model.ErrNoSolution
)

// Options 是所有可调参数的唯一入口。
type Options struct {
	MaxBoxes int  // 允许的最大箱子数，默认 8
	CheckCorner bool // 是否启用角落死锁剪枝，默认 true
}

// DefaultOptions 返回默认参数。
func DefaultOptions() Options {
	return Options{MaxBoxes: 8, CheckCorner: true}
}

func (o Options) validate(lv *model.Level) error {
	if len(lv.Boxes) > o.MaxBoxes {
		return fmt.Errorf("%w: 箱子=%d 上限=%d", ErrBadLevel, len(lv.Boxes), o.MaxBoxes)
	}
	return nil
}

// Parse 解析文本关卡。
func Parse(text string) (*Level, error) { return grid.Parse(text) }

// Format 把关卡还原成文本。
func Format(lv *Level) string { return grid.Format(lv) }

// Solve 求最少推动次数的解。
func Solve(lv *Level, opt Options) (Result, error) {
	if err := opt.validate(lv); err != nil {
		return Result{}, err
	}
	return search.Solve(lv)
}

// CornerCount 统计落在角落死锁位的箱子数。
func CornerCount(lv *Level, boxes [][2]int) int { return deadlock.CountCorner(lv, boxes) }

// FrozenPairs 列出所有被冻结箱判据判为死锁的箱对。
func FrozenPairs(lv *Level, boxes [][2]int) [][2]Pos { return deadlock.FindFrozen(lv, boxes) }

// JammedPairs 列出所有被顶死判据（两箱可移动方向集合的交为空）判出的箱对。
func JammedPairs(lv *Level, boxes [][2]int) [][2]Pos { return deadlock.FindJammed(lv, boxes) }

// MovableDirs 返回箱子的可移动方向集合，方向以 (dR, dC) 表示。
func MovableDirs(lv *Level, p Pos, boxes map[Pos]bool) [][2]int {
	return deadlock.MovableDirs(lv, p, boxes)
}
