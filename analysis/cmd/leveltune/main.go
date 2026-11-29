// Command leveltune 读取候选关卡文件，打印每个可行起点的连通块、
// 首次可推动箱子集合与可解性，用于设计能产生混合可解性的关卡。
package main

import (
	"fmt"
	"os"

	"golevel/analysis/fastsolve"
	"golevel/analysis/startpoint"
	"golevel/internal/grid"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: leveltune <level-file>")
		os.Exit(2)
	}
	b, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	lv, err := grid.Parse(string(b))
	if err != nil {
		fmt.Fprintln(os.Stderr, "parse:", err)
		os.Exit(1)
	}
	fmt.Printf("grid=%dx%d boxes=%d goals=%d\n", lv.Rows, lv.Cols, len(lv.Boxes), len(lv.Goals))
	comps := startpoint.Components(lv)
	for _, cp := range comps {
		var boxes string
		seen := map[[2]int]bool{}
		for _, pu := range cp.Pushes {
			k := [2]int{pu.Box.R, pu.Box.C}
			if !seen[k] {
				seen[k] = true
				boxes += fmt.Sprintf(" (%d,%d)", pu.Box.R, pu.Box.C)
			}
		}
		sample := cp.Cells[0]
		ok, pushes := fastsolve.Solvable(startpoint.WithPlayer(lv, sample))
		fmt.Printf("component %d: cells=%d rep=(%d,%d) pushableBoxes=%s solvable=%v minPushes=%d\n",
			cp.ID, len(cp.Cells), sample.R, sample.C, boxes, ok, pushes)
	}
	solv, total := 0, 0
	for _, p := range startpoint.FeasibleStarts(lv) {
		total++
		if ok, _ := fastsolve.Solvable(startpoint.WithPlayer(lv, p)); ok {
			solv++
		}
	}
	fmt.Printf("STARTS: total=%d solvable=%d unsolvable=%d ratio=%.3f\n",
		total, solv, total-solv, float64(solv)/float64(total))
}
