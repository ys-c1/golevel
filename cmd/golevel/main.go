package main

import (
	"flag"
	"fmt"
	"os"

	"golevel/api"
)

const sample = "######\n#    #\n# @$.#\n#    #\n######\n"

func main() {
	if len(os.Args) < 2 || os.Args[1] != "solve" {
		fmt.Fprintln(os.Stderr, "usage: golevel solve [--file level.txt]")
		os.Exit(2)
	}
	fs := flag.NewFlagSet("solve", flag.ContinueOnError)
	path := fs.String("file", "", "关卡文件，留空用内置样例")
	if err := fs.Parse(os.Args[2:]); err != nil {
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
	res, err := api.Solve(lv, api.DefaultOptions())
	if err != nil {
		fmt.Fprintln(os.Stderr, "solve failed:", err)
		os.Exit(1)
	}
	fmt.Printf("pushes=%d moves=%d boxes=%d\n", res.Pushes, res.Moves, len(lv.Boxes))
}
