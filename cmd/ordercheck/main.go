// ordercheck 枚举四组关卡的全部到达次序，输出可行/不可行对照与堵点取证。
package main

import (
	"fmt"
	"strings"

	"golevel/internal/model"
	"golevel/internal/order"
)

func main() {
	entries, err := order.Levels()
	if err != nil {
		panic(err)
	}
	for _, e := range entries {
		rep := order.Analyze(e)
		fmt.Printf("==== %s（箱数 n=%d）====\n", rep.Name, rep.N)
		fmt.Println(indent(e.Map, "    "))
		fmt.Printf("全排列 n! = %d 条，可行次序 = %d 条，被堵死 = %d 条，可行占比 = %.4f\n",
			rep.Total, rep.Feasible, rep.Gap, rep.Ratio)
		fmt.Println("几何先后约束：")
		for _, c := range rep.Constraint {
			fmt.Printf("    箱%d 必须先于 箱%d（争用通道格 %s）\n",
				c.Before, c.After, p(c.Cell))
		}
		fmt.Println("全部排列判定（1=可行，0=不可行）：")
		for _, o := range rep.Orders {
			fmt.Printf("    %s  %d\n", fmtPerm(o.Perm), b2i(o.OK))
		}
		fmt.Println("不可行次序的堵点取证：")
		for _, w := range rep.Witnesses {
			fmt.Printf("    %s：已入位 箱%d 占住通道格 %s，箱%d 无法到达目标（已锁定前缀 %v）\n",
				fmtPerm(w.Perm), w.Blocker, p(w.Cell), w.Blocked, w.Locked)
		}
		fmt.Println()
	}
}

func fmtPerm(p []int) string {
	parts := make([]string, len(p))
	for i, v := range p {
		parts[i] = fmt.Sprintf("%d", v+1)
	}
	return "[" + strings.Join(parts, " ") + "]"
}

func p(q model.Pos) string { return fmt.Sprintf("(r%d,c%d)", q.R, q.C) }

func indent(s, pad string) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	for i, ln := range lines {
		lines[i] = pad + ln
	}
	return strings.Join(lines, "\n")
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
