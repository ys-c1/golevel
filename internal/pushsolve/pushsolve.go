// Package pushsolve 判定关卡在“推动次数”意义下是否可解。
//
// 与 internal/search 的区别：这里只关心可解性，不重建路径，并把玩家
// 在不可穿箱区域内的位置折叠成该区域的最小格。同一区域内玩家站在
// 哪一格不影响能推的箱子集合，因此可以合并，显著压缩状态数。
// 搜索按推动展开，玩家在区域内的步行不计入状态。
//
// 角落剪枝只用静态墙角（一个非目标格的两条相邻边都是墙）：这样的
// 箱子四个方向都推不动，落入即死局，剪枝是可靠的。
package pushsolve

import (
	"sort"

	"golevel/internal/model"
)

// Result 是可解性判定结果。
type Result int

const (
	Unsolvable Result = iota
	Solvable
	// Unknown 表示达到展开上限仍未判定，不能计入可解率的分母。
	Unknown
)

// MaxStates 是单关允许展开的推动状态数上限。
var MaxStates = 4_000_000

type board struct {
	rows, cols int
	walls      []bool
	goals      []bool
	adj        [][4]int
}

func newBoard(lv *model.Level) *board {
	n := lv.Rows * lv.Cols
	b := &board{
		rows: lv.Rows, cols: lv.Cols,
		walls: make([]bool, n),
		goals: make([]bool, n),
		adj:   make([][4]int, n),
	}
	for r := 0; r < lv.Rows; r++ {
		for c := 0; c < lv.Cols; c++ {
			i := r*lv.Cols + c
			p := model.Pos{R: r, C: c}
			b.walls[i] = lv.Walls[p]
			b.goals[i] = lv.Goals[p]
		}
	}
	dr := [4]int{-1, 1, 0, 0}
	dc := [4]int{0, 0, -1, 1}
	for r := 0; r < lv.Rows; r++ {
		for c := 0; c < lv.Cols; c++ {
			i := r*lv.Cols + c
			for k := 0; k < 4; k++ {
				rr, cc := r+dr[k], c+dc[k]
				b.adj[i][k] = -1
				if rr < 0 || cc < 0 || rr >= lv.Rows || cc >= lv.Cols {
					continue
				}
				j := rr*lv.Cols + cc
				if !b.walls[j] {
					b.adj[i][k] = j
				}
			}
		}
	}
	return b
}

// reach 从 start 出发、避开 blocked，把可达格在 stamp 上标成 gen，
// 返回最小可达下标。调用方须保证 stamp 是 gen 专用的。
func (b *board) reach(start int, blocked []bool, stamp []int, gen int) int {
	min := -1
	q := make([]int, 0, 64)
	q = append(q, start)
	stamp[start] = gen
	for len(q) > 0 {
		i := q[0]
		q = q[1:]
		if min < 0 || i < min {
			min = i
		}
		for _, j := range b.adj[i] {
			if j < 0 || blocked[j] || stamp[j] == gen {
				continue
			}
			stamp[j] = gen
			q = append(q, j)
		}
	}
	return min
}

var dr4 = [4]int{-1, 1, 0, 0}
var dc4 = [4]int{0, 0, -1, 1}

func (b *board) inside(i int) bool { return i >= 0 && i < b.rows*b.cols }

func (b *board) wallAt(i int) bool { return !b.inside(i) || b.walls[i] }

// cornerDead 判断下标 to 是否为静态墙角（非目标，且存在两条相邻方向是墙）。
func (b *board) cornerDead(to int) bool {
	if b.goals[to] {
		return false
	}
	r, c := to/b.cols, to%b.cols
	up, down := b.wallAt((r-1)*b.cols+c), b.wallAt((r+1)*b.cols+c)
	left, right := b.wallAt(r*b.cols+c-1), b.wallAt(r*b.cols+c+1)
	return (up && left) || (up && right) || (down && left) || (down && right)
}

func appendStateKey(buf []byte, canonical int, boxes []int) []byte {
	sorted := append([]int(nil), boxes...)
	sort.Ints(sorted)
	buf = append(buf[:0], byte(canonical>>8), byte(canonical))
	for _, x := range sorted {
		buf = append(buf, byte(x>>8), byte(x))
	}
	return buf
}

func solved(b *board, boxes []int) bool {
	for _, x := range boxes {
		if !b.goals[x] {
			return false
		}
	}
	return true
}

// Solve 判定关卡在推动意义下是否可解。
func Solve(lv *model.Level) Result {
	if len(lv.Boxes) == 0 {
		return Solvable
	}
	b := newBoard(lv)
	start := make([]int, len(lv.Boxes))
	for i, p := range lv.Boxes {
		start[i] = p.R*b.cols + p.C
	}

	n := b.rows * b.cols
	stampStand := make([]int, n) // 当前状态玩家可达区
	stampPush := make([]int, n)  // 推一步后的玩家可达区
	base := make([]bool, n)      // 当前状态的箱子占位
	tmp := make([]bool, n)       // 推一步后的箱子占位
	for _, x := range start {
		base[x] = true
	}
	genStand, genPush := 1, 1
	p0 := lv.Player.R*b.cols + lv.Player.C
	canon := b.reach(p0, base, stampStand, genStand)

	type state struct {
		player int
		boxes  []int
	}
	seen := make(map[string]bool, 1024)
	seen[string(appendStateKey(nil, canon, start))] = true
	queue := make([]state, 0, 1024)
	queue = append(queue, state{player: canon, boxes: start})
	keyBuf := make([]byte, 0, 32)

	for head := 0; head < len(queue); head++ {
		cur := queue[head]
		if head >= MaxStates {
			return Unknown
		}
		if solved(b, cur.boxes) {
			return Solvable
		}

		// 当前玩家可达区（base 为当前箱子占位）。
		for i := range base {
			base[i] = false
		}
		for _, x := range cur.boxes {
			base[x] = true
		}
		genStand++
		b.reach(cur.player, base, stampStand, genStand)

		for bi, box := range cur.boxes {
			for k := 0; k < 4; k++ {
				from := box - dr4[k]*b.cols - dc4[k]
				to := box + dr4[k]*b.cols + dc4[k]
				if !b.inside(from) || !b.inside(to) {
					continue
				}
				if b.walls[from] || b.walls[to] || base[to] || stampStand[from] != genStand {
					continue
				}
				if b.cornerDead(to) {
					continue
				}
				nb := make([]int, len(cur.boxes))
				copy(nb, cur.boxes)
				nb[bi] = to
				// 推完后的占位：箱子的原格 box 空出，玩家站到 box。
				for i := range tmp {
					tmp[i] = false
				}
				for _, x := range nb {
					tmp[x] = true
				}
				genPush++
				newCanon := b.reach(box, tmp, stampPush, genPush)
				keyBuf = appendStateKey(keyBuf, newCanon, nb)
				if seen[string(keyBuf)] {
					continue
				}
				seen[string(keyBuf)] = true
				queue = append(queue, state{player: newCanon, boxes: nb})
			}
		}
	}
	return Unsolvable
}
