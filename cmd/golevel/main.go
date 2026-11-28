package main

import (
	"flag"
	"fmt"
	"os"

	"golevel/api"
	"golevel/internal/deadlock"
)

const sample = "######\n#    #\n# @$.#\n#    #\n######\n"

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "solve":
		cmdSolve(os.Args[2:])
	case "map":
		cmdMap(os.Args[2:])
	case "groups":
		cmdGroups()
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: golevel <solve|map|groups> [flags]")
	os.Exit(2)
}

func load(path string) *api.Level {
	text := sample
	if path != "" {
		b, err := os.ReadFile(path)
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
	return lv
}

func cmdSolve(args []string) {
	fs := flag.NewFlagSet("solve", flag.ContinueOnError)
	path := fs.String("file", "", "关卡文件，留空用内置样例")
	if err := fs.Parse(args); err != nil {
		os.Exit(2)
	}
	lv := load(*path)
	res, err := api.Solve(lv, api.DefaultOptions())
	if err != nil {
		fmt.Fprintln(os.Stderr, "solve failed:", err)
		os.Exit(1)
	}
	fmt.Printf("pushes=%d moves=%d boxes=%d\n", res.Pushes, res.Moves, len(lv.Boxes))
}

// cmdMap 打印死锁表：按坐标逐格标注死锁位（X）与安全位（.），并附推动方向。
func cmdMap(args []string) {
	fs := flag.NewFlagSet("map", flag.ContinueOnError)
	path := fs.String("file", "", "关卡文件，留空用内置样例")
	detail := fs.String("at", "", "查单格，格式 r,c")
	if err := fs.Parse(args); err != nil {
		os.Exit(2)
	}
	lv := load(*path)
	tab := api.DeadlockTable(lv)

	if *detail != "" {
		var r, c int
		if _, err := fmt.Sscanf(*detail, "%d,%d", &r, &c); err != nil {
			fmt.Fprintln(os.Stderr, "at 需为 r,c")
			os.Exit(2)
		}
		fmt.Printf("(%d,%d) dead=%v 可推方向=%v\n", r, c, tab.Dead(r, c), tab.Force(r, c))
		return
	}

	fmt.Print(renderTable(tab))
	fmt.Printf("floor=%d dead=%d frac=%.4f\n", tab.FloorCount(), tab.DeadCount(),
		deadlock.Frac(tab.DeadCount(), tab.FloorCount()))
}

// renderTable 用墙、死锁位与安全位画出来。
func renderTable(tab *api.Table) string {
	out := ""
	for r := 0; r < tab.Rows; r++ {
		for c := 0; c < tab.Cols; c++ {
			switch {
			case !tab.Floor(r, c):
				out += "#"
			case tab.Dead(r, c):
				out += "X"
			default:
				out += "."
			}
		}
		out += "\n"
	}
	return out
}

// cmdGroups 打印四组地图的占比与误标。
func cmdGroups() {
	fmt.Printf("%-8s %-8s %-4s %-4s %-4s %-8s %-8s %-4s %-4s\n",
		"尺寸", "类型", "箱子", "空地", "死锁", "占比/空地", "占比/网格", "误标", "漏标")
	for _, g := range deadlock.RunGroups() {
		fmt.Printf("%-8s %-8s %-4d %-4d %-4d %-8.4f %-8.4f %-4d %-4d\n",
			fmt.Sprintf("%dx%d", g.Rows, g.Cols), g.Name, g.Boxes, g.Floor, g.TableDead,
			g.WithBoxesFrac, g.WithBoxesGrid, g.FalseDead, g.Missed)
	}
	fmt.Printf("实测占比（逐格模拟）：")
	first := true
	for _, g := range deadlock.RunGroups() {
		if !first {
			fmt.Printf("；")
		}
		first = false
		fmt.Printf("%dx%d %s %.4f", g.Rows, g.Cols, g.Name, g.MeasuredFrac)
	}
	fmt.Printf("\n同墙异箱：")
	first = true
	for _, g := range deadlock.RunGroups() {
		if !first {
			fmt.Printf("；")
		}
		first = false
		fmt.Printf("%dx%d %s %v", g.Rows, g.Cols, g.Name, g.WithBoxesFrac == g.NoBoxesFrac)
	}
	fmt.Printf("\n")
}
