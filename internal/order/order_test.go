package order

import (
	"testing"

	"golevel/internal/model"
)

// 四关的核心对照数字：全排列 n!、可行次序、被堵死条数、可行占比。
func TestAnalyzeCounts(t *testing.T) {
	entries, err := Levels()
	if err != nil {
		t.Fatalf("关卡构造失败: %v", err)
	}
	want := []struct {
		total, feasible, gap int
		ratio                float64
	}{
		{6, 1, 5, 1.0 / 6.0},    // L1 三箱单竖井
		{6, 3, 3, 1.0 / 2.0},    // L2 竖井+独立箱
		{24, 6, 18, 1.0 / 4.0},  // L3 双竖井
		{24, 1, 23, 1.0 / 24.0}, // L4 四箱单竖井
	}
	for i, e := range entries {
		rep := Analyze(e)
		w := want[i]
		if rep.Total != w.total || rep.Feasible != w.feasible || rep.Gap != w.gap {
			t.Errorf("%s: total=%d feasible=%d gap=%d，期望 total=%d feasible=%d gap=%d",
				rep.Name, rep.Total, rep.Feasible, rep.Gap, w.total, w.feasible, w.gap)
		}
		if absF(rep.Ratio-w.ratio) > 1e-9 {
			t.Errorf("%s: ratio=%.4f，期望 %.4f", rep.Name, rep.Ratio, w.ratio)
		}
		if rep.Total != factorial(rep.N) {
			t.Errorf("%s: 全排列 %d != %d!", rep.Name, rep.Total, rep.N)
		}
		// 被堵死条数必须等于不可行排列数，且每条不可行排列都有堵点取证。
		infeasible := 0
		for _, o := range rep.Orders {
			if !o.OK {
				infeasible++
			}
		}
		if infeasible != rep.Gap || len(rep.Witnesses) != rep.Gap {
			t.Errorf("%s: 不可行=%d gap=%d 取证数=%d 不一致",
				rep.Name, infeasible, rep.Gap, len(rep.Witnesses))
		}
	}
}

// 每个堵点取证都必须落在某条几何约束声明的争用格上，且占道/受阻箱与约束一致。
func TestWitnessMatchesConstraint(t *testing.T) {
	entries, _ := Levels()
	for _, e := range entries {
		rep := Analyze(e)
		type pair struct{ blocker, blocked int }
		cons := map[pair]bool{}
		for _, c := range e.Order {
			cons[pair{c.After, c.Before}] = true
		}
		for _, w := range rep.Witnesses {
			if !cons[pair{w.Blocker, w.Blocked}] {
				t.Errorf("%s: 堵点 箱%d→箱%d 不在几何约束内", rep.Name, w.Blocker, w.Blocked)
			}
			if w.Cell == (model.Pos{}) {
				t.Errorf("%s: 堵点格为零值，取证失败", rep.Name)
			}
		}
	}
}

// 可行次序必须满足全部几何先后约束（静态约束是 BFS 判定的独立交叉校验）。
func TestFeasibleOrdersSatisfyConstraints(t *testing.T) {
	entries, _ := Levels()
	for _, e := range entries {
		rep := Analyze(e)
		for _, o := range rep.Orders {
			if !o.OK {
				continue
			}
			pos := map[int]int{}
			for i, b := range o.Perm {
				pos[b] = i
			}
			for _, c := range e.Order {
				if pos[c.Before] > pos[c.After] {
					t.Errorf("%s: 可行排列 %v 违反约束 箱%d≺箱%d",
						rep.Name, o.Perm, c.Before, c.After)
				}
			}
		}
	}
}

// 排列枚举必须恰好产出 n! 个互不相同的排列。
func TestPermutations(t *testing.T) {
	for n := 1; n <= 5; n++ {
		ps := Permutations(n)
		if len(ps) != factorial(n) {
			t.Fatalf("n=%d 排列数=%d，期望 %d", n, len(ps), factorial(n))
		}
		seen := map[string]bool{}
		for _, p := range ps {
			key := ""
			for _, v := range p {
				key += string(rune('0' + v))
			}
			if seen[key] {
				t.Fatalf("n=%d 出现重复排列 %v", n, p)
			}
			seen[key] = true
		}
	}
}

func factorial(n int) int {
	r := 1
	for i := 2; i <= n; i++ {
		r *= i
	}
	return r
}

func absF(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
