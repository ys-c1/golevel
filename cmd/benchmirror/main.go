// benchmirror 对四组关卡实测左右镜像合并的状态数收益。
//
// 每组分别跑两遍：
//   - solo：逐关独立 SolveWithStats，状态数直接累加；
//   - batch：CanonicalBatch 按规范化文本重新哈希，镜像对只搜一次。
//
// 每条解都经 Replay 复放校验。输出合并前后状态数、理论与实测
// 可合并占比及二者误差（百分点）。
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"golevel/api"
	"golevel/internal/symmetry"
)

type group struct {
	name   string
	levels []*api.Level
	labels []string
}

func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("未找到 go.mod")
		}
		dir = parent
	}
}

func load() ([]group, error) {
	root0, err := moduleRoot()
	if err != nil {
		return nil, err
	}
	root := filepath.Join(root0, "levels")
	dirs, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var groups []group
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		gd := filepath.Join(root, d.Name())
		files, err := os.ReadDir(gd)
		if err != nil {
			return nil, err
		}
		var names []string
		for _, f := range files {
			if filepath.Ext(f.Name()) == ".txt" {
				names = append(names, f.Name())
			}
		}
		sort.Strings(names)
		g := group{name: d.Name()}
		for _, n := range names {
			text, err := os.ReadFile(filepath.Join(gd, n))
			if err != nil {
				return nil, err
			}
			lv, err := api.Parse(string(text))
			if err != nil {
				return nil, fmt.Errorf("%s: %w", n, err)
			}
			g.levels = append(g.levels, lv)
			g.labels = append(g.labels, n)
			if !symmetry.Symmetric(lv) {
				g.levels = append(g.levels, symmetry.Mirror(lv))
				g.labels = append(g.labels, n+"#mirror")
			}
		}
		groups = append(groups, g)
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].name < groups[j].name })
	return groups, nil
}

func main() {
	groups, err := load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "load failed:", err)
		os.Exit(1)
	}

	fmt.Printf("%-12s %5s %8s %10s %10s %8s %8s\n",
		"组", "关卡", "对称数", "合并前S", "合并后B", "理论q", "实测q")

	var totalLevels, totalHits, totalSolo, totalBatch int
	// 非对称关卡单独累计：合并只对它们生效，误差口径限定在这部分。
	var asymSolo, asymBatch, asymLevels int
	for _, g := range groups {
		// solo：逐关独立搜索。
		solo := 0
		symSolo := 0
		symCount := 0
		for i, lv := range g.levels {
			res, st, err := api.SolveWithStats(lv, api.DefaultOptions())
			if err != nil {
				fmt.Fprintf(os.Stderr, "%s 无解: %v\n", g.labels[i], err)
				os.Exit(1)
			}
			if _, _, _, rerr := api.Replay(lv, res.Path); rerr != nil {
				fmt.Fprintf(os.Stderr, "%s 复放失败: %v\n", g.labels[i], rerr)
				os.Exit(1)
			}
			fmt.Printf("    [%s] explored=%d pushes=%d symmetric=%v\n",
				g.labels[i], st.Explored, res.Pushes, symmetry.Symmetric(lv))
			solo += st.Explored
			if symmetry.Symmetric(lv) {
				symCount++
				symSolo += st.Explored
			} else {
				asymSolo += st.Explored
				asymLevels++
			}
		}
		// batch：规范化镜像缓存。
		batch := api.NewCanonicalBatch()
		for i, lv := range g.levels {
			res, err := batch.Solve(lv)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%s 批求解失败: %v\n", g.labels[i], err)
				os.Exit(1)
			}
			if _, _, _, rerr := api.Replay(lv, res.Path); rerr != nil {
				fmt.Fprintf(os.Stderr, "%s 镜像路径复放失败: %v\n", g.labels[i], rerr)
				os.Exit(1)
			}
		}
		bs := batch.Stats()
		n := len(g.levels)
		qTheory := float64(bs.CacheHit) / float64(n)
		qMeas := float64(solo-bs.Explored) / float64(solo)
		fmt.Printf("%-12s %5d %8d %10d %10d %7.1f%% %7.1f%%\n",
			g.name, n, symCount, solo, bs.Explored, qTheory*100, qMeas*100)

		totalLevels += n
		totalHits += bs.CacheHit
		totalSolo += solo
		totalBatch += bs.Explored
		// 批成本中归属非对称规范类的部分 = 组批成本 - 对称关卡成本
		// （对称关卡自成规范类，其批成本与 solo 完全相同）。
		asymBatch += bs.Explored - symSolo
	}

	// 整体口径（含对称关卡）。
	qTheoryAll := float64(totalHits) / float64(totalLevels)
	qMeasAll := float64(totalSolo-totalBatch) / float64(totalSolo)
	fmt.Println("------------------------------------------------------------------------")
	fmt.Printf("合计          %5d %8s %10d %10d %7.1f%% %7.1f%%\n",
		totalLevels, "-", totalSolo, totalBatch,
		qTheoryAll*100, qMeasAll*100)

	// 误差口径：只看非对称关卡，理论上每个镜像对恰好减半（q=50%）。
	qTheoryAsym := 0.5
	qMeasAsym := float64(asymSolo-asymBatch) / float64(asymSolo)
	absErrPP := (qMeasAsym - qTheoryAsym) * 100
	if absErrPP < 0 {
		absErrPP = -absErrPP
	}
	fmt.Println("------------------------------------------------------------------------")
	fmt.Printf("非对称关卡 %d 个：合并前 %d，合并后 %d，实测可合并占比 %.2f%%（理论 50.00%%）\n",
		asymLevels, asymSolo, asymBatch, qMeasAsym*100)
	fmt.Printf("占比误差（单个数值）= %.2f 个百分点\n", absErrPP)
	fmt.Printf("全量整体降幅 %.1f%%，落在理论区间 [0%%, 50%%] 内：全对称时为 0%%，全部成镜像对时趋近 50%%\n",
		(1-float64(totalBatch)/float64(totalSolo))*100)
}
