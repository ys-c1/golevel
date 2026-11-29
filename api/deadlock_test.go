package api

import (
	"testing"
)

func mustParse(t *testing.T, text string) *Level {
	t.Helper()
	lv, err := Parse(text)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return lv
}

// TestStrongSupersetOfCorner 证明强判据覆盖角落判据：任何被角落判死的可达布局，
// 也被强判据判死。引理：角落死锁位上的箱子四向都推不动（CornerImpliesStuck），
// 因此强判据的"无可用方向的箱子"条件必然包含角落判据的每一个判死。
func TestStrongSupersetOfCorner(t *testing.T) {
	for _, lt := range ExperimentLevels {
		lv := mustParse(t, lt.Text)
		corner := CheckerFor(lv, DeadlockCorner)
		strong := CheckerFor(lv, DeadlockStrong)
		for _, boxes := range reachableBoxLayouts(lv) {
			if corner.Dead(boxes) && !strong.Dead(boxes) {
				t.Fatalf("%s: 角落判死但强判据漏判: %v", lt.Name, boxes)
			}
		}
	}
}

// TestStrongStrictlyStronger 证明强判据严强于角落判据：四组关卡上都存在可达布局，
// 强判据判死而角落判据不判；并核对这些布局都不是完成态（否则就成了误剪）。
func TestStrongStrictlyStronger(t *testing.T) {
	ws := PairOnlyWitnesses(ExperimentLevels)
	seen := map[string]int{}
	for _, w := range ws {
		if w.Solved {
			t.Fatalf("%s: 强判据把完成态判成死锁: %v", w.Level, w.Boxes)
		}
		seen[w.Level]++
	}
	for _, lt := range ExperimentLevels {
		if seen[lt.Name] == 0 {
			t.Fatalf("%s: 未找到强判据独有的死锁布局", lt.Name)
		}
	}
	if t.Failed() || testing.Verbose() {
		t.Logf("强判据独有死锁布局: %d 处", len(ws))
		for _, w := range ws[:min(4, len(ws))] {
			t.Logf("  %s %v", w.Level, w.Boxes)
		}
	}
}

func solvedBoxes(lv *Level, boxes [][2]int) bool {
	for _, b := range boxes {
		if !lv.Goals[Pos{R: b[0], C: b[1]}] {
			return false
		}
	}
	return true
}

// TestLiteralPairOverPrunesGoalState 复现例会上字面版判据的误伤：tunnel 关卡的
// 完成态里两箱恰好互顶且都无可用方向，字面版把它剪掉，导致本可解的关卡被判无解。
func TestLiteralPairOverPrunesGoalState(t *testing.T) {
	var lv *Level
	for _, lt := range ExperimentLevels {
		if lt.Name == "tunnel" {
			lv = mustParse(t, lt.Text)
		}
	}
	goal := MakeState([]Pos{{R: 3, C: 4}, {R: 3, C: 5}})
	if !solvedBoxes(lv, goal) {
		t.Fatal("测试前提：该布局应是完成态")
	}
	if !CheckerFor(lv, DeadlockPairLiteral).Dead(goal) {
		t.Fatal("字面版判据应把该完成态判成死锁（这正是它的缺陷）")
	}
	if CheckerFor(lv, DeadlockStrong).Dead(goal) {
		t.Fatal("采用版判据不应把完成态判成死锁")
	}
	if _, err := Solve(lv, withDeadlock(DeadlockPairLiteral)); err == nil {
		t.Fatal("字面版判据应把 tunnel 整关误判为无解")
	}
	if _, err := Solve(lv, withDeadlock(DeadlockStrong)); err != nil {
		t.Fatalf("采用版判据应能解出 tunnel: %v", err)
	}
}

// TestMistakenPruneIsRealSolution 验收误剪取证：被朴素判据剪掉的"活路"，把它自己
// 记录的续解拼上后，重放应确实到达完成态。
func TestMistakenPruneIsRealSolution(t *testing.T) {
	ms := FindMistakes(ExperimentLevels, DeadlockNaive)
	if len(ms) == 0 {
		t.Fatal("应至少复现一处剪枝过度")
	}
	for _, x := range ms {
		var lv *Level
		for _, lt := range ExperimentLevels {
			if lt.Name == x.Level {
				lv = mustParse(t, lt.Text)
			}
		}
		path := append(append([]string(nil), x.Prefix...), x.Suffix...)
		steps, err := Trace(lv, path)
		if err != nil {
			t.Fatalf("%s: 误剪取证走法不合法: %v", x.Level, err)
		}
		if !Solved(steps[len(steps)-1].Level) {
			t.Fatalf("%s: 误剪取证走法未到完成态", x.Level)
		}
	}
}

// TestStrongNeverLosesSolution 采用版强判据在四组关卡上都应解出与不剪枝相同的推动数。
func TestStrongNeverLosesSolution(t *testing.T) {
	for _, lt := range ExperimentLevels {
		lv := mustParse(t, lt.Text)
		want, err := Solve(lv, withDeadlock(DeadlockOff))
		if err != nil {
			t.Fatalf("%s 基线无解: %v", lt.Name, err)
		}
		got, err := Solve(lv, withDeadlock(DeadlockStrong))
		if err != nil {
			t.Fatalf("%s 强判据误判无解: %v", lt.Name, err)
		}
		if got.Pushes != want.Pushes {
			t.Fatalf("%s 推动数被改变: got %d want %d", lt.Name, got.Pushes, want.Pushes)
		}
	}
}

// TestPruneRateRisesWithBoxes 检验剪枝率随箱数正相关：按 2、3、4 三档统计，
// 采用版强判据的档内剪枝率应严格递增。
func TestPruneRateRisesWithBoxes(t *testing.T) {
	groups := GroupByBoxes(ExperimentLevels, withDeadlock(DeadlockStrong))
	var got []float64
	for _, g := range groups {
		if g.Boxes == 2 || g.Boxes == 3 || g.Boxes == 4 {
			got = append(got, g.Rate)
		}
	}
	if len(got) != 3 {
		t.Fatalf("应有二、三、四三档，实得 %d 档", len(got))
	}
	if !(got[0] < got[1] && got[1] < got[2]) {
		t.Fatalf("剪枝率未随箱数递增: %.4f %.4f %.4f", got[0], got[1], got[2])
	}
}

func withDeadlock(m DeadlockMode) Options {
	opt := DefaultOptions()
	opt.Deadlock = m
	return opt
}
