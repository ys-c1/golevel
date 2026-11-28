// Package api 是 golevel 的对外入口。
package api

import (
	"fmt"

	"golevel/internal/deadlock"
	"golevel/internal/grid"
	"golevel/internal/model"
	"golevel/internal/search"
	"golevel/internal/symmetry"
)

// 类型别名。
type (
	Pos    = model.Pos
	Level  = model.Level
	Result = search.Result
)

var (
	ErrBadLevel   = model.ErrBadLevel
	ErrNoSolution = model.ErrNoSolution
)

// Options 是所有可调参数的唯一入口。
type Options struct {
	MaxBoxes    int  // 允许的最大箱子数，默认 8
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

// StabilizerSize 返回把关卡映回自身的 D4 变换个数，取值为 1、2、4 或 8。
func StabilizerSize(lv *Level) int { return len(symmetry.Stabilizer(lv)) }

// OrbitSize 返回关卡在 8 个 D4 变换下的不同像个数，恒有 OrbitSize*StabilizerSize = 8。
func OrbitSize(lv *Level) int { return symmetry.OrbitSize(lv) }

// CanonicalKey 返回关卡所在等价类的规范编码，编码相同即同一关。
func CanonicalKey(lv *Level) string { return symmetry.Canonical(lv) }
