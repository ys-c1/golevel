// Command experiment 枚举关卡的全部可行玩家起点，对每个起点
// 计算首次可推动箱子集合并用 search.Solve 判定可解性，结果写成 JSON。
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"golevel/analysis/fastsolve"
	"golevel/analysis/levels"
	"golevel/analysis/startpoint"
	"golevel/internal/grid"
	"golevel/internal/model"
)

type pushJSON struct {
	Row int    `json:"row"`
	Col int    `json:"col"`
	Dir string `json:"dir"`
}

type cellResult struct {
	Row          int        `json:"r"`
	Col          int        `json:"c"`
	Component    int        `json:"component"`
	Pushable     []pushJSON `json:"pushable"`
	Solvable     bool       `json:"solvable"`
	Pushes       int        `json:"pushCount"`
	SolverError  string     `json:"solverError,omitempty"`
}

type levelResult struct {
	Name       string       `json:"name"`
	Rows       int          `json:"rows"`
	Cols       int          `json:"cols"`
	Text       string       `json:"text"`
	Starts     int          `json:"startCount"`
	Solved     int          `json:"solvedCount"`
	Unsolvable int          `json:"unsolvableCount"`
	ElapsedMS  int64        `json:"elapsedMs"`
	Cells      []cellResult `json:"cells"`
}

func posKey(p model.Pos) string { return fmt.Sprintf("%d,%d", p.R, p.C) }

func runLevel(name, text string) (*levelResult, error) {
	lv, err := grid.Parse(text)
	if err != nil {
		return nil, fmt.Errorf("%s 解析失败: %w", name, err)
	}
	comps := startpoint.Components(lv)
	compOf := map[model.Pos]int{}
	for _, cp := range comps {
		for _, cell := range cp.Cells {
			compOf[cell] = cp.ID
		}
	}
	res := &levelResult{
		Name: name, Rows: lv.Rows, Cols: lv.Cols, Text: text,
		Cells: []cellResult{},
	}
	t0 := time.Now()
	for _, p := range startpoint.FeasibleStarts(lv) {
		ps := startpoint.PushableBoxes(lv, p)
		pj := make([]pushJSON, 0, len(ps))
		for _, pu := range ps {
			pj = append(pj, pushJSON{Row: pu.Box.R, Col: pu.Box.C, Dir: pu.Dir})
		}
		variant := startpoint.WithPlayer(lv, p)
		cell := cellResult{
			Row: p.R, Col: p.C, Component: compOf[p], Pushable: pj,
		}
		ok, pushCount := fastsolve.Solvable(variant)
		if !ok {
			cell.Solvable = false
			cell.SolverError = model.ErrNoSolution.Error()
			res.Unsolvable++
		} else {
			cell.Solvable = true
			cell.Pushes = pushCount
			res.Solved++
		}
		res.Cells = append(res.Cells, cell)
	}
	res.Starts = len(res.Cells)
	res.ElapsedMS = time.Since(t0).Milliseconds()
	return res, nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: experiment <out-dir>")
		os.Exit(2)
	}
	outDir := os.Args[1]
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// 机制证明关卡
	demo, err := runLevel("demo", levels.Demo)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	writeJSON(filepath.Join(outDir, "demo.json"), demo)

	proof, err := runLevel("proof", levels.Proof)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	writeJSON(filepath.Join(outDir, "proof.json"), proof)

	// 四个统计组
	all := &struct {
		Groups []*levelResult `json:"groups"`
	}{Groups: []*levelResult{}}
	totalStarts, totalSolved := 0, 0
	for _, name := range levels.Order {
		r, err := runLevel(name, levels.Groups[name])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		all.Groups = append(all.Groups, r)
		totalStarts += r.Starts
		totalSolved += r.Solved
		writeJSON(filepath.Join(outDir, name+".json"), r)
	}
	writeJSON(filepath.Join(outDir, "all_groups.json"), all)
	fmt.Printf("pooled: solved=%d starts=%d ratio=%.4f\n", totalSolved, totalStarts,
		float64(totalSolved)/float64(totalStarts))
}

func writeJSON(path string, v any) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("wrote", path)
}
