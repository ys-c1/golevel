// orderdata 把四组关卡的到达次序分析结果输出为 JSON，供报告与可视化页面消费。
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"golevel/internal/order"
)

type posJSON struct {
	R int `json:"r"`
	C int `json:"c"`
}

type constraintJSON struct {
	Before int     `json:"before"`
	After  int     `json:"after"`
	Cell   posJSON `json:"cell"`
}

type orderJSON struct {
	Perm []int `json:"perm"`
	OK   bool  `json:"ok"`
}

type witnessJSON struct {
	Perm    []int   `json:"perm"`
	Blocker int     `json:"blocker"`
	Blocked int     `json:"blocked"`
	Cell    posJSON `json:"cell"`
	Locked  []int   `json:"locked"`
}

type levelJSON struct {
	Name       string           `json:"name"`
	N          int              `json:"n"`
	Total      int              `json:"total"`
	Feasible   int              `json:"feasible"`
	Gap        int              `json:"gap"`
	Ratio      float64          `json:"ratio"`
	Map        string           `json:"map"`
	Constraint []constraintJSON `json:"constraints"`
	Orders     []orderJSON      `json:"orders"`
	Witnesses  []witnessJSON    `json:"witnesses"`
}

func main() {
	entries, err := order.Levels()
	if err != nil {
		fmt.Fprintln(os.Stderr, "levels:", err)
		os.Exit(1)
	}
	out := make([]levelJSON, 0, len(entries))
	for _, e := range entries {
		rep := order.Analyze(e)
		lj := levelJSON{
			Name:     rep.Name,
			N:        rep.N,
			Total:    rep.Total,
			Feasible: rep.Feasible,
			Gap:      rep.Gap,
			Ratio:    rep.Ratio,
			Map:      e.Map,
		}
		for _, c := range rep.Constraint {
			lj.Constraint = append(lj.Constraint, constraintJSON{
				Before: c.Before, After: c.After,
				Cell: posJSON{R: c.Cell.R, C: c.Cell.C},
			})
		}
		for _, o := range rep.Orders {
			lj.Orders = append(lj.Orders, orderJSON{Perm: o.Perm, OK: o.OK})
		}
		for _, w := range rep.Witnesses {
			lj.Witnesses = append(lj.Witnesses, witnessJSON{
				Perm: w.Perm, Blocker: w.Blocker, Blocked: w.Blocked,
				Cell: posJSON{R: w.Cell.R, C: w.Cell.C}, Locked: w.Locked,
			})
		}
		out = append(out, lj)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		fmt.Fprintln(os.Stderr, "encode:", err)
		os.Exit(1)
	}
}
