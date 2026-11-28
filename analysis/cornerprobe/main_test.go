package main

import (
	"testing"

	"golevel/api"
	"golevel/internal/deadlock"
)

// countLevel 统计一关的判据触发/误报状态数，用精确状态图判定可解。
func countLevel(t *testing.T, text string, pred boxPred) (states, hit, fp int) {
	t.Helper()
	lv, err := api.Parse(text)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	g := &graph{}
	g.build(lv)
	for i, s := range g.states {
		if len(hitBoxes(lv, boxesFromKey(s.boxes), pred)) > 0 {
			hit++
			if g.canSolve[i] {
				fp++
			}
		}
	}
	return len(g.states), hit, fp
}

func TestWallOnlyCornerFalsePositiveOnlyOnGoalCorner(t *testing.T) {
	cases := []struct {
		name         string
		text         string
		wantHit      int
		wantFP       int
		goalAtCorner bool
	}{
		// 目标在角，箱子就在角上：全是误报。
		{"B1", b1, 24, 24, true},
		// 目标在角，箱子须推进角：触发 48，误报 24。
		{"B2", b2, 48, 24, true},
		// 角不是目标：触发即真死锁，误报 0。
		{"B3", b3, 24, 0, false},
		// 双箱贴墙冻结，不在角上：判据不触发，漏报。
		{"B4", b4, 0, 0, false},
	}
	for _, c := range cases {
		_, hit, fp := countLevel(t, c.text, wallOnlyCorner)
		if hit != c.wantHit || fp != c.wantFP {
			t.Errorf("%s: hit=%d fp=%d, want hit=%d fp=%d", c.name, hit, fp, c.wantHit, c.wantFP)
		}
		if fp > 0 && !c.goalAtCorner {
			t.Errorf("%s: 误报出现在无目标角的关卡，违反命题", c.name)
		}
	}
}

// TestCurrentCornerHasNoFalsePositive 验证现行实现的目标豁免确实使误报为 0。
func TestCurrentCornerHasNoFalsePositive(t *testing.T) {
	for _, text := range []string{b1, b2, b3, b4} {
		_, _, fp := countLevel(t, text, deadlock.Corner)
		if fp != 0 {
			t.Fatalf("现行 Corner 出现误报 %d", fp)
		}
	}
}

// TestCornerGoalExemption 直接锁死“角上恰有目标不判死锁”这一行为。
func TestCornerGoalExemption(t *testing.T) {
	lv, err := api.Parse(b1)
	if err != nil {
		t.Fatal(err)
	}
	if deadlock.Corner(lv, api.Pos{R: 1, C: 1}) {
		t.Fatal("目标角 (1,1) 不应被判为角落死锁")
	}
	if !wallOnlyCorner(lv, api.Pos{R: 1, C: 1}) {
		t.Fatal("wallOnly 应把目标角 (1,1) 判为角落")
	}
}

// TestProbeMatchesSolver 保证探针的可解判定与产品求解器一致。
func TestProbeMatchesSolver(t *testing.T) {
	for _, grp := range allGroups() {
		for _, l := range grp.levels {
			lv, err := api.Parse(l.text)
			if err != nil {
				t.Fatalf("%s: %v", l.name, err)
			}
			g := &graph{}
			g.build(lv)
			_, solveErr := api.Solve(lv, api.DefaultOptions())
			if (solveErr == nil) != g.canSolve[g.start] {
				t.Fatalf("%s: 探针可解=%v，api.Solve err=%v", l.name, g.canSolve[g.start], solveErr)
			}
		}
	}
}
