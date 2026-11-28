// depthlab 测量四组关卡（箱子数二与三）的搜索深度上下界。
//
// 下界 L  = 最短解长度（目标首次出现的 BFS 层）。
// 上界 U  = 状态总数估计，按箱位组合：U = C(F̂, k) × F̂，
//           F̂ 为忽略箱子时玩家可达的格子数，k 为箱子数。
// 对照 U0 = C(F̂0, k) × F̂0，F̂0 为初始局面下（箱子视作障碍）的可达格数。
package main

import (
	"fmt"
	"os"

	"golevel/internal/grid"
	"golevel/internal/model"
	"golevel/internal/search"
)

type testcase struct {
	group string
	k     int
	text  string
}

var cases = []testcase{
	{"A 开阔房间 5x5", 2, "#######\n#     #\n# @ $ #\n#  .$ #\n#  .  #\n#     #\n#######\n"},
	{"A 开阔房间 5x5", 3, "#######\n#     #\n# @ $ #\n#  .$ #\n#  .  #\n# $.  #\n#######\n"},
	{"B 带壁龛房间", 2, "########\n#  #   #\n# @# $ #\n#  # . #\n#    $ #\n#  .   #\n########\n"},
	{"B 带壁龛房间", 3, "########\n#  #   #\n# @# $ #\n#  # . #\n#    $ #\n#  . $ #\n#  .   #\n########\n"},
	{"C 箱堵走廊", 2, "##########\n#@   #   #\n# $  $ . #\n#  . #   #\n##########\n"},
	{"C 箱堵走廊", 3, "##########\n#@ $.#   #\n# $  $ . #\n#  . #   #\n##########\n"},
	{"D 大厅 6x6", 2, "########\n#      #\n# @    #\n#  $   #\n#    . #\n#  $ . #\n#      #\n########\n"},
	{"D 大厅 6x6", 3, "########\n#      #\n# @    #\n#  $   #\n#    . #\n#  $ . #\n#    $ #\n#   .  #\n########\n"},
}

// reachable 统计从 from 出发的可达格数；blockBoxes 为真时箱子视作障碍。
func reachable(lv *model.Level, blockBoxes bool) int {
	blocked := map[model.Pos]bool{}
	if blockBoxes {
		for _, b := range lv.Boxes {
			blocked[b] = true
		}
	}
	seen := map[model.Pos]bool{lv.Player: true}
	queue := []model.Pos{lv.Player}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, q := range grid.Neighbors(lv, p) {
			if seen[q] || blocked[q] {
				continue
			}
			seen[q] = true
			queue = append(queue, q)
		}
	}
	return len(seen)
}

func binom(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	r := 1
	for i := 0; i < k; i++ {
		r = r * (n - i) / (i + 1)
	}
	return r
}

func main() {
	fmt.Println("组|k|L下界|D实测|状态数S|F̂0|F̂|U0组合|S越U0|U组合|U/L")
	for _, tc := range cases {
		lv, err := grid.Parse(tc.text)
		if err != nil {
			fmt.Fprintln(os.Stderr, tc.group, "parse:", err)
			os.Exit(1)
		}
		res, err := search.Solve(lv)
		if err != nil {
			fmt.Fprintln(os.Stderr, tc.group, "solve:", err)
			os.Exit(1)
		}
		st := search.Inspect(lv)
		if st.SolDepth != res.Moves {
			fmt.Fprintf(os.Stderr, "%s k=%d: 解层不一致 Solve=%d Inspect=%d\n", tc.group, tc.k, res.Moves, st.SolDepth)
			os.Exit(1)
		}
		f0 := reachable(lv, true)
		f := reachable(lv, false)
		u0 := binom(f0, tc.k) * f0
		u := binom(f, tc.k) * f
		over := ""
		if st.States > u0 {
			over = "越界"
		}
		ratio := float64(u) / float64(st.SolDepth)
		fmt.Printf("%s|%d|%d|%d|%d|%d|%d|%d|%s|%d|%.1f\n",
			tc.group, tc.k, st.SolDepth, st.MaxDepth, st.States, f0, f, u0, over, u, ratio)
	}
}
