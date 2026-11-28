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

// FreezeTable 预计算卡死位置表。它与搜索期 Solve 内部使用的表同源：
// 两者都由 deadlock.Precompute 对每个非墙格调用 deadlock.Corner 生成，
// 因此预计算表与搜索判定严格一致，不会漏判。
func FreezeTable(lv *Level) map[Pos]bool { return deadlock.Precompute(lv) }
