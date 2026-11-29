package api

import (
	"fmt"
	"sort"
	"strings"

	"golevel/internal/search"
)

// LevelText 是一个命名关卡，供实验与测试引用。
type LevelText struct {
	Name string
	Text string
}

// ExperimentLevels 是四组用于剪枝率对照的关卡，箱数覆盖二、三、四三档。
//   - tunnel   2 箱：两侧箱房只由同一条窄隧道相通。箱子一旦贴着隧道入口互相顶住，
//     就算各自都还"能动"，也会把另一箱锁在房里；字面版强判据会把两箱
//     都已就位的完成态剪掉，朴素版会剪掉一条真实活路。
//   - wall2/3/4：同一块空房间，箱子与目标各一字排开，箱数依次为 2、3、4，
//     用来逐档观察剪枝率随箱数的变化。
//
// 四关都控制在 8x8 以内，使不剪枝 BFS 与可达枚举都能在测试里跑完。
var ExperimentLevels = []LevelText{
	{"tunnel", "########\n#      #\n#  ### #\n#   .. #\n#  ### #\n# $ $  #\n#  @   #\n########\n"},
	{"wall2", "#######\n#     #\n# $$  #\n#     #\n# ..  #\n#  @  #\n#######\n"},
	{"wall3", "#######\n#     #\n# $$$ #\n#     #\n# ... #\n#  @  #\n#######\n"},
	{"wall4", "#######\n#     #\n#$$$$ #\n#     #\n#.... #\n#  @  #\n#######\n"},
}

// TrialResult 是某一判据在一组关卡上的统计结果。
type TrialResult struct {
	Level    string
	Boxes    int
	Mode     DeadlockMode
	DirOrder []int
	Solved   bool
	Pushes   int
	Moves    int
	Stats    Stats
	Err      error
}

// PruneRate 返回被剪状态数与总扩展数之比。
func (t TrialResult) PruneRate() float64 { return t.Stats.PruneRate() }

// RunTrial 对一组关卡用指定判据与方向顺序各跑一次，按关卡顺序返回。
func RunTrial(levels []LevelText, opt Options) []TrialResult {
	out := make([]TrialResult, 0, len(levels))
	for _, lt := range levels {
		lv, err := Parse(lt.Text)
		if err != nil {
			out = append(out, TrialResult{Level: lt.Name, Mode: opt.Deadlock, DirOrder: opt.DirOrder, Err: err})
			continue
		}
		res, st, serr := SolveStats(lv, opt)
		out = append(out, TrialResult{
			Level: lt.Name, Boxes: len(lv.Boxes), Mode: opt.Deadlock, DirOrder: opt.DirOrder,
			Solved: serr == nil, Pushes: res.Pushes, Moves: res.Moves, Stats: st, Err: serr,
		})
	}
	return out
}

// BoxGroup 是按箱数归并后的一档统计。
type BoxGroup struct {
	Boxes      int
	Levels     int
	Expanded   int
	Pruned     int
	PrunedUniq int
	Rate       float64 // Pruned/Expanded
	RateUniq   float64 // PrunedUniq/Expanded
}

// GroupByBoxes 按箱数分档汇总剪枝率，档内把各关卡的分子分母分别相加。
func GroupByBoxes(levels []LevelText, opt Options) []BoxGroup {
	byBoxes := map[int]*BoxGroup{}
	for _, t := range RunTrial(levels, opt) {
		if t.Err != nil && t.Stats.Expanded == 0 {
			continue
		}
		g, ok := byBoxes[t.Boxes]
		if !ok {
			g = &BoxGroup{Boxes: t.Boxes}
			byBoxes[t.Boxes] = g
		}
		g.Levels++
		g.Expanded += t.Stats.Expanded
		g.Pruned += t.Stats.Pruned
		g.PrunedUniq += t.Stats.PrunedUniq
	}
	var order []int
	for n := range byBoxes {
		order = append(order, n)
	}
	sort.Ints(order)
	out := make([]BoxGroup, 0, len(order))
	for _, n := range order {
		g := byBoxes[n]
		if g.Expanded > 0 {
			g.Rate = float64(g.Pruned) / float64(g.Expanded)
			g.RateUniq = float64(g.PrunedUniq) / float64(g.Expanded)
		}
		out = append(out, *g)
	}
	return out
}

// Perms 返回四个方向下标的全排列，用于跑方向顺序带来的误差。
func Perms() [][]int {
	var out [][]int
	var rec func(cur, rest []int)
	rec = func(cur, rest []int) {
		if len(rest) == 0 {
			out = append(out, append([]int(nil), cur...))
			return
		}
		for i := range rest {
			nr := append(append([]int(nil), rest[:i]...), rest[i+1:]...)
			rec(append(cur, rest[i]), nr)
		}
	}
	rec(nil, []int{0, 1, 2, 3})
	sort.Slice(out, func(i, j int) bool {
		for k := range out[i] {
			if out[i][k] != out[j][k] {
				return out[i][k] < out[j][k]
			}
		}
		return false
	})
	return out
}

// RangeStat 是一组重复实验的极值与均值。
type RangeStat struct {
	Min, Max, Mean float64
}

// Spread 是极差，作为误差的一个数。
func (r RangeStat) Spread() float64 { return r.Max - r.Min }

// PruneRateRange 固定判据与关卡，遍历 24 种方向顺序。每种顺序把档内各关卡的
// 被剪数与扩展数分别相加，得到一个剪枝率；由此得到 24 个样本的 min/max/mean。
// 方向顺序只改同层展开次序，不改变最少推动次数，因此极差可作为剪枝率的实验误差。
func PruneRateRange(levels []LevelText, mode DeadlockMode) RangeStat {
	return pruneRateRange(levels, mode, false)
}

// PruneRateRangeUniq 同 PruneRateRange，但分子用去重后的被剪数。
func PruneRateRangeUniq(levels []LevelText, mode DeadlockMode) RangeStat {
	return pruneRateRange(levels, mode, true)
}

func pruneRateRange(levels []LevelText, mode DeadlockMode, uniq bool) RangeStat {
	var lo, hi, sum float64
	n := 0
	for _, p := range Perms() {
		opt := DefaultOptions()
		opt.Deadlock = mode
		opt.DirOrder = p
		expanded, pruned := 0, 0
		for _, t := range RunTrial(levels, opt) {
			expanded += t.Stats.Expanded
			if uniq {
				pruned += t.Stats.PrunedUniq
			} else {
				pruned += t.Stats.Pruned
			}
		}
		if expanded == 0 {
			continue
		}
		r := float64(pruned) / float64(expanded)
		if n == 0 || r < lo {
			lo = r
		}
		if n == 0 || r > hi {
			hi = r
		}
		sum += r
		n++
	}
	if n == 0 {
		return RangeStat{}
	}
	return RangeStat{Min: lo, Max: hi, Mean: sum / float64(n)}
}

// MistakenSolution 是一个被误剪的状态，附一条从它走到完成态的走法与最终推动次数。
type MistakenSolution struct {
	Level       string
	Mode        DeadlockMode
	Player      Pos
	Boxes       [][2]int
	Pushes      int
	Prefix      []string
	Suffix      []string
	FinalPushes int
	IsGoal      bool // 被剪时本身就是完成态
}

// FindMistakes 用取证模式跑一组关卡，返回每个被误剪状态（能找回续解）的记录。
func FindMistakes(levels []LevelText, mode DeadlockMode) []MistakenSolution {
	var out []MistakenSolution
	for _, lt := range levels {
		lv, err := Parse(lt.Text)
		if err != nil {
			continue
		}
		opt := DefaultOptions()
		opt.Deadlock = mode
		opt.Forensics = true
		_, st, _ := SolveStats(lv, opt)
		if ps := st.FirstPrunedSolution; ps != nil {
			out = append(out, MistakenSolution{
				Level: lt.Name, Mode: mode, Player: ps.Player, Boxes: ps.Boxes,
				Pushes: ps.Pushes, Prefix: ps.Path, FinalPushes: ps.Pushes, IsGoal: true,
			})
		}
		if mp := st.FirstMistakenPrune; mp != nil {
			out = append(out, MistakenSolution{
				Level: lt.Name, Mode: mode, Player: mp.Player, Boxes: mp.Boxes,
				Pushes: mp.Pushes, Prefix: mp.Prefix, Suffix: mp.Suffix, FinalPushes: mp.FinalPushes,
			})
		}
	}
	return out
}

// PairOnlyWitness 是一个"角落判据判不判、互顶判据判死"的可达状态。
type PairOnlyWitness struct {
	Level  string
	Boxes  [][2]int
	Solved bool // 该状态是否恰好是完成态
}

// PairOnlyWitnesses 在可达状态里找角落判据不判、带守卫互顶判据判死的状态，
// 用来支撑"强判据严强于角落判据"这一结论。solvedBoxes 判断布局是否完成。
func PairOnlyWitnesses(levels []LevelText) []PairOnlyWitness {
	var out []PairOnlyWitness
	for _, lt := range levels {
		lv, err := Parse(lt.Text)
		if err != nil {
			continue
		}
		corner := CheckerFor(lv, DeadlockCorner)
		strong := CheckerFor(lv, DeadlockStrong)
		for _, boxes := range reachableBoxLayouts(lv) {
			if strong.Dead(boxes) && !corner.Dead(boxes) {
				out = append(out, PairOnlyWitness{Level: lt.Name, Boxes: boxes, Solved: solvedLayout(lv, boxes)})
			}
		}
	}
	return out
}

func solvedLayout(lv *Level, boxes [][2]int) bool {
	for _, b := range boxes {
		if !lv.Goals[Pos{R: b[0], C: b[1]}] {
			return false
		}
	}
	return true
}

// reachableBoxLayouts 用不剪枝 BFS 枚举关卡可达的箱子布局（按玩家位置与布局去重）。
func reachableBoxLayouts(lv *Level) [][][2]int {
	type node struct {
		player Pos
		boxes  [][2]int
	}
	start := MakeState(lv.Boxes)
	key := func(p Pos, boxes [][2]int) string {
		return fmt.Sprintf("%d,%d|%v", p.R, p.C, MakeStateFromInts(boxes))
	}
	seen := map[string]bool{key(lv.Player, start): true}
	queue := []node{{lv.Player, start}}
	var out [][][2]int
	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	boxAt := func(boxes [][2]int, p Pos) int {
		for i, b := range boxes {
			if b[0] == p.R && b[1] == p.C {
				return i
			}
		}
		return -1
	}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		out = append(out, cur.boxes)
		for _, d := range dirs {
			np := Pos{R: cur.player.R + d[0], C: cur.player.C + d[1]}
			if np.R < 0 || np.C < 0 || np.R >= lv.Rows || np.C >= lv.Cols || lv.Walls[np] {
				continue
			}
			boxes := append([][2]int(nil), cur.boxes...)
			if idx := boxAt(boxes, np); idx >= 0 {
				bp := Pos{R: np.R + d[0], C: np.C + d[1]}
				if bp.R < 0 || bp.C < 0 || bp.R >= lv.Rows || bp.C >= lv.Cols || lv.Walls[bp] || boxAt(boxes, bp) >= 0 {
					continue
				}
				boxes[idx] = [2]int{bp.R, bp.C}
			}
			if k := key(np, boxes); !seen[k] {
				seen[k] = true
				queue = append(queue, node{np, boxes})
			}
		}
	}
	return out
}

// PathText 把走法拼成一行，便于粘贴复现。
func PathText(path []string) string { return strings.Join(path, "") }

func searchReplay(lv *Level, path []string) ([]*Level, error) { return search.Replay(lv, path) }

// TraceStep 是重放走法时的一步快照。
type TraceStep struct {
	Index  int
	Dir    string
	Pushes int
	Level  *Level
}

// Trace 重放走法，返回逐步快照与累计推箱次数。
func Trace(lv *Level, path []string) ([]TraceStep, error) {
	snaps, err := searchReplay(lv, path)
	if err != nil {
		return nil, err
	}
	out := make([]TraceStep, 0, len(snaps))
	pushes := 0
	for i, s := range snaps {
		if i > 0 {
			if !samePositions(snaps[i-1].Boxes, s.Boxes) {
				pushes++
			}
			out = append(out, TraceStep{Index: i, Dir: path[i-1], Pushes: pushes, Level: s})
			continue
		}
		out = append(out, TraceStep{Index: 0, Level: s})
	}
	return out, nil
}

func samePositions(a, b []Pos) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Solved 判断一个关卡快照是否已完成（所有箱子都在目标上）。
func Solved(lv *Level) bool {
	if len(lv.Boxes) != len(lv.Goals) {
		return false
	}
	for _, b := range lv.Boxes {
		if !lv.Goals[b] {
			return false
		}
	}
	return true
}
