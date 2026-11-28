package api

import (
	"testing"
)

const oneBox = "######\n#    #\n# @$.#\n#    #\n######\n"

func TestFormatRoundTrip(t *testing.T) {
	lv, err := Parse(oneBox)
	if err != nil {
		t.Fatal(err)
	}
	again, err := Parse(Format(lv))
	if err != nil {
		t.Fatalf("round trip parse failed: %v", err)
	}
	if len(again.Boxes) != len(lv.Boxes) || again.Player != lv.Player {
		t.Fatal("round trip 后状态不一致")
	}
}

func TestSolveSimple(t *testing.T) {
	lv, err := Parse(oneBox)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Solve(lv, DefaultOptions())
	if err != nil {
		t.Fatalf("应可解: %v", err)
	}
	if res.Pushes < 1 {
		t.Fatalf("推动次数应大于零: %d", res.Pushes)
	}
}

func TestCornerDeadlock(t *testing.T) {
	lv, err := Parse("#####\n#@  #\n# $ #\n#  .#\n#####\n")
	if err != nil {
		t.Fatal(err)
	}
	boxes := [][2]int{{2, 2}}
	if CornerCount(lv, boxes) != 0 {
		t.Fatal("中心格不应判为角落")
	}
	corner := [][2]int{{1, 3}}
	if CornerCount(lv, corner) != 1 {
		t.Fatal("角落格应判为死锁")
	}
}

func TestRejectsNoPlayer(t *testing.T) {
	if _, err := Parse("#####\n# $ #\n#####\n"); err == nil {
		t.Fatal("缺玩家应报错")
	}
}

// 死锁表按坐标查询，且只看墙。
func TestDeadlockTableQuery(t *testing.T) {
	lv, err := Parse("######\n#    #\n# @$.#\n#    #\n######\n")
	if err != nil {
		t.Fatal(err)
	}
	tab := DeadlockTable(lv)
	if !tab.Dead(1, 1) || !tab.Dead(1, 4) || !tab.Dead(3, 1) || !tab.Dead(3, 4) {
		t.Fatal("四角应为死锁位")
	}
	if tab.Dead(1, 2) {
		t.Fatal("上边中点单面贴墙，仍可左右推，不应判死")
	}
	if !tab.CanPush(1, 2, Left) || !tab.CanPush(1, 2, Right) {
		t.Fatal("上边中点应可左右推")
	}
	if tab.CanPush(1, 2, Up) {
		t.Fatal("上边中点不可向上推（背面是墙）")
	}
	if TableDeadCount(lv) != 4 {
		t.Fatalf("死锁格数应为 4，实得 %d", TableDeadCount(lv))
	}
}

// 目标开在死格上：箱子推上去后正好到位，未到位的箱子不裁剪、到位的也不误杀。
func TestGoalOnDeadSquareStillSolvable(t *testing.T) {
	// 目标开在角格，箱子在角格右侧，玩家站在箱子右侧向左推一格即到位。
	lv, err := Parse("######\n#.@$ #\n#    #\n######\n")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	res, err := Solve(lv, DefaultOptions())
	if err != nil {
		t.Fatalf("目标开在死格上应可解: %v", err)
	}
	if res.Pushes != 2 {
		t.Fatalf("箱子距目标两格，应为两推到位，实得 %d", res.Pushes)
	}
}

// 同一关在 CheckTable 开关下解出相同推动数。
func TestSolveAgreesWithAndWithoutTable(t *testing.T) {
	lv, err := Parse("######\n#    #\n# @$.#\n#    #\n######\n")
	if err != nil {
		t.Fatal(err)
	}
	on := DefaultOptions()
	off := on
	off.CheckTable = false
	a, err := Solve(lv, on)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Solve(lv, off)
	if err != nil {
		t.Fatal(err)
	}
	if a.Pushes != b.Pushes {
		t.Fatalf("开关表后推动数不同: %d vs %d", a.Pushes, b.Pushes)
	}
}

// 初始就在死角的箱子，表在起点直接拦下，报无解。
func TestBoxStartsInCornerNoSolution(t *testing.T) {
	lv, err := Parse("#####\n#@  #\n#$ .#\n#   #\n#####\n")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if _, err := Solve(lv, DefaultOptions()); err == nil {
		t.Fatal("箱子在死角应报无解")
	}
	off := DefaultOptions()
	off.CheckTable = false
	if _, err := Solve(lv, off); err == nil {
		t.Fatal("角落死锁独立于表也应报无解")
	}
}
