// 命令 diameter 枚举各关卡的全部推动最优解，计算解空间直径、
// 关卡稳定子大小与解轨道，并对照理论估计给出误差。
//
// 用法: go run ./cmd/diameter [--cap N] levels/*.txt
package main

import (
	"flag"
	"fmt"
	"os"
	"sort"

	"golevel/api"
	"golevel/internal/distance"
	"golevel/internal/solutions"
	"golevel/internal/symmetry"
)

// seqKey 把推动序列转成可比较的字符串。
func seqKey(s []solutions.Push) string {
	buf := make([]byte, 0, len(s)*4)
	for _, p := range s {
		buf = append(buf, byte(p.FromR), byte(p.FromC), byte(p.ToR), byte(p.ToC))
	}
	return string(buf)
}

// orbits 计算稳定子群在解集上的轨道大小。
func orbits(lv *api.Level, stab []symmetry.Transform, sols [][]solutions.Push) []int {
	index := make(map[string]int, len(sols))
	for i, s := range sols {
		index[seqKey(s)] = i
	}
	seen := make([]bool, len(sols))
	var sizes []int
	for i := range sols {
		if seen[i] {
			continue
		}
		size := 0
		for _, t := range stab {
			img := symmetry.ApplySolution(t, lv.Rows, lv.Cols, sols[i])
			j, ok := index[seqKey(img)]
			if !ok {
				fmt.Fprintf(os.Stderr, "警告: 对称 %s 把解映到解集之外\n", t.Name)
				continue
			}
			if !seen[j] {
				seen[j] = true
				size++
			}
		}
		sizes = append(sizes, size)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(sizes)))
	return sizes
}

// prefixDiameters 按任意固定顺序给出解集前缀的直径序列，用于检验单调性。
func prefixDiameters(sols [][]solutions.Push) []int {
	out := make([]int, 0, len(sols))
	for k := 1; k <= len(sols); k++ {
		out = append(out, distance.Diameter(sols[:k]))
	}
	return out
}

// predict 由对称性定理给出的直径估计：
// N<=1 时为 0；关卡有非平凡对称时反射轨道含"逆序"解对，估计 2(L-1)；
// 否则不同等长解至少差一对插入删除，取下界 2。
func predict(n, l, stabSize int) int {
	if n <= 1 {
		return 0
	}
	if stabSize >= 2 {
		return 2 * (l - 1)
	}
	return 2
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func main() {
	cap := flag.Int("cap", 100000, "每关最多枚举的解数")
	flag.Parse()
	files := flag.Args()
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "usage: diameter [--cap N] level.txt...")
		os.Exit(2)
	}
	fmt.Printf("%-18s %4s %3s %6s %5s %6s %8s %8s %6s  %s\n",
		"level", "箱", "L", "解数N", "|G|", "轨道", "实测直径", "估计直径", "误差", "前缀直径")
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			fmt.Fprintln(os.Stderr, "read failed:", err)
			os.Exit(1)
		}
		lv, err := api.Parse(string(b))
		if err != nil {
			fmt.Fprintln(os.Stderr, "parse failed:", err)
			os.Exit(1)
		}
		l, sols, truncated, err := solutions.Enumerate(lv, *cap)
		if err != nil {
			fmt.Printf("%-18s 无解: %v\n", f, err)
			continue
		}
		diam := distance.Diameter(sols)
		stab := symmetry.Stabilizer(lv)
		orb := orbits(lv, stab, sols)
		pre := prefixDiameters(sols)
		for k := 1; k < len(pre); k++ {
			if pre[k] < pre[k-1] {
				fmt.Fprintf(os.Stderr, "警告: %s 前缀直径下降 %v\n", f, pre)
			}
		}
		pred := predict(len(sols), l, len(stab))
		note := ""
		if truncated {
			note = "(截断)"
		}
		fmt.Printf("%-18s %4d %3d %6d %5d %6v %8d %8d %6d  %v%s\n",
			f, len(lv.Boxes), l, len(sols), len(stab), orb, diam, pred, abs(pred-diam), pre, note)
	}
}
