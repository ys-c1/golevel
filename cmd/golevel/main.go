package main

import (
	"flag"
	"fmt"
	"os"
	"text/tabwriter"

	"golevel/api"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "report":
		report(os.Args[2:])
	case "solve":
		solve(os.Args[2:])
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: golevel report [--perms] | solve [--file level.txt]")
	os.Exit(2)
}

const sample = "######\n#    #\n# @$.#\n#    #\n######\n"

func solve(args []string) {
	fs := flag.NewFlagSet("solve", flag.ContinueOnError)
	path := fs.String("file", "", "关卡文件，留空用内置样例")
	mode := fs.String("deadlock", "corner", "死锁判据：off|corner|pair|strong|strong+|naive|deadsquare")
	if err := fs.Parse(args); err != nil {
		os.Exit(2)
	}
	text := sample
	if *path != "" {
		b, err := os.ReadFile(*path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "read failed:", err)
			os.Exit(1)
		}
		text = string(b)
	}
	lv, err := api.Parse(text)
	if err != nil {
		fmt.Fprintln(os.Stderr, "parse failed:", err)
		os.Exit(1)
	}
	opt := api.DefaultOptions()
	opt.Deadlock = api.DeadlockMode(*mode)
	res, st, err := api.SolveStats(lv, opt)
	if err != nil {
		fmt.Fprintln(os.Stderr, "solve failed:", err)
		os.Exit(1)
	}
	fmt.Printf("pushes=%d moves=%d boxes=%d path=%s\n", res.Pushes, res.Moves, len(lv.Boxes), api.PathText(res.Path))
	fmt.Printf("expanded=%d generated=%d pruned=%d pruneRate=%.4f\n", st.Expanded, st.Generated, st.Pruned, st.PruneRate())
}

// report 打印四组关卡的剪枝率对照：逐关卡、逐箱档、误剪取证。
func report(args []string) {
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	perms := fs.Bool("perms", false, "额外遍历 24 种方向顺序，给出剪枝率极差作为误差")
	if err := fs.Parse(args); err != nil {
		os.Exit(2)
	}
	modes := []api.DeadlockMode{api.DeadlockCorner, api.DeadlockPairLiteral, api.DeadlockStrong}

	fmt.Println("== 逐关卡剪枝率（剪枝率 = 被剪状态数 / 总扩展数）")
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "关卡\t箱数\t判据\t推动数\t扩展数\t被剪数\t剪枝率\t结果")
	for _, lt := range api.ExperimentLevels {
		for _, m := range modes {
			opt := api.DefaultOptions()
			opt.Deadlock = m
			for _, t := range api.RunTrial([]api.LevelText{lt}, opt) {
				status := "可解"
				if !t.Solved {
					status = "失败"
				}
				fmt.Fprintf(w, "%s\t%d\t%s\t%d\t%d\t%d\t%.4f\t%s\n",
					t.Level, t.Boxes, m, t.Pushes, t.Stats.Expanded, t.Stats.Pruned, t.PruneRate(), status)
			}
		}
	}
	w.Flush()

	fmt.Println("\n== 按箱数分档（档内分子分母分别相加）")
	w = tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "判据\t箱数\t关卡数\t扩展数\t被剪数\t去重被剪\t剪枝率\t去重剪枝率\t误差(极差)")
	for _, m := range modes {
		groups := api.GroupByBoxes(api.ExperimentLevels, withMode(m))
		for _, g := range groups {
			spread := api.PruneRateRange(boxesOnly(api.ExperimentLevels, g.Boxes), m)
			fmt.Fprintf(w, "%s\t%d\t%d\t%d\t%d\t%d\t%.4f\t%.4f\t%.4f\n",
				m, g.Boxes, g.Levels, g.Expanded, g.Pruned, g.PrunedUniq, g.Rate, g.RateUniq, spread.Spread())
		}
	}
	w.Flush()

	fmt.Println("\n== 强判据独有死锁布局（角落判不判、强判据判死）")
	seen := map[string][][2]int{}
	for _, w := range api.PairOnlyWitnesses(api.ExperimentLevels) {
		if _, ok := seen[w.Level]; !ok {
			seen[w.Level] = w.Boxes
		}
	}
	for _, lt := range api.ExperimentLevels {
		if b, ok := seen[lt.Name]; ok {
			fmt.Printf("%s: 例 %v\n", lt.Name, b)
		}
	}

	fmt.Println("\n== 误剪取证")
	for _, m := range []api.DeadlockMode{api.DeadlockPairLiteral, api.DeadlockNaive} {
		ms := api.FindMistakes(api.ExperimentLevels, m)
		if len(ms) == 0 {
			fmt.Printf("%s: 未发现误剪\n", m)
			continue
		}
		for _, x := range ms {
			kind := "活路"
			if x.IsGoal {
				kind = "完成态"
			}
			fmt.Printf("%s: 关卡 %s 被剪%s，前缀=%s 续解=%s 合计推动=%d，被剪箱位=%v\n",
				m, x.Level, kind, api.PathText(x.Prefix), api.PathText(x.Suffix), x.FinalPushes, x.Boxes)
		}
	}

	if *perms {
		fmt.Println("\n== 方向顺序误差（24 种顺序，判据=strong，全关卡合并）")
		r := api.PruneRateRange(api.ExperimentLevels, api.DeadlockStrong)
		fmt.Printf("min=%.4f max=%.4f mean=%.4f 极差=%.4f\n", r.Min, r.Max, r.Mean, r.Spread())
	}
}

func withMode(m api.DeadlockMode) api.Options {
	opt := api.DefaultOptions()
	opt.Deadlock = m
	return opt
}

func boxesOnly(levels []api.LevelText, n int) []api.LevelText {
	var out []api.LevelText
	for _, lt := range levels {
		lv, err := api.Parse(lt.Text)
		if err == nil && len(lv.Boxes) == n {
			out = append(out, lt)
		}
	}
	return out
}
