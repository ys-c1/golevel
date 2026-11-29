// Package generator 用“从已通关状态倒推”的方式构造必可解的推箱子关卡，
// 并提供按推动次数计算最优距离的工具，用于覆盖率测量。
//
// 正向推（方向 f）：箱子从 a 到 a+f，玩家从 a-f 走到 a。其严格逆操作：
// 当前箱子在 b=a+f，取 d=-f，则前一状态箱子在 b+d、玩家在 b+2d；
// 合法性要求当前玩家能走到 b+d（正推结束后的落点）且 b+2d 在前态空闲。
// 每条倒推边都对应一条合法正推边，故倒推 n 步得到的关卡必可在 n 次推动内通关。
package generator

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"

	"golevel/internal/model"
)

// DefaultBoard 是实验用固定房间：外墙封闭、内部 6×6 空地，
// 三个目标点沿顶墙等距排列在 (1,1)、(1,3)、(1,5)。
const DefaultBoard = `########
#. . . #
#      #
#      #
#      #
#      #
#      #
########
`

var dirs = [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

// Board 是不含动态实体（玩家、箱子）的静态棋盘。
type Board struct {
	Rows, Cols int
	Walls      map[model.Pos]bool
	Goals      map[model.Pos]bool
	// cellIndex 给每个非墙格分配一个 0 起的位序号，供状态键的连通域掩码使用；
	// 非墙格数须 ≤ 64。
	cellIndex map[model.Pos]uint
}

// ParseBoard 只解析静态字符：# 墙、. 目标、空格地板。
func ParseBoard(text string) (*Board, error) {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	if len(lines) == 0 {
		return nil, fmt.Errorf("%w: 空棋盘", model.ErrBadLevel)
	}
	rows, cols := len(lines), 0
	for _, ln := range lines {
		if len(ln) > cols {
			cols = len(ln)
		}
	}
	b := &Board{Rows: rows, Cols: cols, Walls: map[model.Pos]bool{}, Goals: map[model.Pos]bool{}, cellIndex: map[model.Pos]uint{}}
	for r, ln := range lines {
		for c := 0; c < cols; c++ {
			ch := byte(' ')
			if c < len(ln) {
				ch = ln[c]
			}
			p := model.Pos{R: r, C: c}
			switch ch {
			case '#':
				b.Walls[p] = true
			case '.':
				b.Goals[p] = true
			case ' ':
			default:
				return nil, fmt.Errorf("%w: 非法字符 %q", model.ErrBadLevel, ch)
			}
		}
	}
	if len(b.Goals) == 0 {
		return nil, fmt.Errorf("%w: 棋盘至少需要一个目标点", model.ErrBadLevel)
	}
	idx := uint(0)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			p := model.Pos{R: r, C: c}
			if !b.Walls[p] {
				b.cellIndex[p] = idx
				idx++
			}
		}
	}
	if idx > 64 {
		return nil, fmt.Errorf("%w: 非墙格 %d 超过 64，位掩码放不下", model.ErrBadLevel, idx)
	}
	return b, nil
}

// Floors 返回全部非墙格子。
func (b *Board) Floors() []model.Pos {
	out := make([]model.Pos, 0, b.Rows*b.Cols)
	for r := 0; r < b.Rows; r++ {
		for c := 0; c < b.Cols; c++ {
			p := model.Pos{R: r, C: c}
			if !b.Walls[p] {
				out = append(out, p)
			}
		}
	}
	return out
}

// Solved 返回已通关状态：每个目标点一个箱子，玩家站在编号最小的非目标地板格上
// （玩家不能与箱子重叠，故不能放在目标格）。
func (b *Board) Solved() model.State {
	goals := make([]model.Pos, 0, len(b.Goals))
	for g := range b.Goals {
		goals = append(goals, g)
	}
	sort.Slice(goals, func(i, j int) bool {
		if goals[i].R != goals[j].R {
			return goals[i].R < goals[j].R
		}
		return goals[i].C < goals[j].C
	})
	boxes := make([][2]int, len(goals))
	for i, g := range goals {
		boxes[i] = [2]int{g.R, g.C}
	}
	player := model.Pos{}
	for _, f := range b.Floors() {
		if !b.Goals[f] {
			player = f
			break
		}
	}
	return model.State{Player: player, Boxes: boxes}
}

func (b *Board) free(p model.Pos, boxSet map[model.Pos]bool) bool {
	if p.R < 0 || p.C < 0 || p.R >= b.Rows || p.C >= b.Cols {
		return false
	}
	return !b.Walls[p] && !boxSet[p]
}

// reachable 求固定箱子布局下玩家从 start 能走到的全部格子（纯走动，不推箱）。
func (b *Board) reachable(start model.Pos, boxes [][2]int) map[model.Pos]bool {
	boxSet := map[model.Pos]bool{}
	for _, x := range boxes {
		boxSet[model.Pos{R: x[0], C: x[1]}] = true
	}
	comp := map[model.Pos]bool{start: true}
	queue := []model.Pos{start}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, d := range dirs {
			np := model.Pos{R: cur.R + d[0], C: cur.C + d[1]}
			if b.free(np, boxSet) && !comp[np] {
				comp[np] = true
				queue = append(queue, np)
			}
		}
	}
	return comp
}

func sortedBoxes(boxes [][2]int) [][2]int {
	out := make([][2]int, len(boxes))
	copy(out, boxes)
	sort.Slice(out, func(i, j int) bool {
		if out[i][0] != out[j][0] {
			return out[i][0] < out[j][0]
		}
		return out[i][1] < out[j][1]
	})
	return out
}

// ReverseMoves 枚举从 st 出发的全部合法倒推一步状态。
func (b *Board) ReverseMoves(st model.State) []model.State {
	boxSet := map[model.Pos]bool{}
	for _, x := range st.Boxes {
		boxSet[model.Pos{R: x[0], C: x[1]}] = true
	}
	comp := b.reachable(st.Player, st.Boxes)
	out := make([]model.State, 0)
	for _, x := range st.Boxes {
		bx := model.Pos{R: x[0], C: x[1]}
		for _, d := range dirs {
			// 正向推（方向 -d）：箱子从 side=bx+d 推到 bx，
			// 玩家推前站在 behind=bx+2d，推后落在 side。
			// 严格逆操作（当前箱在 bx）：前态箱在 side、前态玩家在 behind。
			// 合法性：① 当前状态玩家能走到 side（正推结束后的玩家落点，现为空格，
			//         可达性同时保证它非墙、非界外、非他箱）；
			//       ② behind 在前态为空格（非墙、非界外、非他箱）。
			side := model.Pos{R: bx.R + d[0], C: bx.C + d[1]}
			behind := model.Pos{R: bx.R + 2*d[0], C: bx.C + 2*d[1]}
			if !comp[side] {
				continue
			}
			if !b.free(behind, boxSet) {
				continue
			}
			next := make([][2]int, 0, len(st.Boxes))
			for _, y := range st.Boxes {
				if y[0] == bx.R && y[1] == bx.C {
					continue
				}
				next = append(next, y)
			}
			next = append(next, [2]int{side.R, side.C})
			next = sortedBoxes(next)
			out = append(out, model.State{Player: behind, Boxes: next})
		}
	}
	return out
}

// levelWith 用给定箱子布局和玩家位置拼出可求解的关卡。
func (b *Board) levelWith(boxes [][2]int, player model.Pos) *model.Level {
	return &model.Level{
		Rows:   b.Rows,
		Cols:   b.Cols,
		Walls:  b.Walls,
		Goals:  b.Goals,
		Player: player,
		Boxes:  append([]model.Pos(nil), posOf(boxes)...),
	}
}

func posOf(boxes [][2]int) []model.Pos {
	out := make([]model.Pos, len(boxes))
	for i, x := range boxes {
		out[i] = model.Pos{R: x[0], C: x[1]}
	}
	return out
}

// Level 把静态棋盘与动态状态拼成完整关卡。
func (b *Board) Level(st model.State) *model.Level {
	return b.levelWith(st.Boxes, st.Player)
}

// Generator 在固定棋盘上做随机倒推。
type Generator struct {
	board *Board
	rng   *rand.Rand
}

// New 创建生成器，seed 固定随机序列以便复现。
func New(board *Board, seed int64) *Generator {
	return &Generator{board: board, rng: rand.New(rand.NewSource(seed))}
}

// Generate 从通关态均匀随机倒推 steps 步；中途无合法倒推边时返回错误。
func (g *Generator) Generate(steps int) (model.State, error) {
	if steps < 0 {
		return model.State{}, fmt.Errorf("%w: 倒推步数不能为负", model.ErrBadLevel)
	}
	st := g.board.Solved()
	for i := 0; i < steps; i++ {
		moves := g.board.ReverseMoves(st)
		if len(moves) == 0 {
			return model.State{}, fmt.Errorf("%w: 第 %d 步后无合法倒推边", model.ErrBadLevel, i)
		}
		st = moves[g.rng.Intn(len(moves))]
	}
	return st, nil
}

// stateKey 以箱子布局加玩家可达区域编码推动图节点：
// 同一箱子布局下玩家连通域相同，则可执行的推动完全相同。
// 棋盘非墙格不超过 64，连通域用一个 uint64 位掩码表示，免去排序。
func (b *Board) stateKey(boxes [][2]int, comp map[model.Pos]bool) string {
	var mask uint64
	for p := range comp {
		if i, ok := b.cellIndex[p]; ok {
			mask |= 1 << uint(i)
		}
	}
	buf := make([]byte, 0, 2+len(boxes)*4+8)
	buf = append(buf, byte(len(boxes)), 0)
	for _, x := range boxes {
		buf = append(buf, byte(x[0]), byte(x[1]))
	}
	buf = append(buf, 0)
	var m [8]byte
	for i := 0; i < 8; i++ {
		m[i] = byte(mask >> (uint(i) * 8))
	}
	buf = append(buf, m[:]...)
	return string(buf)
}

// PushDistance 在推动图上做广度优先搜索，返回到通关态的最少推动次数；
// 搜索耗尽即该状态无解。这是覆盖率实验中 d*(关卡) 的权威取值。
func (b *Board) PushDistance(st model.State) (int, bool) {
	startBoxes := sortedBoxes(st.Boxes)
	if b.allOnGoals(startBoxes) {
		return 0, true
	}
	type node struct {
		boxes  [][2]int
		comp   map[model.Pos]bool
		pushes int
	}
	firstComp := b.reachable(st.Player, startBoxes)
	seen := map[string]bool{b.stateKey(startBoxes, firstComp): true}
	frontier := []node{{boxes: startBoxes, comp: firstComp}}
	for len(frontier) > 0 {
		cur := frontier[0]
		frontier = frontier[1:]
		boxSet := map[model.Pos]bool{}
		for _, x := range cur.boxes {
			boxSet[model.Pos{R: x[0], C: x[1]}] = true
		}
		for i, x := range cur.boxes {
			bx := model.Pos{R: x[0], C: x[1]}
			for _, d := range dirs {
				stand := model.Pos{R: bx.R - d[0], C: bx.C - d[1]} // 玩家推箱前站位
				to := model.Pos{R: bx.R + d[0], C: bx.C + d[1]}    // 箱子被推到的格子
				if !cur.comp[stand] {
					continue
				}
				if !b.free(to, boxSet) {
					continue
				}
				next := make([][2]int, len(cur.boxes))
				copy(next, cur.boxes)
				next[i] = [2]int{to.R, to.C}
				next = sortedBoxes(next)
				if b.allOnGoals(next) {
					return cur.pushes + 1, true
				}
				nextComp := b.reachable(bx, next) // 推完后玩家站在原箱位
				k := b.stateKey(next, nextComp)
				if seen[k] {
					continue
				}
				seen[k] = true
				frontier = append(frontier, node{boxes: next, comp: nextComp, pushes: cur.pushes + 1})
			}
		}
	}
	return 0, false
}

func (b *Board) allOnGoals(boxes [][2]int) bool {
	for _, x := range boxes {
		if !b.Goals[model.Pos{R: x[0], C: x[1]}] {
			return false
		}
	}
	return true
}
