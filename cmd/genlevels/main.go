// genlevels 用同一个随机关卡生成器产出三批关卡，并逐关求最少推动解。
// 三批只换随机种子，房间尺寸、内墙数、箱子数等参数完全一致，保证可比。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"os"

	"golevel/api"
	"golevel/internal/model"
)

// GeneratorConfig 固定生成器参数；换批次只允许换 Seed。
type GeneratorConfig struct {
	Outer   int // 外墙包围的边长，内部可用为 Outer-2 的正方形
	NWalls  int // 内部随机墙数量
	Boxes   int // 箱子数（等于目标数）
}

// Record 是单关采集结果，一行一个 JSON。
type Record struct {
	Batch  string `json:"batch"`
	Boxes  int    `json:"boxes"`
	Pushes int    `json:"pushes"`
	Moves  int    `json:"moves"`
	Level  string `json:"level"`
}

func generate(rng *rand.Rand, cfg GeneratorConfig) string {
	outer := cfg.Outer
	cells := make([]model.Pos, 0, (outer-2)*(outer-2))
	for r := 1; r < outer-1; r++ {
		for c := 1; c < outer-1; c++ {
			cells = append(cells, model.Pos{R: r, C: c})
		}
	}
	rng.Shuffle(len(cells), func(i, j int) { cells[i], cells[j] = cells[j], cells[i] })
	walls := map[model.Pos]bool{}
	for _, p := range cells[:cfg.NWalls] {
		walls[p] = true
	}
	free := append([]model.Pos(nil), cells[cfg.NWalls:]...)
	rng.Shuffle(len(free), func(i, j int) { free[i], free[j] = free[j], free[i] })
	need := 2*cfg.Boxes + 1
	if len(free) < need {
		return ""
	}
	boxes := free[:cfg.Boxes]
	goals := free[cfg.Boxes : 2*cfg.Boxes]
	player := free[2*cfg.Boxes]

	grid := make([][]byte, outer)
	for r := range grid {
		grid[r] = make([]byte, outer)
		for c := range grid[r] {
			grid[r][c] = ' '
		}
	}
	for r := 0; r < outer; r++ {
		grid[r][0] = '#'
		grid[r][outer-1] = '#'
		grid[0][r] = '#'
		grid[outer-1][r] = '#'
	}
	for p := range walls {
		grid[p.R][p.C] = '#'
	}
	for _, p := range goals {
		grid[p.R][p.C] = '.'
	}
	for _, p := range boxes {
		if grid[p.R][p.C] == '.' {
			grid[p.R][p.C] = '*'
		} else {
			grid[p.R][p.C] = '$'
		}
	}
	grid[player.R][player.C] = '@'
	var out string
	for _, row := range grid {
		out += string(row) + "\n"
	}
	return out
}

func main() {
	outPath := flag.String("out", "", "输出 JSONL 路径（必填）")
	outer := flag.Int("outer", 8, "房间外边长")
	nWalls := flag.Int("walls", 3, "内部墙数量")
	flag.Parse()
	if *outPath == "" {
		fmt.Fprintln(os.Stderr, "usage: genlevels --out file.jsonl")
		os.Exit(2)
	}

	// 同一生成器、三套种子；每批对箱子数 2 与 3 各采 target 个可解去重关卡。
	batches := []struct {
		name   string
		seed   int64
		target int
	}{
		{"B1", 1101, 200},
		{"B2", 2202, 80},
		{"B3", 3303, 30},
	}
	boxCounts := []int{2, 3}
	cfg := GeneratorConfig{Outer: *outer, NWalls: *nWalls}

	f, err := os.Create(*outPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "create failed:", err)
		os.Exit(1)
	}
	defer f.Close()
	enc := json.NewEncoder(f)

	total, unsolvable, dup := 0, 0, 0
	for _, b := range batches {
		cfg := cfg
		for _, k := range boxCounts {
			cfg.Boxes = k
			rng := rand.New(rand.NewSource(b.seed + int64(k)*100003))
			seen := map[string]bool{}
			got := 0
			attempts := 0
			for got < b.target && attempts < b.target*200 {
				attempts++
				text := generate(rng, cfg)
				if text == "" || seen[text] {
					dup++
					continue
				}
				seen[text] = true
				lv, perr := api.Parse(text)
				if perr != nil {
					continue
				}
				res, serr := api.Solve(lv, api.DefaultOptions())
				if serr != nil {
					unsolvable++
					continue
				}
				if err := enc.Encode(Record{
					Batch: b.name, Boxes: k, Pushes: res.Pushes, Moves: res.Moves, Level: text,
				}); err != nil {
					fmt.Fprintln(os.Stderr, "encode failed:", err)
					os.Exit(1)
				}
				got++
				total++
			}
			if got < b.target {
				fmt.Fprintf(os.Stderr, "警告: %s k=%d 只采到 %d/%d（尝试 %d 次）\n",
					b.name, k, got, b.target, attempts)
			}
			fmt.Fprintf(os.Stderr, "%s k=%d: 采到 %d，尝试 %d\n", b.name, k, got, attempts)
		}
	}
	fmt.Fprintf(os.Stderr, "完成: 记录=%d 无解丢弃=%d 重复/无效丢弃=%d\n", total, unsolvable, dup)
}
