// Command solvrate 运行“可解率 vs 种子”实验，并输出可复现的结果。
//
// 设计见 internal/expdesign：两种尺寸 × 四个独立种子块，每格 N 关。
// 输出：
//   - <out>/cells.json：逐单元格统计与逐关可解标记；
//   - <out>/summary.json：Wilson 区间、同质性检验、收缩曲线、外围块标记；
//   - stdout 人类可读表。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"golevel/internal/expdesign"
	"golevel/internal/experiment"
	"golevel/internal/stats"
)

type cellJSON struct {
	Size          string  `json:"size"`
	Block         string  `json:"block"`
	Seed          int64   `json:"seed"`
	Total         int     `json:"total"`
	Solvable      int     `json:"solvable"`
	Unknown       int     `json:"unknown"`
	Rate          float64 `json:"rate"`
	RatePct       float64 `json:"ratePct"`
	WilsonLo      float64 `json:"wilsonLo"`
	WilsonHi      float64 `json:"wilsonHi"`
	WilsonLoPct   float64 `json:"wilsonLoPct"`
	WilsonHiPct   float64 `json:"wilsonHiPct"`
	LevelSolvable []bool  `json:"levelSolvable,omitempty"`
	LevelUnknown  []bool  `json:"levelUnknown,omitempty"`
}

// NonOverlap 记录一个块的比例是否落在本尺寸合并值的 95% 区间之外。
type NonOverlap struct {
	Block   string  `json:"block"`
	RatePct float64 `json:"ratePct"`
	// Outside 为 true 表示该块实测比例落在合并区间之外。
	Outside bool `json:"outside"`
	// Note 是给区间外那块的文字说明：与合并比例的差、z 值、双侧 p。
	Note string  `json:"note,omitempty"`
	Z    float64 `json:"z,omitempty"`
	P    float64 `json:"p,omitempty"`
}

type shrinkPoint struct {
	N        int     `json:"n"`
	Solvable int     `json:"solvable"`
	Rate     float64 `json:"rate"`
	Lo       float64 `json:"lo"`
	Hi       float64 `json:"hi"`
	Width    float64 `json:"width"`
}

type sizeSummary struct {
	Size              string        `json:"size"`
	PerBlock          []cellJSON    `json:"perBlock"`
	Pooled            cellJSON      `json:"pooled"`
	Chi2              float64       `json:"chi2"`
	DF                int           `json:"df"`
	Chi2P             float64       `json:"chi2P"`
	BetweenSeedSpread float64       `json:"betweenSeedSpreadPct"`
	Shrink            []shrinkPoint `json:"shrink"`
	NonOverlap        []NonOverlap  `json:"nonOverlap"`
}

// seedGroup 是一个种子块跨两种尺寸的合并结果。块内两尺寸的种子范围
// 不相交、样本独立，因此可以直接相加。
type seedGroup struct {
	Block    string  `json:"block"`
	Seeds    []int64 `json:"seeds"`
	Total    int     `json:"total"`
	Solvable int     `json:"solvable"`
	RatePct  float64 `json:"ratePct"`
	LoPct    float64 `json:"loPct"`
	HiPct    float64 `json:"hiPct"`
	// LeaveOut* 是该块之外三块合并后的可比区间，用于判断本块是否越界。
	LeaveOutRatePct float64 `json:"leaveOutRatePct"`
	LeaveOutLoPct   float64 `json:"leaveOutLoPct"`
	LeaveOutHiPct   float64 `json:"leaveOutHiPct"`
	Outside         bool    `json:"outside"`
	Z               float64 `json:"z"`
	P               float64 `json:"p"`
	// Shrink 是本组把两种尺寸按生成顺序串起来后，前 n 关的区间。
	Shrink []shrinkPoint `json:"shrink"`
}

func main() {
	outDir := flag.String("out", "artifacts/solvability", "输出目录")
	count := flag.Int("n", 300, "每个 (尺寸, 种子块) 单元的关卡数")
	reuse := flag.String("reuse", "", "复用已有的 cells.json，不再重新求解")
	flag.Parse()
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		panic(err)
	}

	var cells []cellJSON
	if *reuse != "" {
		raw, err := os.ReadFile(*reuse)
		if err != nil {
			panic(err)
		}
		var f struct{ Cells []cellJSON }
		if err := json.Unmarshal(raw, &f); err != nil {
			panic(err)
		}
		cells = f.Cells
		fmt.Printf("复用 %s 的 %d 个单元结果\n", *reuse, len(cells))
	} else {
		cellsIn := expdesign.Cells(*count)
		units := make([]experiment.Unit, len(cellsIn))
		for i, c := range cellsIn {
			units[i] = experiment.Unit{Size: c.Size, Block: c.Block, Spec: c.Spec, Count: c.Count}
		}
		fmt.Printf("设计：%d 种尺寸 × %d 个种子块，每格 %d 关，共 %d 关\n",
			len(expdesign.Sizes()), 4, *count, len(units)**count)
		fmt.Printf("种子：S=%v  L=%v（int64，十进制）\n\n", expdesign.SeedS, expdesign.SeedL)
		results := experiment.Run(units)
		for i := range results {
			c := toCell(results[i])
			cells = append(cells, c)
			fmt.Printf("%-2s %-2s seed=%-10d 可解 %3d/%3d = %6.2f%%  95%%CI [%6.2f%%, %6.2f%%] 宽 %5.2f pp  unk=%d\n",
				c.Size, c.Block, c.Seed, c.Solvable, c.Total, c.RatePct, c.WilsonLoPct, c.WilsonHiPct,
				c.WilsonHiPct-c.WilsonLoPct, c.Unknown)
		}
	}

	summaries := summarize(cells)
	printSummaries(summaries)

	// 两尺寸合并比例之差。
	if len(summaries) == 2 {
		z, p := stats.TwoProportionZ(summaries[0].Pooled.Solvable, summaries[0].Pooled.Total,
			summaries[1].Pooled.Solvable, summaries[1].Pooled.Total)
		fmt.Printf("\n尺寸 S vs L 合并比例差：z=%.3f p=%.4f\n", z, p)
	}

	groups := groupSummaries(cells)
	printGroups(groups)

	design := map[string]any{
		"perCellCount": *count,
		"seeds": map[string]any{
			"S": expdesign.SeedS,
			"L": expdesign.SeedL,
		},
		"sizes": []map[string]any{
			{"label": "S", "w": expdesign.SSize.W, "h": expdesign.SSize.H,
				"boxes": expdesign.SSize.Boxes, "wallP": expdesign.SSize.WallP, "clearance": expdesign.SSize.Clearance},
			{"label": "L", "w": expdesign.LSize.W, "h": expdesign.LSize.H,
				"boxes": expdesign.LSize.Boxes, "wallP": expdesign.LSize.WallP, "clearance": expdesign.LSize.Clearance},
		},
	}
	writeJSON(*outDir+"/cells.json", map[string]any{"design": design, "cells": cells})
	writeJSON(*outDir+"/summary.json", map[string]any{"design": design, "summaries": summaries, "seedGroups": groups})
}

func summarize(cells []cellJSON) []sizeSummary {
	var out []sizeSummary
	for _, sz := range expdesign.Sizes() {
		var group []cellJSON
		for _, c := range cells {
			if c.Size == sz.Label {
				group = append(group, c)
			}
		}
		ss := sizeSummary{Size: sz.Label, PerBlock: group}
		kSum, nSum := 0, 0
		for _, c := range group {
			kSum += c.Solvable
			nSum += c.Total
		}
		pool := float64(kSum) / float64(nSum)
		chi2 := 0.0
		for _, c := range group {
			p := float64(c.Solvable) / float64(c.Total)
			chi2 += float64(c.Total) * (p - pool) * (p - pool) / (pool * (1 - pool))
		}
		ss.Chi2, ss.DF = chi2, len(group)-1
		ss.Chi2P = stats.ChiSquareSF(chi2, ss.DF)
		lo, hi := stats.Wilson(kSum, nSum, stats.Z95)
		ss.Pooled = cellJSON{Size: sz.Label, Block: "pooled", Total: nSum, Solvable: kSum,
			Rate: pool, RatePct: 100 * pool, WilsonLo: lo, WilsonHi: hi,
			WilsonLoPct: 100 * lo, WilsonHiPct: 100 * hi}

		// 区间外标记：块比例 vs 合并比例的两比例 z 检验。
		for _, c := range group {
			no := NonOverlap{Block: c.Block, RatePct: c.RatePct}
			no.Outside = c.Rate < lo || c.Rate > hi
			z, p := stats.TwoProportionZ(c.Solvable, c.Total, kSum, nSum)
			no.Z, no.P = z, p
			if no.Outside {
				no.Note = fmt.Sprintf("块实测 %.2f%%，落在本尺寸合并区间 [%.2f%%, %.2f%%] 之外，差 %+.2f pp（z=%.3f, p=%.4f）",
					c.RatePct, 100*lo, 100*hi, c.RatePct-100*pool, z, p)
			}
			ss.NonOverlap = append(ss.NonOverlap, no)
		}

		// 区间随样本量收缩：用块 B1 的前 n 关（按生成顺序）。
		base := group[0]
		for _, n := range []int{50, 100, 200, 300, 400, 600, 800, 1000, 1200} {
			if n > base.Total {
				break
			}
			k := 0
			for i := 0; i < n; i++ {
				if base.LevelSolvable[i] {
					k++
				}
			}
			l, h := stats.Wilson(k, n, stats.Z95)
			ss.Shrink = append(ss.Shrink, shrinkPoint{n, k, float64(k) / float64(n), l, h, h - l})
		}

		minR, maxR := 1.0, 0.0
		for _, c := range group {
			if c.Rate < minR {
				minR = c.Rate
			}
			if c.Rate > maxR {
				maxR = c.Rate
			}
		}
		ss.BetweenSeedSpread = 100 * (maxR - minR)
		out = append(out, ss)
	}
	return out
}

func printSummaries(summaries []sizeSummary) {
	fmt.Printf("\n== 每尺寸汇总 ==\n")
	for _, ss := range summaries {
		fmt.Printf("%-2s 合并 %4d/%4d = %6.2f%%  95%%CI [%6.2f%%, %6.2f%%]\n",
			ss.Size, ss.Pooled.Solvable, ss.Pooled.Total, ss.Pooled.RatePct,
			ss.Pooled.WilsonLoPct, ss.Pooled.WilsonHiPct)
		fmt.Printf("   四块同质性 χ²=%.3f df=%d p=%.3f（p>0.05 表示块间无显著差异）\n",
			ss.Chi2, ss.DF, ss.Chi2P)
		fmt.Printf("   四块可解率极差 = %.2f 个百分点\n", ss.BetweenSeedSpread)
		any := false
		for _, no := range ss.NonOverlap {
			if no.Outside {
				any = true
				fmt.Printf("   [区间外] %s：%s\n", no.Block, no.Note)
			}
		}
		if !any {
			fmt.Printf("   四块实测比例全部落在合并区间内，无区间外块\n")
		}
		fmt.Printf("   区间随样本量收缩（%s 块按生成顺序的前 n 关）：\n", ss.PerBlock[0].Block)
		for _, sp := range ss.Shrink {
			fmt.Printf("     n=%4d  k=%3d  p=%6.2f%%  CI [%6.2f%%, %6.2f%%]  宽 %5.2f pp\n",
				sp.N, sp.Solvable, 100*sp.Rate, 100*sp.Lo, 100*sp.Hi, 100*sp.Width)
		}
	}
}

// groupSummaries 把每个种子块在两种尺寸上的结果相加，得到四组种子
// 的可解率与区间。用留一法（本块 vs 其余三块）判断是否越界：因为本块
// 不参与构成对照区间，越界是真正的外部偏离，而非“自己和自己比”。
func groupSummaries(cells []cellJSON) []seedGroup {
	type agg struct {
		k, n   int
		seeds  []int64
		levels []bool
	}
	byBlock := map[string]*agg{}
	var order []string
	for _, c := range cells {
		a := byBlock[c.Block]
		if a == nil {
			a = &agg{}
			byBlock[c.Block] = a
			order = append(order, c.Block)
		}
		a.k += c.Solvable
		a.n += c.Total
		a.seeds = append(a.seeds, c.Seed)
		a.levels = append(a.levels, c.LevelSolvable...)
	}
	totalK, totalN := 0, 0
	for _, b := range order {
		totalK += byBlock[b].k
		totalN += byBlock[b].n
	}
	var out []seedGroup
	for _, b := range order {
		a := byBlock[b]
		lo, hi := stats.Wilson(a.k, a.n, stats.Z95)
		ok, on := totalK-a.k, totalN-a.n
		olo, ohi := stats.Wilson(ok, on, stats.Z95)
		rate := float64(a.k) / float64(a.n)
		or := float64(ok) / float64(on)
		z, p := stats.TwoProportionZ(a.k, a.n, ok, on)
		var shrink []shrinkPoint
		for _, n := range []int{200, 400, 800, 1200, 1600, 2000, 2400} {
			if n > len(a.levels) {
				break
			}
			kk := 0
			for i := 0; i < n; i++ {
				if a.levels[i] {
					kk++
				}
			}
			l, h := stats.Wilson(kk, n, stats.Z95)
			shrink = append(shrink, shrinkPoint{n, kk, float64(kk) / float64(n), l, h, h - l})
		}
		out = append(out, seedGroup{
			Block: b, Seeds: a.seeds, Total: a.n, Solvable: a.k,
			RatePct: 100 * rate, LoPct: 100 * lo, HiPct: 100 * hi,
			LeaveOutRatePct: 100 * or, LeaveOutLoPct: 100 * olo, LeaveOutHiPct: 100 * ohi,
			Outside: rate < olo || rate > ohi, Z: z, P: p, Shrink: shrink,
		})
	}
	return out
}

func printGroups(groups []seedGroup) {
	fmt.Printf("\n== 四组种子（每组含两种尺寸，各 1200+1200 关）==\n")
	outside := 0
	for _, g := range groups {
		flagStr := ""
		if g.Outside {
			flagStr = "  <== 区间外"
			outside++
		}
		fmt.Printf(" %s seeds=%v  可解 %4d/%4d = %6.2f%%  95%%CI [%6.2f%%, %6.2f%%]%s\n",
			g.Block, g.Seeds, g.Solvable, g.Total, g.RatePct, g.LoPct, g.HiPct, flagStr)
		fmt.Printf("     留一对照（其余三块）：%.2f%% CI [%.2f%%, %.2f%%]  z=%.3f p=%.4f\n",
			g.LeaveOutRatePct, g.LeaveOutLoPct, g.LeaveOutHiPct, g.Z, g.P)
	}
	if outside == 0 {
		fmt.Printf(" 四组比例全部落在各自留一对照区间内\n")
	} else {
		fmt.Printf(" 其中 %d 组的点估计落在留一对照区间之外，见上\n", outside)
	}
	// 组级收缩：两种尺寸合并后的前 n 关。
	g := groups[0]
	fmt.Printf("\n 组级区间收缩（%s，两种尺寸按生成顺序合并的前 n 关）：\n", g.Block)
	for _, sp := range g.Shrink {
		fmt.Printf("   n=%4d  k=%4d  p=%6.2f%%  CI [%6.2f%%, %6.2f%%]  宽 %5.2f pp\n",
			sp.N, sp.Solvable, 100*sp.Rate, 100*sp.Lo, 100*sp.Hi, 100*sp.Width)
	}
}

func toCell(r experiment.UnitResult) cellJSON {
	lo, hi := stats.Wilson(r.Solvable, r.Total, stats.Z95)
	rate := 0.0
	if r.Total > 0 {
		rate = float64(r.Solvable) / float64(r.Total)
	}
	return cellJSON{
		Size: r.Size, Block: r.Block, Seed: r.Seed,
		Total: r.Total, Solvable: r.Solvable, Unknown: r.Unknown,
		Rate: rate, RatePct: 100 * rate,
		WilsonLo: lo, WilsonHi: hi,
		WilsonLoPct: 100 * lo, WilsonHiPct: 100 * hi,
		LevelSolvable: r.LevelSolvable, LevelUnknown: r.LevelUnknown,
	}
}

func writeJSON(path string, v any) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(path, append(b, '\n'), 0o644); err != nil {
		panic(err)
	}
}
