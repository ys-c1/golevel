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
	Dir    = deadlock.Dir
	Table  = deadlock.Table
)

const (
	Up    = deadlock.Up
	Down  = deadlock.Down
	Left  = deadlock.Left
	Right = deadlock.Right
)

var (
	ErrBadLevel   = model.ErrBadLevel
	ErrNoSolution = model.ErrNoSolution
)

// Options 是所有可调参数的唯一入口。
type Options struct {
	MaxBoxes    int  // 允许的最大箱子数，默认 8
	CheckCorner bool // 是否启用角落死锁剪枝，默认 true
	CheckTable  bool // 是否启用预计算死锁表剪枝，默认 true
}

// DefaultOptions 返回默认参数。
func DefaultOptions() Options {
	return Options{MaxBoxes: 8, CheckCorner: true, CheckTable: true}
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
	return search.SolveOpts(lv, opt.CheckTable)
}

// DeadlockTable 对关卡只按墙预计算死锁表，与箱子数量无关。
// 搜索时对每个箱子落点查一次即可，不必重算。
func DeadlockTable(lv *Level) *Table { return deadlock.Build(deadlock.WallsOf(lv)) }

// IsDeadSquare 查询某格是否为死锁位。会一起看四个推动方向，而不是只看邻墙。
func IsDeadSquare(lv *Level, p Pos) bool {
	return DeadlockTable(lv).Dead(p.R, p.C)
}

// CanPushFrom 查询某格能否沿 d 推动；方向不可用时该推动不成立。
func CanPushFrom(lv *Level, p Pos, d Dir) bool {
	return DeadlockTable(lv).CanPush(p.R, p.C, d)
}

// CornerCount 统计落在角落死锁位的箱子数。
func CornerCount(lv *Level, boxes [][2]int) int { return deadlock.CountCorner(lv, boxes) }

// TableDeadCount 统计死锁表中的空地死锁格数。
func TableDeadCount(lv *Level) int { return DeadlockTable(lv).DeadCount() }
