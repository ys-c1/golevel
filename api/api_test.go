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
