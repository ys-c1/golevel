package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"os"

	"golevel/internal/deadlock"
	"golevel/internal/gen"
	"golevel/internal/grid"
	"golevel/internal/model"
	"golevel/internal/search"
)

// levelRecord 是逐关核对记录。
type levelRecord struct {
	ID          int    `json:"id"`
	Text        string `json:"text"`
	Deadlocked  bool   `json:"deadlocked"`           // 被死锁判据拦下，统计时排除
	Solvable    bool   `json:"solvable"`             // 可解
	Reversible  bool   `json:"reversible"`           // 可逆（存在全可逆解）
	Pushes      int    `json:"pushes,omitempty"`     // 最少推动数
	StuckRow    int    `json:"stuckRow,omitempty"`   // 卡死时箱子行
	StuckCol    int    `json:"stuckCol,omitempty"`   // 卡死时箱子列
	HasStuck    bool   `json:"hasStuck,omitempty"`   // 是否可解却不可逆
}

// groupStat 是一组关卡的汇总。
type groupStat struct {
	Rows         int           `json:"rows"`
	Cols         int           `json:"cols"`
	Boxes        int           `json:"boxes"`
	Generated    int           `json:"generated"`
	Deadlocked   int           `json:"deadlocked"`
	Counted      int           `json:"counted"` // Generated - Deadlocked
	Unsolvable   int           `json:"unsolvable"`
	Irreversible int           `json:"irreversible"`
	Reversible   int           `json:"reversible"`
	Ratio        float64       `json:"ratio"` // Reversible / Counted
	Levels       []levelRecord `json:"levels"`
}

// experimentOut 是写入 artifacts 的完整结果。
type experimentOut struct {
	Seed     int64       `json:"seed"`
	WallProb float64     `json:"wallProb"`
	N        int         `json:"n"`
	Groups   []groupStat `json:"groups"`
	Error    float64     `json:"error"` // 同箱数下两种尺寸比例之差的最大值
}

// deadlockedAtStart 报告初始局面是否已被死锁判据拦下：
// 有箱子落在非目标角落，或存在互相冻结的箱对。
func deadlockedAtStart(lv *model.Level) bool {
	boxes := make([][2]int, len(lv.Boxes))
	for i, b := range lv.Boxes {
		boxes[i] = [2]int{b.R, b.C}
	}
	if deadlock.CountCorner(lv, boxes) > 0 {
		return true
	}
	for i := 0; i < len(lv.Boxes); i++ {
		for j := i + 1; j < len(lv.Boxes); j++ {
			if deadlock.Frozen(lv, lv.Boxes[i], lv.Boxes[j]) {
				return true
			}
		}
	}
	return false
}

func runExperiment(args []string) {
	fs := flag.NewFlagSet("experiment", flag.ContinueOnError)
	n := fs.Int("n", 400, "每组关卡数")
	seed := fs.Int64("seed", 20261129, "随机种子")
	wallProb := fs.Float64("wall", 0.10, "内墙概率")
	out := fs.String("out", "artifacts/reversibility.json", "结果输出路径")
	if err := fs.Parse(args); err != nil {
		os.Exit(2)
	}
	type shape struct{ rows, cols, boxes int }
	shapes := []shape{{8, 8, 2}, {8, 8, 3}, {10, 10, 2}, {10, 10, 3}}
	res := experimentOut{Seed: *seed, WallProb: *wallProb, N: *n}
	for gi, sh := range shapes {
		rng := rand.New(rand.NewSource(*seed + int64(gi)))
		gs := groupStat{Rows: sh.rows, Cols: sh.cols, Boxes: sh.boxes}
		for i := 0; i < *n; i++ {
			text, ok := gen.Random(rng, sh.rows, sh.cols, sh.boxes, *wallProb)
			if !ok {
				i--
				continue
			}
			lv, err := grid.Parse(text)
			if err != nil {
				fmt.Fprintln(os.Stderr, "生成关卡解析失败:", err)
				os.Exit(1)
			}
			rec := levelRecord{ID: i + 1, Text: text}
			gs.Generated++
			if deadlockedAtStart(lv) {
				rec.Deadlocked = true
				gs.Deadlocked++
				gs.Levels = append(gs.Levels, rec)
				continue
			}
			sol, serr := search.Solve(lv)
			rec.Solvable = serr == nil
			if !rec.Solvable {
				gs.Unsolvable++
			} else {
				rec.Pushes = sol.Pushes
				_, rerr := search.SolveReversible(lv)
				rec.Reversible = rerr == nil
				if rec.Reversible {
					gs.Reversible++
				} else {
					gs.Irreversible++
					if stuck, ok2 := search.FirstStuck(lv, sol.Path); ok2 {
						rec.HasStuck = true
						rec.StuckRow = stuck.To.R
						rec.StuckCol = stuck.To.C
					}
				}
			}
			gs.Levels = append(gs.Levels, rec)
		}
		gs.Counted = gs.Generated - gs.Deadlocked
		if gs.Counted > 0 {
			gs.Ratio = float64(gs.Reversible) / float64(gs.Counted)
		}
		res.Groups = append(res.Groups, gs)
		fmt.Printf("%dx%d %d箱: 生成%d 死锁拦下%d 计入%d 无解%d 可解不可逆%d 可逆%d 可逆比例=%.4f\n",
			gs.Rows, gs.Cols, gs.Boxes, gs.Generated, gs.Deadlocked, gs.Counted,
			gs.Unsolvable, gs.Irreversible, gs.Reversible, gs.Ratio)
	}
	// 误差：同一箱数下两种尺寸的可逆比例之差，取最大值，写成一个数。
	// Groups 顺序为 (小,2箱) (小,3箱) (大,2箱) (大,3箱)，故比较 i 与 i+2。
	for i := 0; i+2 < len(res.Groups); i++ {
		if d := math.Abs(res.Groups[i].Ratio - res.Groups[i+2].Ratio); d > res.Error {
			res.Error = d
		}
	}
	fmt.Printf("误差(同箱数跨尺寸比例差的最大值) = %.4f\n", res.Error)
	b, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "marshal failed:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*out, b, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "write failed:", err)
		os.Exit(1)
	}
	fmt.Println("已写入", *out)
}
