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
	Stats  = search.Stats
)

var (
	ErrBadLevel   = model.ErrBadLevel
	ErrNoSolution = model.ErrNoSolution
)

// DeadlockMode 选择死锁判据。
type DeadlockMode = deadlock.Mode

const (
	// DeadlockOff 不剪枝，用于基线。
	DeadlockOff = deadlock.ModeOff
	// DeadlockCorner 只用角落死锁判据（默认，与历史行为一致）。
	DeadlockCorner = deadlock.ModeCorner
	// DeadlockStrong 采用版强判据：角落 + 带目标守卫的互顶箱，可证不误伤。
	DeadlockStrong = deadlock.ModeStrong
	// DeadlockStrongPlus 采用版强判据 + 死格判据。
	DeadlockStrongPlus = deadlock.ModeStrongPlus
	// DeadlockNaive 是互顶判据的朴素实现（把其余箱子都当固定障碍），仅用于复现剪枝过度。
	DeadlockNaive = deadlock.ModeNaive
	// DeadlockPairLiteral 是例会上提出的字面版强判据：存在互顶且都无方向的箱对即死锁，不看目标。
	DeadlockPairLiteral = deadlock.ModePair
	// DeadlockDeadSquare 只用死格判据，可用于说明死格与角落判决不重合。
	DeadlockDeadSquare = deadlock.ModeDeadSquare
)

// Options 是所有可调参数的唯一入口。
type Options struct {
	MaxBoxes    int          // 允许的最大箱子数，默认 8
	CheckCorner bool         // 是否启用角落死锁剪枝，默认 true
	Deadlock    DeadlockMode // 死锁判据，默认 DeadlockCorner
	DirOrder    []int        // 方向尝试顺序的置换，仅实验用，nil 为 u,d,l,r
	MaxExpanded int          // 展开上限，0 为不限；超过即按无解返回
	Forensics   bool         // 是否对被剪状态做续解取证，代价高，仅实验用
}

// DefaultOptions 返回默认参数。
func DefaultOptions() Options {
	return Options{MaxBoxes: 8, CheckCorner: true, Deadlock: DeadlockCorner}
}

func (o Options) validate(lv *model.Level) error {
	if len(lv.Boxes) > o.MaxBoxes {
		return fmt.Errorf("%w: 箱子=%d 上限=%d", ErrBadLevel, len(lv.Boxes), o.MaxBoxes)
	}
	switch o.Deadlock {
	case "", deadlock.ModeOff, deadlock.ModeCorner, deadlock.ModeStrong,
		deadlock.ModeStrongPlus, deadlock.ModeNaive, deadlock.ModePair, deadlock.ModeDeadSquare:
	default:
		return fmt.Errorf("%w: 未知死锁判据 %q", ErrBadLevel, o.Deadlock)
	}
	return nil
}

// Parse 解析文本关卡。
func Parse(text string) (*Level, error) { return grid.Parse(text) }

// Format 把关卡还原成文本。
func Format(lv *Level) string { return grid.Format(lv) }

// Solve 求最少推动次数的解。
func Solve(lv *Level, opt Options) (Result, error) {
	res, _, err := SolveStats(lv, opt)
	return res, err
}

// SolveStats 同 Solve，但额外返回搜索计数，供剪枝率实验用。
func SolveStats(lv *Level, opt Options) (Result, Stats, error) {
	if err := opt.validate(lv); err != nil {
		return Result{}, Stats{}, err
	}
	mode := opt.Deadlock
	if mode == "" {
		mode = deadlock.ModeCorner
	}
	if mode == deadlock.ModeCorner && !opt.CheckCorner {
		mode = deadlock.ModeOff
	}
	return search.SolveWith(lv, search.Options{
		Deadlock:    mode,
		DirOrder:    opt.DirOrder,
		MaxExpanded: opt.MaxExpanded,
		Forensics:   opt.Forensics,
	})
}

// CornerCount 统计落在角落死锁位的箱子数。
func CornerCount(lv *Level, boxes [][2]int) int { return deadlock.CountCorner(lv, boxes) }

// DeadSquares 返回本关卡的死格集合。
func DeadSquares(lv *Level) map[Pos]bool { return deadlock.DeadSquares(lv) }

// Replay 按解里的走法重放，返回逐步的关卡快照。
func Replay(lv *Level, res Result) ([]*Level, error) { return search.Replay(lv, res.Path) }
