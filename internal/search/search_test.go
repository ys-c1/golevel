package search

import (
	"testing"

	"golevel/internal/grid"
)

// 该关卡最短步数路径需要 8 次推动，但存在只需 6 次推动的解。
// move-BFS 会返回 8，push 最优 BFS 必须返回 6。
const pushOptimalOnly = "########\n# .$   #\n##    ##\n#  $   #\n#      #\n#      #\n#. @   #\n########\n"

func TestPushOptimalNotMoveOptimal(t *testing.T) {
	lv, err := grid.Parse(pushOptimalOnly)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Solve(lv)
	if err != nil {
		t.Fatalf("应可解: %v", err)
	}
	if res.Pushes != 6 {
		t.Fatalf("最少推动次数应为 6，实际 %d", res.Pushes)
	}
	if len(res.Path) != res.Pushes {
		t.Fatalf("路径长度 %d 与推动次数 %d 不一致", len(res.Path), res.Pushes)
	}
	if res.Moves < res.Pushes {
		t.Fatalf("总步数 %d 不应小于推动次数 %d", res.Moves, res.Pushes)
	}
}

func TestOneBoxPushCount(t *testing.T) {
	lv, err := grid.Parse("######\n#    #\n# @$.#\n#    #\n######\n")
	if err != nil {
		t.Fatal(err)
	}
	res, err := Solve(lv)
	if err != nil {
		t.Fatalf("应可解: %v", err)
	}
	if res.Pushes != 1 {
		t.Fatalf("单箱直线关卡应只需 1 次推动，实际 %d", res.Pushes)
	}
	if res.Moves != 1 {
		t.Fatalf("玩家与箱相邻，应需 1 步移动，实际 %d", res.Moves)
	}
}
