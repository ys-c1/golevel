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

const symmetricLevel = "#########\n#       #\n#  $ $  #\n#       #\n#   @   #\n#       #\n#  . .  #\n#       #\n#########\n"

// TestSymmetryHelpers 确认对称性包对外暴露的稳定子与轨道大小可用。
func TestSymmetryHelpers(t *testing.T) {
	lv, err := Parse(symmetricLevel)
	if err != nil {
		t.Fatal(err)
	}
	if got := StabilizerSize(lv); got != 2 {
		t.Fatalf("左右对称关卡稳定子应为 2，实得 %d", got)
	}
	if got := OrbitSize(lv); got != 4 {
		t.Fatalf("左右对称关卡轨道应为 4，实得 %d", got)
	}
	// 左右镜像后的关卡应得到相同的规范编码：这就是“两关实为一关”的判据。
	mirrored := Format(mirrorLR(lv))
	if CanonicalKey(lv) != CanonicalKey(mustParse(t, mirrored)) {
		t.Fatal("左右镜像的关卡应有相同的规范编码")
	}
	// 换个不对称关卡，规范编码应不同。
	other := mustParse(t, "#########\n#       #\n#     $ #\n#       #\n#   @   #\n# .     #\n#       #\n#       #\n#########\n")
	if CanonicalKey(lv) == CanonicalKey(other) {
		t.Fatal("不同等价类的规范编码不应相同")
	}
}

// mirrorLR 用纯文本做左右镜像，作为 API 的独立对照。
func mirrorLR(lv *Level) *Level {
	out := &Level{Rows: lv.Rows, Cols: lv.Cols, Walls: map[Pos]bool{}, Goals: map[Pos]bool{}}
	m := func(p Pos) Pos { return Pos{R: p.R, C: lv.Cols - 1 - p.C} }
	for p := range lv.Walls {
		out.Walls[m(p)] = true
	}
	for p := range lv.Goals {
		out.Goals[m(p)] = true
	}
	out.Player = m(lv.Player)
	for _, b := range lv.Boxes {
		out.Boxes = append(out.Boxes, m(b))
	}
	return out
}

func mustParse(t *testing.T, s string) *Level {
	t.Helper()
	lv, err := Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return lv
}
