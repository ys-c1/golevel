package deadlock

// 四组测试地图与占比重算。
//
// 两组尺寸（8×8、12×12），每组两类墙布：
//   - rooms：外圈墙 + 四角内缩一格，出现真正的双面墙死格；
//   - pillars：外圈墙 + 中心十字墙柱，出现大量单面贴墙的活格与背面贴墙的死格。
//
// 每组同时生成两张墙完全相同、箱子数不同的关卡（一张含若干箱子、一张零箱子），
// 用来验证占比只随墙走。占比按格数算：表中死锁格数 / 空地格数。
// 实测由 Auditor 逐格摆箱、模拟玩家行走得出，表与实测必须逐格一致。

import "golevel/internal/model"

// MapSpec 是一张固定墙布局的地图模板。
type MapSpec struct {
	Name       string
	Rows, Cols int
	Open       []model.Pos // 空地坐标；其余格为墙
}

// Level 按给定箱子与玩家生成关卡。目标与箱子同值，只为满足 Parse 的等式约束；
// 死锁表不看目标。
func (m MapSpec) Level(boxes []model.Pos, player model.Pos) *model.Level {
	lv := &model.Level{
		Rows: m.Rows, Cols: m.Cols,
		Walls: map[model.Pos]bool{}, Goals: map[model.Pos]bool{},
		Player: player,
	}
	open := map[model.Pos]bool{}
	for _, p := range m.Open {
		open[p] = true
	}
	for r := 0; r < m.Rows; r++ {
		for c := 0; c < m.Cols; c++ {
			if p := (model.Pos{R: r, C: c}); !open[p] {
				lv.Walls[p] = true
			}
		}
	}
	for _, b := range boxes {
		lv.Boxes = append(lv.Boxes, b)
		lv.Goals[b] = true
	}
	lv.Goals[player] = true
	return lv
}

// rooms 是外圈墙 + 四角各缺一格。
func rooms(rows, cols int) MapSpec {
	m := MapSpec{Name: "rooms", Rows: rows, Cols: cols}
	for r := 1; r < rows-1; r++ {
		for c := 1; c < cols-1; c++ {
			m.Open = append(m.Open, model.Pos{R: r, C: c})
		}
	}
	m.Open = drop(m.Open,
		model.Pos{R: 1, C: 1}, model.Pos{R: 1, C: cols - 2},
		model.Pos{R: rows - 2, C: 1}, model.Pos{R: rows - 2, C: cols - 2})
	return m
}

// pillars 是外圈墙 + 中心由五格墙组成的十字柱。
func pillars(rows, cols int) MapSpec {
	m := MapSpec{Name: "pillars", Rows: rows, Cols: cols}
	for r := 1; r < rows-1; r++ {
		for c := 1; c < cols-1; c++ {
			m.Open = append(m.Open, model.Pos{R: r, C: c})
		}
	}
	midR, midC := rows/2, cols/2
	m.Open = drop(m.Open,
		model.Pos{R: midR, C: midC},
		model.Pos{R: midR - 1, C: midC}, model.Pos{R: midR + 1, C: midC},
		model.Pos{R: midR, C: midC - 1}, model.Pos{R: midR, C: midC + 1})
	return m
}

func drop(ps []model.Pos, gone ...model.Pos) []model.Pos {
	set := map[model.Pos]bool{}
	for _, p := range gone {
		set[p] = true
	}
	out := make([]model.Pos, 0, len(ps))
	for _, p := range ps {
		if !set[p] {
			out = append(out, p)
		}
	}
	return out
}

// Families 返回四组地图：两组尺寸 × 两类墙布。
func Families() []MapSpec {
	return []MapSpec{
		rooms(8, 8), pillars(8, 8),
		rooms(12, 12), pillars(12, 12),
	}
}

// Frac 是死锁格占比，按格数算。分母取可标格（空地），因为死锁位只在能放箱子的
// 格上有意义；另有 GridFrac 以整张网格（含墙）为分母，两种口径一并给出。
func Frac(dead, floor int) float64 {
	if floor == 0 {
		return 0
	}
	return float64(dead) / float64(floor)
}

// GridFrac 以整张网格的格数为分母。
func GridFrac(dead, rows, cols int) float64 {
	if rows*cols == 0 {
		return 0
	}
	return float64(dead) / float64(rows*cols)
}

// GroupResult 是一组地图的占比与误标记录。
type GroupResult struct {
	Name          string
	Rows, Cols    int
	Floor         int     // 空地格数
	Total         int     // 整张网格的格数
	TableDead     int     // 表中死锁格数
	WithBoxesFrac float64 // 含箱图占比（分母为空地）
	NoBoxesFrac   float64 // 零箱图占比（分母为空地）
	WithBoxesGrid float64 // 含箱图占比（分母为整张网格）
	NoBoxesGrid   float64 // 零箱图占比（分母为整张网格）
	Boxes         int     // 含箱图的箱子数
	// Measured 是实测死锁格数（逐格模拟），MeasuredFrac 为占比。
	Measured     int
	MeasuredFrac float64
	// 误标：表判死而实测活 / 表判活而实测死。
	FalseDead, Missed int
	// 两个"只看墙"的错误做法各有几格与实测不符。
	AnyWallWrong, DestOnlyWrong int
}
