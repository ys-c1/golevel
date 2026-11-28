package deadlock

// 预计算死锁表。
//
// 判据：箱子放在 u 格时，能否沿某一方向推动。沿方向 d 推动要求
//   1. 玩家站在 u 的反方向 u-d（该格非墙），
//   2. 落点 u+d 非墙。
// 两个条件都成立才算该推动可用；四个推动方向全不可用即为死锁位。
//
// 关键性质：判定只读墙。玩家与其它箱子都可能让某一推动暂时不可行，但在空场上
// 可行即意味着存在一条把玩家送到位的走廊、且落点为几何空地 —— 这些都是地图
// 的静态事实，不随箱子数量变化。所以表对每张地图只算一次，搜索时按坐标查。
//
// 表按格存 4 位，第 i 位为真表示方向 i 不可推。方向位序与 dir 一致。

import "golevel/internal/model"

// Dir 是推动方向的下标，与位图位序一致。
type Dir int

const (
	Up Dir = iota
	Down
	Left
	Right
)

// D 返回方向的行列增量。
func (d Dir) D() (int, int) { return dir[d][0], dir[d][1] }

var dir = [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

// WallGrid 是只由墙构成的位图，作为死锁表的唯一输入。
type WallGrid struct {
	Rows, Cols int
	// Walls 按行优先存放，Walls[r*Cols+c] 为真表示该格是墙，否则是空地。
	Walls []bool
}

// WallsOf 从关卡提取墙位图，忽略箱子、目标与玩家。
func WallsOf(lv *model.Level) WallGrid {
	w := WallGrid{Rows: lv.Rows, Cols: lv.Cols, Walls: make([]bool, lv.Rows*lv.Cols)}
	for r := 0; r < lv.Rows; r++ {
		for c := 0; c < lv.Cols; c++ {
			w.Walls[r*lv.Cols+c] = lv.Walls[model.Pos{R: r, C: c}]
		}
	}
	return w
}

func (w WallGrid) inview(r, c int) bool {
	return r >= 0 && c >= 0 && r < w.Rows && c < w.Cols
}

// IsWall 对越界坐标也返回真，地图外沿因此等同墙体。
func (w WallGrid) IsWall(r, c int) bool {
	if !w.inview(r, c) {
		return true
	}
	return w.Walls[r*w.Cols+c]
}

// Floor 判断某格是否在地图内的空地。
func (w WallGrid) Floor(r, c int) bool { return w.inview(r, c) && !w.Walls[r*w.Cols+c] }

// Table 是预先算好的死锁表，可按坐标查询。
type Table struct {
	Rows, Cols int
	floor      []bool // 地图内的空地
	bits       []uint8
}

const allBlocked uint8 = 0xF

// Build 对墙位图计算死锁表。表只依赖墙。
func Build(w WallGrid) *Table {
	t := &Table{
		Rows: w.Rows, Cols: w.Cols,
		floor: make([]bool, w.Rows*w.Cols),
		bits:  make([]uint8, w.Rows*w.Cols),
	}
	for r := 0; r < w.Rows; r++ {
		for c := 0; c < w.Cols; c++ {
			if w.IsWall(r, c) {
				t.bits[r*w.Cols+c] = allBlocked
				continue
			}
			t.floor[r*w.Cols+c] = true
			var b uint8
			for d := Dir(0); d < 4; d++ {
				if !pushOK(w, r, c, d) {
					b |= 1 << d
				}
			}
			t.bits[r*w.Cols+c] = b
		}
	}
	return t
}

// pushOK 判断在 u 格的箱子能否沿 d 推动。
func pushOK(w WallGrid, r, c int, d Dir) bool {
	dr, dc := dir[d][0], dir[d][1]
	if w.IsWall(r-dr, c-dc) {
		return false // 玩家无处可站
	}
	if w.IsWall(r+dr, c+dc) {
		return false // 落点是墙
	}
	return true
}

// Floor 判断某格是否在地图内的空地，越界与墙均返回假。
func (t *Table) Floor(r, c int) bool {
	if r < 0 || c < 0 || r >= t.Rows || c >= t.Cols {
		return false
	}
	return t.floor[r*t.Cols+c]
}

// Bits 返回某格的推动位图。越界与墙返回 0xF。
func (t *Table) Bits(r, c int) uint8 {
	if !t.Floor(r, c) {
		return allBlocked
	}
	return t.bits[r*t.Cols+c]
}

// CanPush 查询某格能否沿 d 推动。
func (t *Table) CanPush(r, c int, d Dir) bool { return t.Bits(r, c)&(1<<d) == 0 }

// Dead 判断某格是否为死锁位：推动方向全不可用。墙与越界不算死锁位（它们不能放箱子）。
func (t *Table) Dead(r, c int) bool {
	return t.Floor(r, c) && t.Bits(r, c) == allBlocked
}

// Force 返回某格可用的推动方向，即"还能往哪儿推"。
func (t *Table) Force(r, c int) []Dir {
	b := t.Bits(r, c)
	var out []Dir
	for d := Dir(0); d < 4; d++ {
		if b&(1<<d) == 0 {
			out = append(out, d)
		}
	}
	return out
}

// DeadCount 统计空地中的死锁格数。
func (t *Table) DeadCount() int {
	n := 0
	for r := 0; r < t.Rows; r++ {
		for c := 0; c < t.Cols; c++ {
			if t.Dead(r, c) {
				n++
			}
		}
	}
	return n
}

// FloorCount 统计地图内的空地块数。
func (t *Table) FloorCount() int {
	n := 0
	for _, f := range t.floor {
		if f {
			n++
		}
	}
	return n
}
