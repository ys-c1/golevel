// Package order 研究「箱子到达目标的先后次序」对可解性的影响。
//
// 到达次序定义为箱子与目标的配对入位顺序：给 n 个箱子与 n 个目标各按
// 行列排序编号，箱子 i 固定配对目标 i；一个次序就是编号的一个排列
// perm，要求入位事件严格按 perm[0], perm[1], ... 的顺序发生。
//
// 一旦箱子被推入自己的目标即「锁定」：此后不可再推动。已入位的箱子让
// 出通道只会让问题更宽松，因此锁定规则给出的可行次序集合是对真实可行
// 集合的可靠下界；本包关卡均为竖井式结构，二者恰好一致。
package order

import (
	"sort"

	"golevel/internal/deadlock"
	"golevel/internal/model"
)

// Constraint 是一条静态先后约束：Before 号箱子必须先于 After 号箱子入位。
// 同一竖井（宽度 1 的下行通道）里，目标更深的箱子必须先进，否则它无法
// 穿过停在浅位的箱子。
type Constraint struct {
	Before, After int
	Cell          model.Pos // 两箱争用的共享通道格
}

// Entry 是一组待分析关卡中的一关。
type Entry struct {
	Name  string
	Level *model.Level
	Order []Constraint // 由关卡几何决定的先后约束
	Map   string       // 便于展示的文本地图
}

// Feasible 记录某个排列是否可行。
type Feasible struct {
	Perm []int
	OK   bool
}

// Witness 是一个不可行排列的堵点取证。
type Witness struct {
	Perm    []int
	Blocker int       // 已入位、把通道占住的箱子
	Blocked int       // 因而无法到达自己目标的箱子
	Cell    model.Pos // 争用的同一条通道格
	Locked  []int     // 取证状态下已锁定的箱子
}

// Report 是一关的完整分析结果。
type Report struct {
	Name       string
	N          int
	Total      int // 全排列 n!
	Feasible   int // 可行次序条数
	Gap        int // 全排列 - 可行，即被堵死的条数
	Ratio      float64
	Orders     []Feasible
	Witnesses  []Witness
	Constraint []Constraint
}

type state struct {
	player model.Pos
	boxes  [][2]int
	lock   []bool // lock[i]：箱子 i 是否已锁定入位
}

func stateKey(p model.Pos, boxes [][2]int, lock []bool) string {
	sorted := make([][2]int, len(boxes))
	copy(sorted, boxes)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i][0] != sorted[j][0] {
			return sorted[i][0] < sorted[j][0]
		}
		return sorted[i][1] < sorted[j][1]
	})
	buf := make([]byte, 0, 8+len(sorted)*8)
	buf = append(buf, byte(p.R), byte(p.C), 0)
	for _, b := range sorted {
		buf = append(buf, byte(b[0]), byte(b[1]))
	}
	for _, l := range lock {
		if l {
			buf = append(buf, 1)
		} else {
			buf = append(buf, 0)
		}
	}
	return string(buf)
}

func boxAt(boxes [][2]int, p model.Pos) int {
	for i, b := range boxes {
		if b[0] == p.R && b[1] == p.C {
			return i
		}
	}
	return -1
}

func toPos(b [2]int) model.Pos { return model.Pos{R: b[0], C: b[1]} }

var dirs = [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

func countLock(lock []bool) int {
	n := 0
	for _, l := range lock {
		if l {
			n++
		}
	}
	return n
}

// step 是可行性判定与堵点取证共用的状态转移。
//
// 规则：已锁定箱子不可推动；箱子被推入自己目标时，只有它恰好是排列中
// 「下一个该入位」的箱子（编号 == perm[已锁定数]）才允许并锁定，否则
// 该推动被禁止；推入非目标格沿用角落死锁剪枝。
//
// 返回该状态的全部后继。
func step(lv *model.Level, goals []model.Pos, perm []int, cur state) []state {
	n := len(cur.boxes)
	locked := countLock(cur.lock)
	var out []state
	for _, d := range dirs {
		np := model.Pos{R: cur.player.R + d[0], C: cur.player.C + d[1]}
		if !inside(lv, np) || lv.Walls[np] {
			continue
		}
		boxes := make([][2]int, n)
		copy(boxes, cur.boxes)
		lock := append([]bool(nil), cur.lock...)
		if idx := boxAt(boxes, np); idx >= 0 {
			if lock[idx] {
				continue
			}
			bp := model.Pos{R: np.R + d[0], C: np.C + d[1]}
			if !inside(lv, bp) || lv.Walls[bp] || boxAt(boxes, bp) >= 0 {
				continue
			}
			if bp == goals[idx] {
				if idx != perm[locked] {
					continue
				}
				lock[idx] = true
			} else if deadlock.Corner(lv, bp) {
				continue
			}
			boxes[idx] = [2]int{bp.R, bp.C}
		}
		out = append(out, state{player: np, boxes: boxes, lock: lock})
	}
	return out
}

func rootState(lv *model.Level) state {
	n := len(lv.Boxes)
	boxes := make([][2]int, n)
	for i, b := range lv.Boxes {
		boxes[i] = [2]int{b.R, b.C}
	}
	return state{player: lv.Player, boxes: boxes, lock: make([]bool, n)}
}

// FeasibleOrder 判断在给定入位次序 perm 下关卡是否可解。
func FeasibleOrder(lv *model.Level, perm []int) bool {
	n := len(lv.Boxes)
	goals := sortedGoals(lv)
	root := rootState(lv)
	seen := map[string]bool{stateKey(root.player, root.boxes, root.lock): true}
	frontier := []state{root}
	for len(frontier) > 0 {
		cur := frontier[0]
		frontier = frontier[1:]
		if countLock(cur.lock) == n {
			return true
		}
		for _, nx := range step(lv, goals, perm, cur) {
			k := stateKey(nx.player, nx.boxes, nx.lock)
			if seen[k] {
				continue
			}
			seen[k] = true
			frontier = append(frontier, nx)
		}
	}
	return false
}

// FindWitness 基于关卡的几何先后约束，对不可行排列给出堵点取证。
//
// 竖井关卡的不可行性等价于违反至少一条约束 Before≺After（深箱必须先入）。
// 取排列中「位置最靠前的被违反约束」：浅箱 After 已在排列中排在深箱 Before
// 之前，于是浅箱先入位、占住两箱共用的竖井格 Cell，深箱再也无法穿过它。
// 占道箱 = After，受阻箱 = Before，争用通道 = Cell。
func FindWitness(lv *model.Level, cons []Constraint, perm []int) Witness {
	pos := make([]int, len(perm))
	for i, b := range perm {
		pos[b] = i
	}
	// 选被违反约束中，浅箱 After 在排列里最早出现的一条，对应「最先发生的堵点」。
	best := -1
	for i, c := range cons {
		if pos[c.After] < pos[c.Before] { // 违反：浅箱排在深箱前面
			if best == -1 || pos[c.After] < pos[cons[best].After] {
				best = i
			}
		}
	}
	w := Witness{Perm: append([]int(nil), perm...)}
	if best < 0 {
		w.Blocked = perm[0]
		return w
	}
	c := cons[best]
	w.Blocker = c.After
	w.Blocked = c.Before
	w.Cell = c.Cell
	// 已锁定前缀：排列中排在浅箱之前（含浅箱）的箱子。
	for _, b := range perm {
		w.Locked = append(w.Locked, b)
		if b == c.After {
			break
		}
	}
	return w
}

// Analyze 枚举一关的全部 n! 个到达次序并给出对照报告。
func Analyze(e Entry) Report {
	lv := e.Level
	n := len(lv.Boxes)
	perms := Permutations(n)
	rep := Report{
		Name:       e.Name,
		N:          n,
		Total:      len(perms),
		Constraint: e.Order,
	}
	for _, p := range perms {
		ok := FeasibleOrder(lv, p)
		rep.Orders = append(rep.Orders, Feasible{Perm: p, OK: ok})
		if ok {
			rep.Feasible++
		} else {
			rep.Witnesses = append(rep.Witnesses, FindWitness(lv, e.Order, p))
		}
	}
	rep.Gap = rep.Total - rep.Feasible
	rep.Ratio = float64(rep.Feasible) / float64(rep.Total)
	return rep
}

// Permutations 返回 0..n-1 的全部 n! 个排列（字典序）。
func Permutations(n int) [][]int {
	var out [][]int
	var rec func(prefix []int, left []int)
	rec = func(prefix []int, left []int) {
		if len(left) == 0 {
			out = append(out, append([]int(nil), prefix...))
			return
		}
		for i, v := range left {
			rest := append(append([]int(nil), left[:i]...), left[i+1:]...)
			rec(append(prefix, v), rest)
		}
	}
	rec(nil, seq(n))
	return out
}

func seq(n int) []int {
	s := make([]int, n)
	for i := range s {
		s[i] = i
	}
	return s
}

func sortedGoals(lv *model.Level) []model.Pos {
	gs := make([]model.Pos, 0, len(lv.Goals))
	for g := range lv.Goals {
		gs = append(gs, g)
	}
	sort.Slice(gs, func(i, j int) bool {
		if gs[i].R != gs[j].R {
			return gs[i].R < gs[j].R
		}
		return gs[i].C < gs[j].C
	})
	return gs
}

func inside(lv *model.Level, p model.Pos) bool {
	return p.R >= 0 && p.C >= 0 && p.R < lv.Rows && p.C < lv.Cols
}
