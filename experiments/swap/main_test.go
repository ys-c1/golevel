package main

import (
	"testing"

	"golevel/api"
)

// 锁定实验结论：反例可复现、两种枚举顺序一致、误判数与误差固定。
func TestCounterexampleL1(t *testing.T) {
	lv, err := api.Parse(L1)
	if err != nil {
		t.Fatal(err)
	}
	if d := degree(lv, lv.Boxes[0]); d != 2 {
		t.Fatalf("(2,2) 通行度应为 2，实际 %d", d)
	}
	if d := degree(lv, lv.Boxes[1]); d != 2 {
		t.Fatalf("(2,6) 通行度应为 2，实际 %d", d)
	}
	if !solveLabeled(lv, "udlr").solvable || !solveLabeled(lv, "rlud").solvable {
		t.Fatal("互换前应可解")
	}
	sw := swappedLevel(lv, 0, 1)
	a, b := solveLabeled(sw, "udlr"), solveLabeled(sw, "rlud")
	if a.solvable || b.solvable {
		t.Fatal("互换后两种枚举顺序都应判定无解")
	}
	if a.states != b.states {
		t.Fatalf("枚举顺序不应改变穷举状态数：%d vs %d", a.states, b.states)
	}
}

func TestFourPairJudgments(t *testing.T) {
	want := []struct {
		name                 string
		degI, degJ           int
		before, after        bool
		misjudged            bool
		coordI, coordJ       [2]int
	}{
		{"P1", 2, 2, true, false, true, [2]int{2, 2}, [2]int{2, 6}},
		{"P2", 4, 4, true, true, false, [2]int{3, 2}, [2]int{3, 4}},
		{"P3", 2, 4, true, true, true, [2]int{2, 2}, [2]int{3, 5}},
		{"P4", 4, 4, true, true, false, [2]int{2, 8}, [2]int{3, 5}},
	}
	mis, errSum := 0, 0
	for k, sp := range pairs {
		lv, err := api.Parse(sp.levelText)
		if err != nil {
			t.Fatal(err)
		}
		w := want[k]
		if got := degree(lv, lv.Boxes[sp.i]); got != w.degI {
			t.Errorf("%s 度i=%d 期望 %d", w.name, got, w.degI)
		}
		if got := degree(lv, lv.Boxes[sp.j]); got != w.degJ {
			t.Errorf("%s 度j=%d 期望 %d", w.name, got, w.degJ)
		}
		before := solveLabeled(lv, "udlr")
		after1 := solveLabeled(swappedLevel(lv, sp.i, sp.j), "udlr")
		after2 := solveLabeled(swappedLevel(lv, sp.i, sp.j), "rlud")
		if before.solvable != w.before || after1.solvable != w.after {
			t.Errorf("%s 可解性不符", w.name)
		}
		if after1.solvable != after2.solvable || after1.pushes != after2.pushes {
			t.Errorf("%s 结论依赖枚举顺序", w.name)
		}
		diff := w.degI - w.degJ
		if diff < 0 {
			diff = -diff
		}
		predictKeep := diff == 0
		if m := predictKeep != (before.solvable == after1.solvable); m != w.misjudged {
			t.Errorf("%s 误判标记不符", w.name)
		}
		if w.misjudged {
			mis++
			errSum += diff
			ci := [2]int{lv.Boxes[sp.i].R, lv.Boxes[sp.i].C}
			cj := [2]int{lv.Boxes[sp.j].R, lv.Boxes[sp.j].C}
			if ci != w.coordI || cj != w.coordJ {
				t.Errorf("%s 误判坐标不符：%v %v", w.name, ci, cj)
			}
		}
	}
	if mis != 2 || errSum != 2 {
		t.Fatalf("误判数=%d 误差=%d，期望 2、2", mis, errSum)
	}
}
