// 独立校验：用本文件内自带的 push 最优 BFS 复核 genlevels 产出的每条记录。
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"sort"

	"golevel/api"
	"golevel/internal/deadlock"
	"golevel/internal/model"
)

type rec struct {
	Batch  string `json:"batch"`
	Boxes  int    `json:"boxes"`
	Pushes int    `json:"pushes"`
	Moves  int    `json:"moves"`
	Level  string `json:"level"`
}

func pkey(p model.Pos, boxes [][2]int) string {
	sorted := make([][2]int, len(boxes))
	copy(sorted, boxes)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i][0] != sorted[j][0] {
			return sorted[i][0] < sorted[j][0]
		}
		return sorted[i][1] < sorted[j][1]
	})
	buf := make([]byte, 0, 4+len(sorted)*4)
	buf = append(buf, byte(p.R), byte(p.C), 0)
	for _, b := range sorted {
		buf = append(buf, byte(b[0]), byte(b[1]))
	}
	return string(buf)
}

type pnode struct {
	player model.Pos
	boxes  [][2]int
	pushes int
}

var dirs = [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

func pushOptimal(lv *model.Level) (int, bool) {
	start := make([][2]int, len(lv.Boxes))
	for i, b := range lv.Boxes {
		start[i] = [2]int{b.R, b.C}
	}
	if deadlock.CountCorner(lv, start) > 0 {
		return 0, false
	}
	isBox := func(boxes [][2]int, r, c int) int {
		for i, b := range boxes {
			if b[0] == r && b[1] == c {
				return i
			}
		}
		return -1
	}
	solved := func(boxes [][2]int) bool {
		for _, b := range boxes {
			if !lv.Goals[model.Pos{R: b[0], C: b[1]}] {
				return false
			}
		}
		return true
	}
	blocked := func(r, c int) bool {
		if r < 0 || c < 0 || r >= lv.Rows || c >= lv.Cols {
			return true
		}
		return lv.Walls[model.Pos{R: r, C: c}]
	}
	root := pnode{player: lv.Player, boxes: start}
	seen := map[string]bool{pkey(root.player, root.boxes): true}
	frontier := []pnode{root}
	for len(frontier) > 0 {
		cur := frontier[0]
		frontier = frontier[1:]
		if solved(cur.boxes) {
			return cur.pushes, true
		}
		reach := map[model.Pos]bool{cur.player: true}
		queue := []model.Pos{cur.player}
		for len(queue) > 0 {
			p := queue[0]
			queue = queue[1:]
			for _, d := range dirs {
				np := model.Pos{R: p.R + d[0], C: p.C + d[1]}
				if blocked(np.R, np.C) || isBox(cur.boxes, np.R, np.C) >= 0 || reach[np] {
					continue
				}
				reach[np] = true
				queue = append(queue, np)
			}
		}
		for p := range reach {
			for _, d := range dirs {
				np := model.Pos{R: p.R + d[0], C: p.C + d[1]}
				idx := isBox(cur.boxes, np.R, np.C)
				if idx < 0 {
					continue
				}
				bp := model.Pos{R: np.R + d[0], C: np.C + d[1]}
				if blocked(bp.R, bp.C) || isBox(cur.boxes, bp.R, bp.C) >= 0 {
					continue
				}
				nb := make([][2]int, len(cur.boxes))
				copy(nb, cur.boxes)
				nb[idx] = [2]int{bp.R, bp.C}
				if deadlock.CountCorner(lv, nb) > 0 {
					continue
				}
				k := pkey(np, nb)
				if seen[k] {
					continue
				}
				seen[k] = true
				frontier = append(frontier, pnode{player: np, boxes: nb, pushes: cur.pushes + 1})
			}
		}
	}
	return 0, false
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: verify <push_data.jsonl>")
		os.Exit(2)
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()

	n, bad, unsolvable := 0, 0, 0
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		var r rec
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			fmt.Fprintln(os.Stderr, "坏行:", err)
			os.Exit(1)
		}
		lv, err := api.Parse(r.Level)
		if err != nil {
			fmt.Fprintln(os.Stderr, "解析失败:", err)
			os.Exit(1)
		}
		if len(lv.Boxes) != r.Boxes || (r.Boxes != 2 && r.Boxes != 3) {
			fmt.Printf("箱子数字段不符: %s 声称=%d 实际=%d\n", r.Batch, r.Boxes, len(lv.Boxes))
			bad++
			continue
		}
		opt, ok := pushOptimal(lv)
		if !ok {
			unsolvable++
			continue
		}
		n++
		if opt != r.Pushes {
			bad++
			fmt.Printf("推动次数不符: %s 记录=%d 独立复核=%d\n%s\n", r.Batch, r.Pushes, opt, r.Level)
		}
	}
	fmt.Printf("复核完成: 可解=%d 不符=%d 无解=%d\n", n, bad, unsolvable)
	if bad > 0 {
		os.Exit(1)
	}
}
