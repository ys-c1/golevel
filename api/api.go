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
	Pos        = model.Pos
	Level      = model.Level
	Result     = search.Result
	Stats      = search.Stats
	BatchStats = search.BatchStats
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

// SolveWithStats 求最少推动次数的解，并返回搜索状态数等统计。
func SolveWithStats(lv *Level, opt Options) (Result, Stats, error) {
	if err := opt.validate(lv); err != nil {
		return Result{}, Stats{}, err
	}
	return search.SolveWithStats(lv)
}

// MirrorLevel 返回关卡的左右镜像。
func MirrorLevel(lv *Level) *Level { return symmetry.Mirror(lv) }

// MirrorPath 把移动/推动序列逐字母左右对调（l<->r，u/d 不变）。
func MirrorPath(path []string) []string { return symmetry.MirrorPath(path) }

// MirrorSymmetric 判断关卡是否左右自对称；自对称关卡镜像合并无收益。
func MirrorSymmetric(lv *Level) bool { return symmetry.Symmetric(lv) }

// Replay 从初始状态复放移动序列，返回终态玩家、箱子与推动次数。
func Replay(lv *Level, path []string) (Pos, [][2]int, int, error) {
	return search.Replay(lv, path)
}

// CanonicalBatch 是按左右镜像规范形合并的批求解器。
type CanonicalBatch = search.CanonicalBatch

// NewCanonicalBatch 创建按镜像合并的批求解器。
func NewCanonicalBatch() *CanonicalBatch { return search.NewCanonicalBatch() }

// CornerCount 统计落在角落死锁位的箱子数。
func CornerCount(lv *Level, boxes [][2]int) int { return deadlock.CountCorner(lv, boxes) }
