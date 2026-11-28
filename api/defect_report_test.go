package api

import (
	"fmt"
	"testing"
)

// 四组关卡：{8x8, 10x10} × {误判组（可通关但被现有判据判死锁）, 漏判组（真死锁但现有判据放过）}。
// 坐标以左上为 (0,0)，按 (行,列) 报告。

// 误判组 8x8：Frozen 只看箱对轴向两端是否墙，不看垂直方向可逃逸。
var fp8 = []string{
	// 箱 (2,3)(2,4)，两端 (2,2)(2,5) 是墙，Frozen 判死锁；
	// 但上下皆空，两箱各向下推一次即通关。
	"########\n" +
		"#      #\n" +
		"# #$$# #\n" +
		"#  ..  #\n" +
		"#  @   #\n" +
		"#      #\n" +
		"#      #\n" +
		"########\n",
	// 箱 (3,2)(4,2)，两端 (2,2)(5,2) 是墙，Frozen 判死锁；
	// 但左右皆空，两箱各向右推两次即通关。
	"########\n" +
		"#      #\n" +
		"#  #   #\n" +
		"#  $.  #\n" +
		"#  $.  #\n" +
		"#  #   #\n" +
		"#  @   #\n" +
		"########\n",
}

// 漏判组 8x8：两箱在通道里互相顶死，不在角落，Frozen 因轴向两端不全是墙而放过。
var fn8 = []string{
	// 箱 (2,3)(2,4)：上下皆墙，轴向两端 (2,2)(2,5) 是空格。
	// 沿轴推动被对方挡住，垂直方向被墙挡住，两箱均不可动。
	"########\n" +
		"# ###  #\n" +
		"#  $$  #\n" +
		"# ###  #\n" +
		"# .  . #\n" +
		"# @    #\n" +
		"#      #\n" +
		"########\n",
	// 箱 (3,3)(4,3)：左右皆墙，轴向两端 (2,3)(5,3) 是空格。
	"########\n" +
		"#      #\n" +
		"#      #\n" +
		"# #$#  #\n" +
		"# #$#  #\n" +
		"#      #\n" +
		"# .@ . #\n" +
		"########\n",
}

// 误判组 10x10。
var fp10 = []string{
	// 箱 (2,4)(2,5)，两端 (2,3)(2,6) 是墙；上下皆空，向下各推一次通关。
	"##########\n" +
		"#        #\n" +
		"#  #$$#  #\n" +
		"#   ..   #\n" +
		"#   @    #\n" +
		"#        #\n" +
		"#        #\n" +
		"#        #\n" +
		"#        #\n" +
		"##########\n",
	// 箱 (3,4)(4,4)，两端 (2,4)(5,4) 是墙；左右皆空，向右各推两次通关。
	"##########\n" +
		"#        #\n" +
		"#   #    #\n" +
		"#   $.   #\n" +
		"#   $.   #\n" +
		"#   #    #\n" +
		"#   @    #\n" +
		"#        #\n" +
		"#        #\n" +
		"##########\n",
}

// 漏判组 10x10。
var fn10 = []string{
	// 箱 (2,4)(2,5)：上下皆墙，轴向两端 (2,3)(2,6) 是空格。
	"##########\n" +
		"#  ###   #\n" +
		"#   $$   #\n" +
		"#  ###   #\n" +
		"#  .  .  #\n" +
		"#  @     #\n" +
		"#        #\n" +
		"#        #\n" +
		"#        #\n" +
		"##########\n",
	// 箱 (3,4)(4,4)：左右皆墙，轴向两端 (2,4)(5,4) 是空格。
	"##########\n" +
		"#        #\n" +
		"#        #\n" +
		"#  #$#   #\n" +
		"#  #$#   #\n" +
		"#        #\n" +
		"#  .  .  #\n" +
		"#   @    #\n" +
		"#        #\n" +
		"##########\n",
}

func boxList(lv *Level) [][2]int {
	out := make([][2]int, len(lv.Boxes))
	for i, b := range lv.Boxes {
		out[i] = [2]int{b.R, b.C}
	}
	return out
}

// judge 返回现有判据（角落死锁 ∨ 冻结箱）是否判死锁，以及各判据命中的箱对。
func judge(lv *Level) (cornerN int, frozen, jammed [][2]Pos) {
	boxes := boxList(lv)
	return CornerCount(lv, boxes), FrozenPairs(lv, boxes), JammedPairs(lv, boxes)
}

func solvable(t *testing.T, lv *Level) bool {
	t.Helper()
	_, err := Solve(lv, DefaultOptions())
	return err == nil
}

func pairStr(p [2]Pos) string {
	return fmt.Sprintf("(%d,%d)&(%d,%d)", p[0].R, p[0].C, p[1].R, p[1].C)
}

// TestDefectReport 逐组核对四组关卡的误判数与漏判数，偏差须为 0。
func TestDefectReport(t *testing.T) {
	groups := []struct {
		name   string
		levels []string
		false_ bool // true=误判组（实际可通关），false=漏判组（实际死锁）
	}{
		{"误判组 8x8", fp8, true},
		{"漏判组 8x8", fn8, false},
		{"误判组 10x10", fp10, true},
		{"漏判组 10x10", fn10, false},
	}
	deviation := 0
	for _, g := range groups {
		miscount := 0 // 误判数或漏判数，视组别而定
		for i, text := range g.levels {
			lv, err := Parse(text)
			if err != nil {
				t.Fatalf("%s 第%d关解析失败: %v", g.name, i+1, err)
			}
			cornerN, frozen, jammed := judge(lv)
			flagged := cornerN > 0 || len(frozen) > 0
			ok := solvable(t, lv)
			t.Logf("%s 第%d关: 可通关=%v 角落命中=%d 冻结箱命中=%d 顶死命中=%d",
				g.name, i+1, ok, cornerN, len(frozen), len(jammed))
			if g.false_ {
				// 误判组：实际可通关，现有判据却判死锁。
				if !ok {
					t.Errorf("%s 第%d关: 实际应可通关", g.name, i+1)
				}
				if !flagged {
					t.Errorf("%s 第%d关: 现有判据应误判为死锁", g.name, i+1)
				}
				if flagged {
					miscount++
				}
				if len(jammed) > 0 {
					t.Errorf("%s 第%d关: 新判据不应引入新的误判，命中 %s", g.name, i+1, pairStr(jammed[0]))
				}
			} else {
				// 漏判组：实际死锁，现有判据放过，新判据应命中并给出箱对坐标。
				if ok {
					t.Errorf("%s 第%d关: 实际应不可通关", g.name, i+1)
				}
				if flagged {
					t.Errorf("%s 第%d关: 现有判据不应命中", g.name, i+1)
				}
				if !flagged {
					miscount++
				}
				if len(jammed) != 1 {
					t.Errorf("%s 第%d关: 新判据应恰好命中一对，实际 %d 对", g.name, i+1, len(jammed))
				} else {
					t.Logf("%s 第%d关: 互相顶死的箱对坐标 (行,列) = %s", g.name, i+1, pairStr(jammed[0]))
				}
			}
		}
		want := len(g.levels)
		t.Logf("%s: 预期误判/漏判 %d，实测 %d", g.name, want, miscount)
		if miscount != want {
			deviation += miscount - want
			if deviation < 0 {
				deviation = -deviation
			}
		}
	}
	t.Logf("四组偏差之和 = %d", deviation)
	if deviation != 0 {
		t.Errorf("偏差应为 0，实际 %d", deviation)
	}
}

// TestJammedCriterionForm 验证新判据的形式：两箱可移动方向集合的交为空。
func TestJammedCriterionForm(t *testing.T) {
	lv, err := Parse(fn8[0])
	if err != nil {
		t.Fatal(err)
	}
	a := Pos{R: 2, C: 3}
	b := Pos{R: 2, C: 4}
	boxes := map[Pos]bool{a: true, b: true}
	ma := MovableDirs(lv, a, boxes)
	mb := MovableDirs(lv, b, boxes)
	t.Logf("M(2,3)=%v M(2,4)=%v", ma, mb)
	// M(2,3)={左}，M(2,4)={右}，交为空。
	if len(ma) != 1 || ma[0] != [2]int{0, -1} {
		t.Fatalf("M(2,3) 应为 {左}，实际 %v", ma)
	}
	if len(mb) != 1 || mb[0] != [2]int{0, 1} {
		t.Fatalf("M(2,4) 应为 {右}，实际 %v", mb)
	}
	for _, da := range ma {
		for _, db := range mb {
			if da == db {
				t.Fatalf("两集合的交应为空，共同元素 %v", da)
			}
		}
	}
}
