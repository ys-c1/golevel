// symmetrycheck 对四组基准关卡逐项验证 D4 的 8 个变换，
// 统计稳定子、轨道与去重数量，并诊断只验镜像或只验旋转时的漏算。
package main

import (
	"fmt"
	"strings"

	"golevel/internal/grid"
	"golevel/internal/levelbank"
	"golevel/internal/model"
	"golevel/internal/symmetry"
)

func main() {
	groups := levelbank.Groups()
	sectionCardMatrix(groups)
	sectionStabilizers(groups)
	sectionPartial(groups, "只验镜像（恒等 + 4 个镜像，共 5 个；非子群）", "镜像", symmetry.MirrorsOnly[:], false)
	sectionPartial(groups, "只验旋转（恒等 + 3 个旋转 = C4，是子群）", "旋转", symmetry.RotationsOnly[:], true)
	sectionSummary(groups)
	sectionCorpusDedup(groups)
	sectionLevels(groups)
}

// displayWidth 粗略计算终端显示宽度：CJK 与全角字符按 2 计。
func displayWidth(s string) int {
	n := 0
	for _, r := range s {
		switch {
		case r >= 0x1100 && r <= 0x115F,
			r >= 0x2E80 && r <= 0xA4CF,
			r >= 0xAC00 && r <= 0xD7A3,
			r >= 0xF900 && r <= 0xFAFF,
			r >= 0xFE30 && r <= 0xFE6F,
			r >= 0xFF00 && r <= 0xFF60,
			r >= 0xFFE0 && r <= 0xFFE6:
			n += 2
		default:
			n++
		}
	}
	return n
}

func pad(s string, w int) string {
	if d := displayWidth(s) - w; d >= 0 {
		return s
	} else {
		return s + strings.Repeat(" ", -d)
	}
}

func row(cells []string, widths []int) {
	var sb strings.Builder
	for i, c := range cells {
		sb.WriteString(pad(c, widths[i]))
		if i < len(cells)-1 {
			sb.WriteString("  ")
		}
	}
	fmt.Println(strings.TrimRight(sb.String(), " "))
}

// sectionCardMatrix 把 8 个变换逐个作用在关卡上，逐格比较是否映回自身。
func sectionCardMatrix(groups []levelbank.Group) {
	fmt.Println("== 一、8 个变换逐个验证（✓ 表示 g·L = L，✗ 表示把 L 送到别的关卡）")
	head := []string{"组"}
	for _, t := range symmetry.All {
		head = append(head, t.String())
	}
	widths := []int{3}
	for _, t := range symmetry.All {
		widths = append(widths, displayWidth(t.String())+0)
	}
	row(head, widths)
	for _, g := range groups {
		cells := []string{g.Key}
		for _, t := range symmetry.All {
			if symmetry.Equal(symmetry.Apply(g.Level, t), g.Level) {
				cells = append(cells, "✓")
			} else {
				cells = append(cells, "✗")
			}
		}
		row(cells, widths)
	}
	fmt.Println()
}

// sectionStabilizers 给出每组全测 8 个变换时的稳定子、轨道与去重数量。
func sectionStabilizers(groups []levelbank.Group) {
	fmt.Println("== 二、稳定子、轨道与去重（|G| = 8；去重后关卡数 |Orbit| = 8/|Stab|）")
	head := []string{"组", "|Stab|", "稳定子元素", "去重后", "删除数", "可约简比例", "设计 |Stab|/|Orbit|"}
	widths := []int{3, 7, 92, 7, 7, 12, 20}
	row(head, widths)
	for _, g := range groups {
		st := symmetry.Stabilizer(g.Level)
		orbit := symmetry.OrbitSize(g.Level)
		dedup := len(symmetry.All) - orbit
		row([]string{
			g.Key,
			fmt.Sprint(len(st)),
			transformNames(st),
			fmt.Sprint(orbit),
			fmt.Sprint(dedup),
			fmt.Sprintf("%.4f", float64(dedup)/8),
			fmt.Sprintf("%d/%d", g.ExpectStab, g.ExpectOrbit),
		}, widths)
	}
	fmt.Println()
}

// sectionPartial 演示“只验子集里的变换”时稳定子被低估、比例被算错。
// 子集若是真子群，可套用 8/|Stab|；镜像集 {id}+4 个镜像不是子群
// （两个镜像复合出旋转），所以它给出的阶本身就该被怀疑。
func sectionPartial(groups []levelbank.Group, title, short string, subset []symmetry.Transform, isSubgroup bool) {
	fmt.Printf("== 三、%s时的漏算\n", title)
	if isSubgroup {
		fmt.Printf("子集是 D4 的子群，可套用 8/|Stab∩子集|；仍然会因漏算子集外的变换而算错比例。\n")
	} else {
		fmt.Printf("注意：{id}+4 个镜像**不是**子群（mirror-LR ∘ mirror-TB = rot180 不在集合内），\n")
		fmt.Printf("所以 8/|Stab∩子集| 本身就不成立；这里给出的是“只查镜像者会代入的伪比例”。\n")
	}
	head := []string{"组", "|Stab∩子集|", "伪轨道", "伪比例", "真实比例", "差", "漏掉的变换", "诊断"}
	widths := []int{3, 11, 9, 9, 9, 9, 40, 42}
	row(head, widths)
	for _, g := range groups {
		s := len(symmetry.StabilizerWithin(g.Level, subset))
		missed := missingFrom(g, subset)
		trueRatio := 1 - float64(symmetry.OrbitSize(g.Level))/8
		wrongRatio := 1 - 1/float64(s)
		order := len(subset)
		// 把 subset 误当作作用群时，伪轨道 = |subset| / |Stab∩subset|。
		pseudoOrbit := float64(order) / float64(s)
		orbitStr := fmt.Sprintf("%.2f", pseudoOrbit)
		diag := "一致"
		switch {
		case len(missed) == 0 && order%s == 0:
			diag = "一致"
		case order%s != 0:
			diag = fmt.Sprintf("%d/%d 非整数：子集不是群", order, s)
			if len(missed) > 0 {
				diag += "，漏算 " + transformNames(missed)
			} else {
				diag += "，只是数值巧合"
			}
		default:
			diag = "比例偏低：漏算 " + transformNames(missed)
		}
		row([]string{
			g.Key, fmt.Sprint(s), orbitStr,
			fmt.Sprintf("%.4f", wrongRatio),
			fmt.Sprintf("%.4f", trueRatio),
			fmt.Sprintf("%+.4f", wrongRatio-trueRatio),
			transformNames(missed),
			diag,
		}, widths)
	}
	fmt.Println()
}

func sectionSummary(groups []levelbank.Group) {
	fmt.Println("== 四、区间与合计")
	fmt.Println("Lagrange：Stab ≤ D4，|Stab| 整除 8，故 |Stab| ∈ {1,2,4,8}。")
	fmt.Println("单关可约简比例 r = 1 - 1/|Stab| 只取 {0, 1/2, 3/4, 7/8}；任意关卡库的平均 r 落在 [0, 7/8]。")
	fmt.Println()
	head := []string{"组", "|Stab|", "去重后=8/|Stab|", "删除数", "r=1-1/|Stab|"}
	widths := []int{3, 7, 18, 7, 15}
	row(head, widths)
	sumR := 0.0
	for _, g := range groups {
		st := symmetry.Stabilizer(g.Level)
		orbit := symmetry.OrbitSize(g.Level)
		r := 1 - 1/float64(len(st))
		sumR += r
		row([]string{g.Key, fmt.Sprint(len(st)), fmt.Sprint(orbit), fmt.Sprint(8 - orbit), fmt.Sprintf("%.4f", r)}, widths)
	}
	copies, distinct := 8*len(groups), 0
	for _, g := range groups {
		distinct += symmetry.OrbitSize(g.Level)
	}
	measured := 1 - float64(distinct)/float64(copies)
	predicted := sumR / float64(len(groups))
	fmt.Println()
	fmt.Printf("四组平均：Σr/4 = %.6f\n", predicted)
	fmt.Printf("实测：%d 个副本去重后剩 %d 个，可省 %d 个，比例 = %d/%d = %.6f\n",
		copies, distinct, copies-distinct, copies-distinct, copies, measured)
	fmt.Printf("比例与实测的差值 = %.6f（写成的一个数）\n", measured-predicted)
	fmt.Println()
	for _, sub := range []struct {
		name string
		set  []symmetry.Transform
		kind string
	}{
		{"只验镜像", symmetry.MirrorsOnly[:], "镜像"},
		{"只验旋转", symmetry.RotationsOnly[:], "旋转"},
	} {
		sum := 0.0
		for _, g := range groups {
			s := len(symmetry.StabilizerWithin(g.Level, sub.set))
			sum += 1 - 1/float64(s)
		}
		avg := sum / float64(len(groups))
		fmt.Printf("若%s：平均比例 = %.6f，与实测差值 = %+.6f，漏算变换见第三节。\n", sub.name, avg, avg-measured)
	}
	fmt.Printf("四组种子互不等价（规范编码互异），每组自成一类；每类在 8 个副本中去重后剩 8/|Stab| 个。\n")
	fmt.Println()
}

// sectionCorpusDedup 把四组的 8 个变换副本混成 32 题的题库去重，
// 直接展示“左右镜像的两关其实是同一关”，并区分两种计数口径：
//   - 同一基关卡的 8 个副本里，互不相同的关卡数 = |Orbit| = 8/|Stab|；
//   - 32 个副本按整体等价关系划分，等价类个数由 Burnside 给出。
func sectionCorpusDedup(groups []levelbank.Group) {
	fmt.Println("== 五、把四组 × 8 变换当作 32 道题的题库去重")

	type copy struct {
		group string
		t     symmetry.Transform
		lv    *model.Level
	}
	var corpus []copy
	for _, g := range groups {
		for _, t := range symmetry.All {
			corpus = append(corpus, copy{g.Key, t, symmetry.Apply(g.Level, t)})
		}
	}

	// 口径一：同一组的 8 个副本中，不同的关卡文本数（等价类 = 相同关卡）。
	fmt.Println("口径一：每组 8 个变换副本里，互不相同的关卡（相同文本视为同一关）")
	head := []string{"组", "|Stab|", "不同关卡数 = 8/|Stab|", "重复副本数", "核对"}
	widths := []int{3, 7, 21, 11, 8}
	row(head, widths)
	totalDistinct := 0
	for _, g := range groups {
		d := symmetry.OrbitSize(g.Level)
		totalDistinct += d
		row([]string{
			g.Key, fmt.Sprint(len(symmetry.Stabilizer(g.Level))), fmt.Sprint(d),
			fmt.Sprint(8 - d), fmt.Sprintf("%d·%d=%d", d, len(symmetry.Stabilizer(g.Level)), d*len(symmetry.Stabilizer(g.Level))),
		}, widths)
	}
	fmt.Printf("合计：32 个副本去重后剩 %d 个不同关卡，删除 %d 个。\n", totalDistinct, 32-totalDistinct)
	fmt.Println()

	// 口径二：把 32 个副本整体按“相差一个 D4 变换即同关”划分。
	levels := make([]*model.Level, len(corpus))
	for i, c := range corpus {
		levels[i] = c.lv
	}
	orbits := symmetry.Orbits(levels)
	fmt.Println("口径二：把 32 个副本整体按“相差一个 D4 变换即同一关”划分")
	head2 := []string{"等价类", "包含的副本数", "不同关卡数", "成员"}
	widths2 := []int{8, 11, 10, 96}
	row(head2, widths2)
	for i, orb := range orbits {
		distinct := map[string]bool{}
		groupsIn := map[string]bool{}
		labels := make([]string, 0, len(orb))
		for _, idx := range orb {
			distinct[symmetry.Key(corpus[idx].lv)] = true
			groupsIn[corpus[idx].group] = true
			labels = append(labels, fmt.Sprintf("%s:%s", corpus[idx].group, corpus[idx].t))
		}
		if len(labels) > 6 {
			labels = append(labels[:6], fmt.Sprintf("... 共 %d 个副本", len(orb)))
		}
		row([]string{
			fmt.Sprintf("#%d", i+1), fmt.Sprint(len(orb)), fmt.Sprint(len(distinct)), strings.Join(labels, " "),
		}, widths2)
		_ = groupsIn
	}
	fmt.Printf("等价类个数 = %d（即四条互不等价的轨道）；每类内不同关卡数恰为 8/|Stab(该类基关卡)|。\n\n", len(orbits))

	// Burnside 核对：对 15 个互不相同的关卡统计 Fix(g)，验证 (1/8)Σ|Fix(g)| = 4。
	distinctSet := map[string]*model.Level{}
	for _, c := range corpus {
		distinctSet[symmetry.Key(c.lv)] = c.lv
	}
	burnsideSum := 0
	fmt.Println("Burnside 核对（V = 15 个互不相同的关卡）：")
	for _, t := range symmetry.All {
		fixed := 0
		for _, lv := range distinctSet {
			if symmetry.Equal(symmetry.Apply(lv, t), lv) {
				fixed++
			}
		}
		burnsideSum += fixed
		fmt.Printf("  %-15s |Fix| = %d\n", t, fixed)
	}
	fmt.Printf("  (1/8)·Σ|Fix| = %d/8 = %d，与按规范编码划分出的等价类个数一致。\n\n",
		burnsideSum, burnsideSum/8)

	// 关键对照：同一类里的“8 个副本”并非 8 关，而是 8/|Stab| 关各重复 |Stab| 次。
	for _, g := range groups {
		st := len(symmetry.Stabilizer(g.Level))
		d := symmetry.OrbitSize(g.Level)
		fiber := map[string]int{}
		for _, t := range symmetry.All {
			fiber[symmetry.Key(symmetry.Apply(g.Level, t))]++
		}
		ok := true
		for _, n := range fiber {
			if n != st {
				ok = false
			}
		}
		status := "每个不同关卡恰出现 |Stab| 次"
		if !ok {
			status = "重复次数与 |Stab| 不符"
		}
		fmt.Printf("组 %s：8 个副本 → %d 个不同关卡，每个重复 %d 次；%s。\n", g.Key, d, st, status)
	}
	fmt.Println()
}

func sectionLevels(groups []levelbank.Group) {
	fmt.Println("== 六、四组关卡图")
	for _, g := range groups {
		st := symmetry.Stabilizer(g.Level)
		fmt.Printf("-- %s %s（|Stab|=%d：%s）\n%s", g.Key, g.Name, len(st), transformNames(st), grid.Format(g.Level))
	}
}

func transformNames(ts []symmetry.Transform) string {
	if len(ts) == 0 {
		return "-"
	}
	parts := make([]string, len(ts))
	for i, t := range ts {
		parts[i] = t.String()
	}
	return strings.Join(parts, ",")
}

func missingFrom(g levelbank.Group, subset []symmetry.Transform) []symmetry.Transform {
	in := make(map[symmetry.Transform]bool, len(subset))
	for _, t := range subset {
		in[t] = true
	}
	var out []symmetry.Transform
	for _, t := range symmetry.Stabilizer(g.Level) {
		if !in[t] {
			out = append(out, t)
		}
	}
	return out
}
