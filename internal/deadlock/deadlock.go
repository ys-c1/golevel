// Package deadlock 做死锁判定：角落判据、互顶箱判据与死格判据。
package deadlock

import "golevel/internal/model"

// Mode 选择死锁判据。
type Mode string

const (
	ModeOff        Mode = "off"        // 不剪枝，用于基线
	ModeCorner     Mode = "corner"     // 角落判据
	ModePair       Mode = "pair"       // 例会上提出的强判据：两箱互顶且都无可用方向（不看目标）
	ModeStrong     Mode = "strong"     // 采用版强判据：角落 + 带目标守卫的互顶箱，可证不误伤
	ModeStrongPlus Mode = "strong+"    // 采用版强判据 + 死格判据
	ModeNaive      Mode = "naive"      // 互顶判据的朴素实现：把其余箱子一律当固定障碍
	ModeDeadSquare Mode = "deadsquare" // 只按死格判
)

// Checker 是一次求解使用的死锁判据，构造时做与状态无关的预计算。
type Checker struct {
	lv   *model.Level
	mode Mode
	dead map[model.Pos]bool
}

// NewChecker 构造判据；死格只在需要时预计算。
func NewChecker(lv *model.Level, mode Mode) *Checker {
	c := &Checker{lv: lv, mode: mode}
	if mode == ModeStrongPlus || mode == ModeDeadSquare {
		c.dead = DeadSquares(lv)
	}
	return c
}

// Dead 判断状态是否已死锁。
func (c *Checker) Dead(boxes [][2]int) bool {
	switch c.mode {
	case ModeOff:
		return false
	case ModeCorner:
		return CountCorner(c.lv, boxes) > 0
	case ModePair:
		return PairLocked(c.lv, boxes)
	case ModeStrong:
		return CountCorner(c.lv, boxes) > 0 || pairLockedGuarded(c.lv, boxes)
	case ModeStrongPlus:
		return CountDeadSquare(c.lv, c.dead, boxes) > 0 || pairLockedGuarded(c.lv, boxes)
	case ModeNaive:
		return naiveStuck(c.lv, boxes)
	case ModeDeadSquare:
		return CountDeadSquare(c.lv, c.dead, boxes) > 0
	default:
		return false
	}
}

// PairLocked 是例会上提出的字面版强判据：只要存在相邻两箱，各自在对方之外都
// 没有可推方向，就判死锁。它不看目标，因此会把两箱都已就位的完成态判成死锁，
// 见 LiteralOverPrune 的说明。
func PairLocked(lv *model.Level, boxes [][2]int) bool {
	for i := 0; i < len(boxes); i++ {
		for j := i + 1; j < len(boxes); j++ {
			a := model.Pos{R: boxes[i][0], C: boxes[i][1]}
			b := model.Pos{R: boxes[j][0], C: boxes[j][1]}
			if adjacent(a, b) && pushBlocked(lv, a, b) && pushBlocked(lv, b, a) {
				return true
			}
		}
	}
	return false
}

// pairLockedGuarded 在字面版判据上加一道目标守卫：两箱都已在目标上时，这是完成态
// 而不是死锁，不剪。只要有一箱不在目标上，它就被永久顶死，仍判死锁。
func pairLockedGuarded(lv *model.Level, boxes [][2]int) bool {
	for i := 0; i < len(boxes); i++ {
		for j := i + 1; j < len(boxes); j++ {
			a := model.Pos{R: boxes[i][0], C: boxes[i][1]}
			b := model.Pos{R: boxes[j][0], C: boxes[j][1]}
			if lv.Goals[a] && lv.Goals[b] {
				continue
			}
			if adjacent(a, b) && pushBlocked(lv, a, b) && pushBlocked(lv, b, a) {
				return true
			}
		}
	}
	return false
}

// pushBlocked 判断箱子 p 是否四向都推不动。over 是与之互顶的箱子；推动 p 时玩家
// 必须站在 p 的另一侧，若那一侧正是 over，p 也无法被推开。
// 只有墙、边界与 over 算阻挡；其余箱子不算，宁可不判也不误判。
func pushBlocked(lv *model.Level, p, over model.Pos) bool {
	for _, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		behind := model.Pos{R: p.R - d[0], C: p.C - d[1]}
		ahead := model.Pos{R: p.R + d[0], C: p.C + d[1]}
		if blocked(lv, behind) || blocked(lv, ahead) || ahead == over || behind == over {
			continue
		}
		return false
	}
	return true
}

// naiveStuck 是互顶判据的朴素实现：判断某箱有无可推方向时，把其余箱子一律当成
// 固定障碍。若那些箱子其实还能被推走，朴素版就会把活路误剪，仅用于对照。
func naiveStuck(lv *model.Level, boxes [][2]int) bool {
	occupied := make(map[model.Pos]bool, len(boxes))
	for _, b := range boxes {
		occupied[model.Pos{R: b[0], C: b[1]}] = true
	}
	for _, b := range boxes {
		p := model.Pos{R: b[0], C: b[1]}
		if lv.Goals[p] {
			continue
		}
		stuck := true
		for _, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			behind := model.Pos{R: p.R - d[0], C: p.C - d[1]}
			ahead := model.Pos{R: p.R + d[0], C: p.C + d[1]}
			if blocked(lv, behind) || blocked(lv, ahead) || occupied[ahead] || occupied[behind] {
				continue
			}
			stuck = false
			break
		}
		if stuck {
			return true
		}
	}
	return false
}

// Corner 判断某格是否为角落死锁位，即两个相邻方向都是墙且该格不是目标。
func Corner(lv *model.Level, p model.Pos) bool {
	if lv.Goals[p] {
		return false
	}
	up := blocked(lv, model.Pos{R: p.R - 1, C: p.C})
	down := blocked(lv, model.Pos{R: p.R + 1, C: p.C})
	left := blocked(lv, model.Pos{R: p.R, C: p.C - 1})
	right := blocked(lv, model.Pos{R: p.R, C: p.C + 1})
	return (up && left) || (up && right) || (down && left) || (down && right)
}

// CountCorner 统计当前状态下落在角落死锁位的箱子数。
func CountCorner(lv *model.Level, boxes [][2]int) int {
	n := 0
	for _, b := range boxes {
		if Corner(lv, model.Pos{R: b[0], C: b[1]}) {
			n++
		}
	}
	return n
}

// CornerImpliesStuck 说明角落死锁位上的箱子一定四向都推不动：角落由两个相邻方向
// 的墙组成，这两面墙分别封死了四个推法里的两个"落点"与两个"站位"。
// 该引理用于证明强判据（角落 + 互顶箱）覆盖角落判据的全部死锁。
func CornerImpliesStuck(lv *model.Level, p model.Pos) bool {
	if !Corner(lv, p) {
		return true
	}
	return pushBlocked(lv, p, model.Pos{R: -1, C: -1})
}

// DeadSquares 返回死格集合：从任一目标格出发，沿"被推"的逆方向可到达的格子。
// 箱子一旦被推进死格，就再也不可能回到任何目标，必然死锁。
// 角落只是死格的一部分；目标区被隔断时，整片不可达的格子都算死格。
func DeadSquares(lv *model.Level) map[model.Pos]bool {
	live := map[model.Pos]bool{}
	var stack []model.Pos
	for g := range lv.Goals {
		if !live[g] {
			live[g] = true
			stack = append(stack, g)
		}
	}
	for len(stack) > 0 {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		// 箱子被推到 p 之前位于 p-d，玩家推它时站在 p-2d；这两格都必须是空地。
		for _, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			from := model.Pos{R: p.R - d[0], C: p.C - d[1]}
			stand := model.Pos{R: p.R - 2*d[0], C: p.C - 2*d[1]}
			if blocked(lv, from) || blocked(lv, stand) {
				continue
			}
			if !live[from] {
				live[from] = true
				stack = append(stack, from)
			}
		}
	}
	dead := map[model.Pos]bool{}
	for r := 0; r < lv.Rows; r++ {
		for c := 0; c < lv.Cols; c++ {
			p := model.Pos{R: r, C: c}
			if !lv.Walls[p] && !live[p] {
				dead[p] = true
			}
		}
	}
	return dead
}

// CountDeadSquare 统计落在死格上且不在目标上的箱子数。
func CountDeadSquare(lv *model.Level, dead map[model.Pos]bool, boxes [][2]int) int {
	n := 0
	for _, b := range boxes {
		p := model.Pos{R: b[0], C: b[1]}
		if dead[p] && !lv.Goals[p] {
			n++
		}
	}
	return n
}

func adjacent(a, b model.Pos) bool {
	return abs(a.R-b.R)+abs(a.C-b.C) == 1
}

func blocked(lv *model.Level, p model.Pos) bool {
	if p.R < 0 || p.C < 0 || p.R >= lv.Rows || p.C >= lv.Cols {
		return true
	}
	return lv.Walls[p]
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
