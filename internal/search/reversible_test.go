package search

import (
	"testing"

	"golevel/internal/grid"
)

// 构造的"可解却不可逆"关卡：箱子只能沿第 2 行右推到目标，
// 最后一推之后玩家无法绕到箱子背后（(2,5) 是墙）。
const oneWay = "######\n" +
	"#    #\n" +
	"#@$ .#\n" +
	"######\n"

// 全可逆关卡：推完后玩家可以经第 2 行绕到箱子背后 (1,4)。
const twoWay = "######\n" +
	"#@$. #\n" +
	"#    #\n" +
	"######\n"

func TestSolvableButIrreversible(t *testing.T) {
	lv, err := grid.Parse(oneWay)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Solve(lv)
	if err != nil {
		t.Fatalf("应可解: %v", err)
	}
	if res.Pushes != 2 {
		t.Fatalf("推动数应为 2，得 %d", res.Pushes)
	}
	pushes := Replay(lv, res.Path)
	if len(pushes) != 2 || pushes[0].Dir != "r" || pushes[1].Dir != "r" {
		t.Fatalf("推动序列应为两次向右: %+v", pushes)
	}
	if _, err := SolveReversible(lv); err == nil {
		t.Fatal("应不可逆")
	}
	stuck, ok := FirstStuck(lv, res.Path)
	if !ok {
		t.Fatal("应找到卡死推动")
	}
	if stuck.To.R != 2 || stuck.To.C != 4 {
		t.Fatalf("卡死坐标应为 (2,4)，得 (%d,%d)", stuck.To.R, stuck.To.C)
	}
}

func TestReversible(t *testing.T) {
	lv, err := grid.Parse(twoWay)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SolveReversible(lv); err != nil {
		t.Fatalf("应可逆: %v", err)
	}
}
