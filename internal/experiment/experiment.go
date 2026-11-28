// Package experiment 运行“可解率随种子变化”的抽样实验。
//
// 一个 Unit 是 (尺寸, 种子块) 交叉表的一格，对应一个独立的随机数流。
// 每个尺寸内用四个不同的种子各抽一批关卡，从而把“种子带来的差异”
// 与“尺寸带来的差异”分开。
package experiment

import (
	"runtime"
	"sync"

	"golevel/internal/levelgen"
	"golevel/internal/pushsolve"
)

// Unit 是实验的一个单元：一组生成参数、一个种子、要抽的关卡数。
type Unit struct {
	Size  string // 尺寸标签，如 "S"、"L"
	Block string // 种子块标签，如 "B1"
	Spec  levelgen.Spec
	Count int
}

// UnitResult 是一个单元的统计。
type UnitResult struct {
	Size     string
	Block    string
	Seed     int64
	Total    int // 参与统计的关卡数（不含 Unknown）
	Solvable int
	Unknown  int
	// LevelSolvable 逐关可解标记，按生成顺序；用于估计不同样本量下的区间。
	LevelSolvable []bool
	LevelUnknown  []bool
}

// Run 并行执行全部单元，返回顺序与输入一致。每个单元内部顺序执行，
// 保证同一随机数流下的关卡可逐关复现。
func Run(units []Unit) []UnitResult {
	out := make([]UnitResult, len(units))
	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.NumCPU())
	for i := range units {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int) {
			defer wg.Done()
			defer func() { <-sem }()
			out[i] = runUnit(units[i])
		}(i)
	}
	wg.Wait()
	return out
}

func runUnit(u Unit) UnitResult {
	levels := u.Spec.Generate(u.Count)
	res := UnitResult{
		Size:          u.Size,
		Block:         u.Block,
		Seed:          u.Spec.Seed,
		LevelSolvable: make([]bool, len(levels)),
		LevelUnknown:  make([]bool, len(levels)),
	}
	for i, lv := range levels {
		switch pushsolve.Solve(lv) {
		case pushsolve.Solvable:
			res.Solvable++
			res.Total++
			res.LevelSolvable[i] = true
		case pushsolve.Unsolvable:
			res.Total++
		case pushsolve.Unknown:
			res.Unknown++
			res.LevelUnknown[i] = true
		}
	}
	return res
}
