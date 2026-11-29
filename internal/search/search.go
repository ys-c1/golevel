// Package search 用广度优先找最少推动次数的解。
package search

import (
	"fmt"
	"sort"

	"golevel/internal/deadlock"
	"golevel/internal/grid"
	"golevel/internal/model"
)

// Result 是求解结果。
type Result struct {
	Pushes int
	Moves  int
	Path   []string
}

// Stats 是一次搜索的计数。剪枝率按 Pruned/Expanded 计；PrunedUniq 是按箱子布局
// 去重后的被剪数，PruneRateUniq 用它作分子。Generated 是全部后继候选数，
// 含被死锁判据剪掉的那些，作对照用。
type Stats struct {
	Expanded     int // 出队并真正展开的状态数
	Generated    int // 生成的后继候选数
	Pruned       int // 被死锁判据剪掉的候选数
	PrunedUniq   int // 被剪且此前未出过死锁判决的不同箱子布局数
	Deduped      int // 因状态重复被跳过的候选数
	PrunedSolved int // 被剪掉的候选中，其实是完成态的数量（误剪）
	// FirstPrunedSolution 记录第一个被误剪的完成态，供复现误剪的解。
	FirstPrunedSolution *PrunedSolution
	// FirstMistakenPrune 记录第一个被误剪的非完成态，附带它本可到达完成态的最短续解，
	// 用来证明"剪掉的是活路"。
	FirstMistakenPrune *MistakenPrune
}

// MistakenPrune 是一个被死锁判据误剪的非完成态。
type MistakenPrune struct {
	Player      model.Pos
	Boxes       [][2]int
	Pushes      int
	Prefix      []string // 从起点到这个状态的走法
	Suffix      []string // 从该状态走到完成态的最短走法（不含前缀）
	FinalPushes int      // 前缀 + 续解的推动次数
}

// PrunedSolution 是一个被死锁判据误剪的完成态，Path 是从起点到它的完整走法。
type PrunedSolution struct {
	Player model.Pos
	Boxes  [][2]int
	Pushes int
	Moves  int
	Path   []string
}

// PruneRate 返回剪枝率 Pruned/Expanded，分母为零时返回 0。
func (s Stats) PruneRate() float64 {
	if s.Expanded == 0 {
		return 0
	}
	return float64(s.Pruned) / float64(s.Expanded)
}

// PruneRateUniq 用去重后的被剪数作分子，避免同一死锁布局被反复生成而虚增剪枝率。
func (s Stats) PruneRateUniq() float64 {
	if s.Expanded == 0 {
		return 0
	}
	return float64(s.PrunedUniq) / float64(s.Expanded)
}

// Replay 按 Path 重放走法，返回逐步的关卡快照；走法非法时返回错误。
func Replay(lv *model.Level, path []string) ([]*model.Level, error) {
	boxes := map[model.Pos]bool{}
	for _, b := range lv.Boxes {
		boxes[b] = true
	}
	player := lv.Player
	snap := func() *model.Level {
		cp := &model.Level{Rows: lv.Rows, Cols: lv.Cols, Walls: lv.Walls, Goals: lv.Goals}
		for p := range boxes {
			cp.Boxes = append(cp.Boxes, p)
		}
		sort.Slice(cp.Boxes, func(i, j int) bool {
			if cp.Boxes[i].R != cp.Boxes[j].R {
				return cp.Boxes[i].R < cp.Boxes[j].R
			}
			return cp.Boxes[i].C < cp.Boxes[j].C
		})
		cp.Player = player
		return cp
	}
	out := []*model.Level{snap()}
	delta := map[byte][2]int{'u': {-1, 0}, 'd': {1, 0}, 'l': {0, -1}, 'r': {0, 1}}
	for i, s := range path {
		d, ok := delta[s[0]]
		if !ok {
			return nil, fmt.Errorf("第 %d 步 %q 不是合法方向", i, s)
		}
		np := model.Pos{R: player.R + d[0], C: player.C + d[1]}
		if lv.Walls[np] || np.R < 0 || np.C < 0 || np.R >= lv.Rows || np.C >= lv.Cols {
			return nil, fmt.Errorf("第 %d 步 %q 撞墙", i, s)
		}
		if boxes[np] {
			bp := model.Pos{R: np.R + d[0], C: np.C + d[1]}
			if lv.Walls[bp] || boxes[bp] {
				return nil, fmt.Errorf("第 %d 步 %q 推不动", i, s)
			}
			delete(boxes, np)
			boxes[bp] = true
		}
		player = np
		out = append(out, snap())
	}
	return out, nil
}

type node struct {
	player model.Pos
	boxes  [][2]int
	pushes int
	moves  int
	path   []string
}

func key(p model.Pos, boxes [][2]int) string {
	sorted := make([][2]int, len(boxes))
	copy(sorted, boxes)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i][0] != sorted[j][0] {
			return sorted[i][0] < sorted[j][0]
		}
		return sorted[i][1] < sorted[j][1]
	})
	buf := make([]byte, 0, 4+len(sorted)*8)
	buf = append(buf, byte(p.R), byte(p.C), 0)
	for _, b := range sorted {
		buf = append(buf, byte(b[0]), byte(b[1]))
	}
	return string(buf)
}

// boxesKey 只按箱子布局取键，不含玩家位置，用于对被剪状态去重。
func boxesKey(boxes [][2]int) string {
	return key(model.Pos{R: -1, C: -1}, boxes)
}

func boxIndex(boxes [][2]int, p model.Pos) int {
	for i, b := range boxes {
		if b[0] == p.R && b[1] == p.C {
			return i
		}
	}
	return -1
}

func solved(lv *model.Level, boxes [][2]int) bool {
	for _, b := range boxes {
		if !lv.Goals[model.Pos{R: b[0], C: b[1]}] {
			return false
		}
	}
	return true
}

// Options 控制一次搜索。
type Options struct {
	Deadlock deadlock.Mode // 死锁判据，默认 corner
	// DirOrder 是方向尝试顺序的置换，nil 用 u,d,l,r。不同顺序只影响同层状态的展开次序，
	// 最少推动次数不变，但剪枝率会随之小幅波动，可用于估计实验误差。
	DirOrder []int
	// MaxExpanded 限制展开数，超过即返回 ErrNoSolution；0 表示不限制。
	MaxExpanded int
	// Forensics 开启误剪取证：每个被剪状态都试着用弱判据找回续解，代价很高，
	// 仅在专门检查剪枝过度时打开。
	Forensics bool
}

var dirs = [4]struct {
	d  [2]int
	ch string
}{
	{[2]int{-1, 0}, "u"},
	{[2]int{1, 0}, "d"},
	{[2]int{0, -1}, "l"},
	{[2]int{0, 1}, "r"},
}

// order 返回方向下标序列，非法置换退回默认顺序。
func (o Options) order() []int {
	ok := len(o.DirOrder) == 4
	seen := [4]bool{}
	for _, v := range o.DirOrder {
		if v < 0 || v > 3 || seen[v] {
			ok = false
			break
		}
		seen[v] = true
	}
	if !ok {
		return []int{0, 1, 2, 3}
	}
	return o.DirOrder
}

// Solve 返回最少推动次数的解，无解时返回错误。
func Solve(lv *model.Level) (Result, error) {
	res, _, err := SolveWith(lv, Options{})
	return res, err
}

// SolveWith 是可配置判据与统计的求解入口。
func SolveWith(lv *model.Level, opt Options) (Result, Stats, error) {
	var st Stats
	mode := opt.Deadlock
	switch mode {
	case "", deadlock.ModeCorner:
		mode = deadlock.ModeCorner
	case deadlock.ModeOff, deadlock.ModeStrong, deadlock.ModeStrongPlus, deadlock.ModeNaive,
		deadlock.ModePair, deadlock.ModeDeadSquare:
	default:
		return Result{}, st, fmt.Errorf("%w: 未知死锁判据 %q", model.ErrBadLevel, mode)
	}
	checker := deadlock.NewChecker(lv, mode)

	start := make([][2]int, len(lv.Boxes))
	for i, b := range lv.Boxes {
		start[i] = [2]int{b.R, b.C}
	}
	if checker.Dead(start) {
		return Result{}, st, fmt.Errorf("%w: 初始即死锁", model.ErrNoSolution)
	}
	frontier := []node{{player: lv.Player, boxes: start}}
	seen := map[string]bool{key(lv.Player, start): true}
	prunedSeen := map[string]bool{}
	order := opt.order()
	for len(frontier) > 0 {
		cur := frontier[0]
		frontier = frontier[1:]
		st.Expanded++
		if opt.MaxExpanded > 0 && st.Expanded > opt.MaxExpanded {
			return Result{}, st, fmt.Errorf("%w: 超过展开上限 %d", model.ErrNoSolution, opt.MaxExpanded)
		}
		if solved(lv, cur.boxes) {
			return Result{Pushes: cur.pushes, Moves: cur.moves, Path: cur.path}, st, nil
		}
		for _, di := range order {
			dir := dirs[di]
			np := model.Pos{R: cur.player.R + dir.d[0], C: cur.player.C + dir.d[1]}
			if np.R < 0 || np.C < 0 || np.R >= lv.Rows || np.C >= lv.Cols || lv.Walls[np] {
				continue
			}
			boxes := make([][2]int, len(cur.boxes))
			copy(boxes, cur.boxes)
			pushes := cur.pushes
			if idx := boxIndex(boxes, np); idx >= 0 {
				bp := model.Pos{R: np.R + dir.d[0], C: np.C + dir.d[1]}
				if bp.R < 0 || bp.C < 0 || bp.R >= lv.Rows || bp.C >= lv.Cols || lv.Walls[bp] {
					continue
				}
				if boxIndex(boxes, bp) >= 0 {
					continue
				}
				boxes[idx] = [2]int{bp.R, bp.C}
				pushes++
			}
			st.Generated++
			path := append(append([]string(nil), cur.path...), dir.ch)
			if checker.Dead(boxes) {
				st.Pruned++
				bk := boxesKey(boxes)
				if !prunedSeen[bk] {
					prunedSeen[bk] = true
					st.PrunedUniq++
				}
				if solved(lv, boxes) {
					st.PrunedSolved++
					if st.FirstPrunedSolution == nil {
						st.FirstPrunedSolution = &PrunedSolution{
							Player: np, Boxes: boxes, Pushes: pushes, Moves: cur.moves + 1, Path: path,
						}
					}
				} else if opt.Forensics && st.FirstMistakenPrune == nil {
					if suf, sp, ok := solveFrom(lv, np, boxes, 200000); ok {
						st.FirstMistakenPrune = &MistakenPrune{
							Player: np, Boxes: boxes, Pushes: pushes,
							Prefix: path, Suffix: suf, FinalPushes: pushes + sp,
						}
					}
				}
				continue
			}
			k := key(np, boxes)
			if seen[k] {
				st.Deduped++
				continue
			}
			seen[k] = true
			frontier = append(frontier, node{player: np, boxes: boxes, pushes: pushes, moves: cur.moves + 1, path: path})
		}
	}
	return Result{}, st, fmt.Errorf("%w: 搜索耗尽", model.ErrNoSolution)
}

// NeighborCount 返回某格的可行方向数，用于统计窄道。
func NeighborCount(lv *model.Level, p model.Pos) int {
	return len(grid.Neighbors(lv, p))
}

// solveFrom 从给定状态出发、用弱判据做一次有界 BFS，返回最少推动次数的续解。
// 只用于给误剪状态找回续解，不作为求解主路径。
func solveFrom(lv *model.Level, player model.Pos, start [][2]int, maxExpanded int) ([]string, int, bool) {
	root := map[string]bool{key(player, start): true}
	frontier := []node{{player: player, boxes: start}}
	for expanded := 0; len(frontier) > 0; expanded++ {
		if expanded > maxExpanded {
			return nil, 0, false
		}
		cur := frontier[0]
		frontier = frontier[1:]
		if solved(lv, cur.boxes) {
			return cur.path, cur.pushes, true
		}
		for _, dir := range dirs {
			np := model.Pos{R: cur.player.R + dir.d[0], C: cur.player.C + dir.d[1]}
			if np.R < 0 || np.C < 0 || np.R >= lv.Rows || np.C >= lv.Cols || lv.Walls[np] {
				continue
			}
			boxes := make([][2]int, len(cur.boxes))
			copy(boxes, cur.boxes)
			pushes := cur.pushes
			if idx := boxIndex(boxes, np); idx >= 0 {
				bp := model.Pos{R: np.R + dir.d[0], C: np.C + dir.d[1]}
				if bp.R < 0 || bp.C < 0 || bp.R >= lv.Rows || bp.C >= lv.Cols || lv.Walls[bp] {
					continue
				}
				if boxIndex(boxes, bp) >= 0 {
					continue
				}
				boxes[idx] = [2]int{bp.R, bp.C}
				pushes++
			}
			if deadlock.CountCorner(lv, boxes) > 0 {
				continue
			}
			k := key(np, boxes)
			if root[k] {
				continue
			}
			root[k] = true
			path := append(append([]string(nil), cur.path...), dir.ch)
			frontier = append(frontier, node{player: np, boxes: boxes, pushes: pushes, moves: cur.moves + 1, path: path})
		}
	}
	return nil, 0, false
}
