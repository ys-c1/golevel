package main

import (
	"flag"
	"fmt"
	"os"

	"golevel/api"
	"golevel/internal/search"
)

const sample = "######\n#    #\n# @$.#\n#    #\n######\n"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "solve":
		runSolve(os.Args[2:])
	case "check":
		runCheck(os.Args[2:])
	case "experiment":
		runExperiment(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: golevel <solve|check|experiment> [flags]")
}

func readLevel(fs *flag.FlagSet, args []string) *api.Level {
	path := fs.String("file", "", "关卡文件，留空用内置样例")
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
	return lv
}

func runSolve(args []string) {
	fs := flag.NewFlagSet("solve", flag.ContinueOnError)
	lv := readLevel(fs, args)
	res, err := api.Solve(lv, api.DefaultOptions())
	if err != nil {
		fmt.Fprintln(os.Stderr, "solve failed:", err)
		os.Exit(1)
	}
	fmt.Printf("pushes=%d moves=%d boxes=%d\n", res.Pushes, res.Moves, len(lv.Boxes))
}

// dirName 把方向标记译成中文。
func dirName(ch string) string {
	switch ch {
	case "u":
		return "上"
	case "d":
		return "下"
	case "l":
		return "左"
	case "r":
		return "右"
	}
	return ch
}

// runCheck 逐关核对：可解性、推动序列、可逆性、卡死坐标。
func runCheck(args []string) {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	lv := readLevel(fs, args)
	res, err := search.Solve(lv)
	if err != nil {
		fmt.Println("可解: 否 (", err, ")")
		return
	}
	fmt.Printf("可解: 是  pushes=%d moves=%d\n", res.Pushes, res.Moves)
	for i, p := range search.Replay(lv, res.Path) {
		fmt.Printf("  第%d推 向%s (%d,%d)->(%d,%d)\n", i+1, dirName(p.Dir), p.From.R, p.From.C, p.To.R, p.To.C)
	}
	if _, rerr := search.SolveReversible(lv); rerr == nil {
		fmt.Println("可逆: 是")
		return
	}
	fmt.Println("可逆: 否")
	if stuck, ok := search.FirstStuck(lv, res.Path); ok {
		fmt.Printf("卡死: 第1次不可逆推动向%s，箱子停在 行%d 列%d\n",
			dirName(stuck.Dir), stuck.To.R, stuck.To.C)
	}
}
