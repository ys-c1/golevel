package deadlock

import (
	"fmt"
	"testing"

	"golevel/internal/model"
)

// 一个简单的房间：外圈墙，内部 3×3 空地。
func roomLevel() *model.Level {
	return MapSpec{
		"room", 5, 5,
		posList(1, 1, 1, 2, 1, 3, 2, 1, 2, 2, 2, 3, 3, 1, 3, 2, 3, 3),
	}.Level(nil, model.Pos{R: 2, C: 2})
}

func TestDeadSquareNeedsPushDirection(t *testing.T) {
	lv := roomLevel()
	tab := Build(WallsOf(lv))

	// 角格 (1,1)：上、左两面墙，没有任何推动方向。
	if !tab.Dead(1, 1) {
		t.Fatal("角格应为死锁位")
	}
	if got := len(tab.Force(1, 1)); got != 0 {
		t.Fatalf("角格可用推动方向应为 0，实得 %d", got)
	}
	// 贴墙但对面有路：(1,2) 上贴墙，但可向上推（玩家在 (2,2)、落点外越界为墙）——
	// 向上不可推；可向下推吗？玩家须在 (0,2)（墙），不可；可左右推，故是活格。
	if tab.Force(1, 2) == nil {
		t.Fatal("单面贴墙的中间格应至少有一个推动方向")
	}
	if tab.Dead(1, 2) {
		t.Fatal("单面贴墙的中间格不应判死")
	}
	// 中心格四向都可推。
	if tab.Dead(2, 2) || len(tab.Force(2, 2)) != 4 {
		t.Fatal("中心格应为活格且四向可推")
	}
	// 墙本身不是死锁位（不能放箱子）。
	tab2 := Build(WallsOf(lv))
	if tab2.Dead(0, 0) {
		t.Fatal("墙不应算作死锁位")
	}
	if tab2.Floor(0, 0) {
		t.Fatal("墙不应算作空地")
	}
}

// 判定只与墙有关：墙相同则表逐位相同，与箱子、目标与玩家无关。
func TestTableDependsOnlyOnWalls(t *testing.T) {
	m := rooms(8, 8)
	base := Build(WallsOf(m.Level(nil, m.Open[0])))

	boxes := posList(2, 2, 3, 5, 5, 3)
	other := Build(WallsOf(m.Level(boxes, model.Pos{R: 4, C: 4})))
	if base.Rows != other.Rows || base.Cols != other.Cols {
		t.Fatal("尺寸应一致")
	}
	for r := 0; r < base.Rows; r++ {
		for c := 0; c < base.Cols; c++ {
			if base.Bits(r, c) != other.Bits(r, c) {
				t.Fatalf("格 (%d,%d) 的位图随箱子/目标/玩家变化", r, c)
			}
		}
	}
	if base.DeadCount() != other.DeadCount() {
		t.Fatal("死锁格数应只随墙变化")
	}
}

// 表与逐格实测一致，且"任一邻墙即死"和"只查落点"都会漏。
func TestTableMatchesSimulation(t *testing.T) {
	for _, m := range Families() {
		lv := m.Level(nil, m.Open[0])
		w := WallsOf(lv)
		tab := Build(w)
		res := NewAuditor(w, lv.Player).Audit(tab)
		if res.FalseDead != 0 || res.MissedDead != 0 {
			t.Fatalf("%s: 表与实测不符，误标 %d 漏标 %d", m.Name, res.FalseDead, res.MissedDead)
		}
		if res.Dead != res.OracleDead {
			t.Fatalf("%s: 表中死锁格 %d，实测 %d", m.Name, res.Dead, res.OracleDead)
		}
		t.Logf("%s %dx%d 空地=%d 死锁=%d 占比=%.4f AnyWall错=%d DestOnly错=%d",
			m.Name, m.Rows, m.Cols, res.Floor, res.Dead, Frac(res.Dead, res.Floor),
			res.AnyWallWrong, res.DestOnlyWrong)
		if res.AnyWallWrong == 0 {
			t.Fatalf("%s: 期望「任一邻墙即死」会误标，实际 0", m.Name)
		}
		if res.DestOnlyWrong == 0 {
			t.Fatalf("%s: 期望「只查落点」会漏标，实际 0", m.Name)
		}
	}
}

// 只查落点会漏掉"背面贴墙"的死格，必须有坐标能体现。
func TestDestOnlyMissesBackWall(t *testing.T) {
	m := rooms(8, 8)
	tab := Build(WallsOf(m.Level(nil, m.Open[0])))
	aud := NewAuditor(WallsOf(m.Level(nil, m.Open[0])), m.Open[0])
	found := false
	for r := 0; r < tab.Rows && !found; r++ {
		for c := 0; c < tab.Cols; c++ {
			if !tab.Floor(r, c) {
				continue
			}
			if tab.Dead(r, c) && !aud.DestOnly(r, c) {
				found = true
				t.Logf("落点有路但背面贴墙的死格：(%d,%d)", r, c)
				break
			}
		}
	}
	if !found {
		t.Fatal("未找到「只查落点」会漏的死格")
	}
}

// 表格能按坐标查询，且查询与 Build 的结论自洽。
func TestCoordinateQuery(t *testing.T) {
	lv := rooms(8, 8).Level(nil, model.Pos{R: 1, C: 2})
	tab := Build(WallsOf(lv))
	for r := 0; r < tab.Rows; r++ {
		for c := 0; c < tab.Cols; c++ {
			if !tab.Floor(r, c) {
				continue
			}
			var ok int
			for d := Dir(0); d < 4; d++ {
				if tab.CanPush(r, c, d) {
					ok++
				}
			}
			if (ok == 0) != tab.Dead(r, c) {
				t.Fatalf("格 (%d,%d) 的查询与 Dead 不一致", r, c)
			}
			if ok != len(tab.Force(r, c)) {
				t.Fatalf("格 (%d,%d) 的 CanPush 与 Force 不一致", r, c)
			}
		}
	}
}

// 角格集合是死锁格集合的子集：旧角落判定不误报，但会漏。
func TestCornerImpliesDead(t *testing.T) {
	for _, m := range Families() {
		lv := m.Level(nil, m.Open[0])
		tab := Build(WallsOf(lv))
		var corners int
		for _, p := range m.Open {
			if cornerByWalls(lv, p) {
				corners++
				if !tab.Dead(p.R, p.C) {
					t.Fatalf("%s: 角格 (%d,%d) 未被表判死", m.Name, p.R, p.C)
				}
			}
		}
		if corners == 0 {
			t.Fatalf("%s: 应有角格", m.Name)
		}
		cells := 0
		for r := 0; r < tab.Rows; r++ {
			for c := 0; c < tab.Cols; c++ {
				if tab.Dead(r, c) {
					cells++
				}
			}
		}
		if cells < corners {
			t.Fatalf("%s: 死锁格 %d 少于角格 %d", m.Name, cells, corners)
		}
	}
}

// cornerByWalls 是只按墙判的角格定义，相当于旧 Corner 去掉目标例外。
func cornerByWalls(lv *model.Level, p model.Pos) bool {
	up := lv.Walls[model.Pos{R: p.R - 1, C: p.C}] || p.R == 0
	down := lv.Walls[model.Pos{R: p.R + 1, C: p.C}] || p.R == lv.Rows-1
	left := lv.Walls[model.Pos{R: p.R, C: p.C - 1}] || p.C == 0
	right := lv.Walls[model.Pos{R: p.R, C: p.C + 1}] || p.C == lv.Cols-1
	return (up && left) || (up && right) || (down && left) || (down && right)
}

func TestRunGroups(t *testing.T) {
	got := RunGroups()
	if len(got) != 4 {
		t.Fatalf("应有四组，实得 %d", len(got))
	}
	for _, g := range got {
		if g.FalseDead != 0 || g.Missed != 0 {
			t.Fatalf("%s: 误标 %d 漏标 %d", g.Name, g.FalseDead, g.Missed)
		}
		if g.WithBoxesFrac != g.NoBoxesFrac {
			t.Fatalf("%s: 箱子数不同导致占比变化 %.6f vs %.6f", g.Name, g.WithBoxesFrac, g.NoBoxesFrac)
		}
		if g.TableDead != g.Measured {
			t.Fatalf("%s: 表中占比与实测不扣：%d vs %d", g.Name, g.TableDead, g.Measured)
		}
		fmt.Printf("%d×%d %-8s 箱子=%d 空地=%d 死锁=%d 占比=%.4f 实测占比=%.4f 误标=%d 漏标=%d\n",
			g.Rows, g.Cols, g.Name, g.Boxes, g.Floor, g.TableDead,
			g.WithBoxesFrac, g.MeasuredFrac, g.FalseDead, g.Missed)
	}
}

func posList(rc ...int) []model.Pos {
	out := make([]model.Pos, 0, len(rc)/2)
	for i := 0; i+1 < len(rc); i += 2 {
		out = append(out, model.Pos{R: rc[i], C: rc[i+1]})
	}
	return out
}
