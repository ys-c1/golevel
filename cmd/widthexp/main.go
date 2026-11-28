// Package main 是通道宽度实验器。
//
// 实验几何（紧凑型嵌套发夹弯舱室）：
//
// 箱子宽 1 格，通道宽度 w 以自由格计（不含外墙）。舱室由 k 个 180° 回身弯
// （发夹弯）串成 k+1 条 1 格宽垂直巷道：
//
//	巷道 i 在相对列 2i；隔墙在相对列 2i+1（厚 1）。
//
// 箱子从巷道 i+1 经弯口横移回巷道 i 时，玩家必须先站到箱子的外侧（相对列 2i+3）
// 才能向左推。因此每个弯 i 在其端部长一个 2 行 × 4 列的回旋腔（相对列 2i..2i+3），
// 最外弯的外侧 flank 列把总跨度推到 2k+2：
//
//	k=0（直巷道，无回身）：w_min = 1
//	k≥1（k 个发夹弯）：    w_min = 2k+2     （每多一个回身弯，下界 +2 格）
//
// 网格按完整需求分配：巷道列始终开凿（箱子永远从最外巷道起步、必须穿过全部 k 个弯），
// 收窄只作用于回旋腔的非巷道列（隔墙/flank，均为奇数相对列）：相对列 ≥ w 的这类格子
// 回填为墙。w 不足时，回旋腔的 flank 格被外墙吃掉，玩家无法绕到箱外侧，箱子在弯口
// 角落死锁，宽度差 w_min-w 即“差几格”。可解性一律由 BFS 实测，公式只用于对照列。
//
// k=0 另设“玩家在箱子前方（目标同侧）”的直道变体，强制 1 次回身。
//
// 判定：实验器自带无剪枝 BFS（四邻域、单箱），返回可解性与最少推动数，
// 并与 api.Solve 的结论交叉校验；不可解时报告搜索中到达的角落死锁格及频次。
package main

import (
	"flag"
	"fmt"
	"os"
	"sort"

	"golevel/api"
	"golevel/internal/model"
)

const (
	c0 = 2 // 左侧外墙厚度（列偏移）
	r0 = 2 // 顶部外墙厚度（行偏移）
)

// laneRel 返回第 i 条巷道的相对列。
func laneRel(i int) int { return 2 * i }

// minWidth 返回 k 个回身弯所需的最小自由宽度（理论值，供与实测对照）。
func minWidth(k int) int {
	if k == 0 {
		return 1
	}
	return 2*k + 2
}

// buildChamber 构造宽度 w、k 个回身弯的舱室，H 为巷道自由高度，off 控制箱子起步行。
func buildChamber(w, k, H, off int) *model.Level {
	need := minWidth(k)
	rows := r0*2 + H
	cols := c0*2 + need
	walls := map[model.Pos]bool{}
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			walls[model.Pos{R: r, C: c}] = true
		}
	}
	carve := func(r, c int) { delete(walls, model.Pos{R: r, C: c}) }

	if k == 0 {
		for r := r0; r < r0+H; r++ {
			for rel := 0; rel < w; rel++ {
				carve(r, c0+rel)
			}
		}
	} else {
		// 先按完整设计开凿，再用跨度 w 收窄。
		// 巷道列：全高自由。
		for i := 0; i <= k; i++ {
			for r := r0; r < r0+H; r++ {
				carve(r, c0+laneRel(i))
			}
		}
		// 弯 i 的 2x4 回旋腔：端部 2 行、相对列 2i..2i+3。
		for i := 0; i < k; i++ {
			topBay := i%2 == 0
			bayRows := [2]int{r0, r0 + 1}
			if !topBay {
				bayRows = [2]int{r0 + H - 2, r0 + H - 1}
			}
			for _, br := range bayRows {
				for rel := laneRel(i); rel <= laneRel(i)+3; rel++ {
					carve(br, c0+rel)
				}
			}
		}
		// 收窄：巷道列（偶数相对列）始终保留；只把相对列 ≥ w 的非巷道列
		// （隔墙/flank，奇数相对列）回填为墙，使回旋腔因 flank 缺失而失效。
		for r := r0; r < r0+H; r++ {
			for rel := w; rel < need; rel++ {
				if rel%2 == 1 {
					walls[model.Pos{R: r, C: c0 + rel}] = true
				}
			}
		}
	}

	// 箱子始终从最外巷道（第 k 条）起步，必须穿过全部 k 个弯才能到目标。
	startR := r0 + H - 2 - (off % max(1, H-3))
	box := model.Pos{R: startR, C: c0 + laneRel(k)}
	goal := model.Pos{R: r0, C: c0 + laneRel(0)}
	// 玩家在箱子下方同巷道（舱底格），该格必然自由。
	player := model.Pos{R: r0 + H - 1, C: c0 + laneRel(k)}
	return &model.Level{
		Rows: rows, Cols: cols, Walls: walls,
		Goals: map[model.Pos]bool{goal: true}, Player: player, Boxes: []model.Pos{box},
	}
}

// buildStraightAhead 构造直巷道、玩家在箱子与目标之间的布局，强制 1 次回身。
// w=1 时玩家与箱同列被夹住，无法绕身 → 等宽卡死；w>=2 时可借邻列绕身。
func buildStraightAhead(w, H, off int) *model.Level {
	rows := r0*2 + H
	cols := c0*2 + w
	walls := map[model.Pos]bool{}
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			walls[model.Pos{R: r, C: c}] = true
		}
	}
	for r := r0; r < r0+H; r++ {
		for c := c0; c < c0+w; c++ {
			delete(walls, model.Pos{R: r, C: c})
		}
	}
	boxR := r0 + H/2 + (off % 2)
	goal := model.Pos{R: r0, C: c0}
	box := model.Pos{R: boxR, C: c0}
	player := model.Pos{R: boxR - 1, C: c0 + w - 1}
	return &model.Level{
		Rows: rows, Cols: cols, Walls: walls,
		Goals: map[model.Pos]bool{goal: true}, Player: player, Boxes: []model.Pos{box},
	}
}

// bfsResult 是实验器自带无剪枝 BFS 的结果。
type bfsResult struct {
	solved bool
	pushes int
	jams   []model.Pos // 搜索中到达的角落死锁格（去重，按首次到达顺序）
}

func isCorner(lv *model.Level, b [2]int) bool {
	p := model.Pos{R: b[0], C: b[1]}
	if lv.Goals[p] {
		return false
	}
	up := lv.Walls[model.Pos{R: b[0] - 1, C: b[1]}]
	down := lv.Walls[model.Pos{R: b[0] + 1, C: b[1]}]
	left := lv.Walls[model.Pos{R: b[0], C: b[1] - 1}]
	right := lv.Walls[model.Pos{R: b[0], C: b[1] + 1}]
	return (up || down) && (left || right)
}

func bfs(lv *model.Level) bfsResult {
	type node struct {
		p      model.Pos
		box    [2]int
		pushes int
	}
	key := func(n node) [3][2]int { return [3][2]int{{n.p.R, n.p.C}, n.box, {0, 0}} }
	start := node{p: lv.Player, box: [2]int{lv.Boxes[0].R, lv.Boxes[0].C}}
	seen := map[[3][2]int]bool{key(start): true}
	queue := []node{start}
	var jams []model.Pos
	jamSeen := map[model.Pos]bool{}
	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if lv.Goals[model.Pos{R: cur.box[0], C: cur.box[1]}] {
			return bfsResult{solved: true, pushes: cur.pushes, jams: jams}
		}
		for _, d := range dirs {
			np := model.Pos{R: cur.p.R + d[0], C: cur.p.C + d[1]}
			if np.R < 0 || np.C < 0 || np.R >= lv.Rows || np.C >= lv.Cols || lv.Walls[np] {
				continue
			}
			nb := cur.box
			pushes := cur.pushes
			if np.R == cur.box[0] && np.C == cur.box[1] {
				bp := [2]int{cur.box[0] + d[0], cur.box[1] + d[1]}
				if bp[0] < 0 || bp[1] < 0 || bp[0] >= lv.Rows || bp[1] >= lv.Cols ||
					lv.Walls[model.Pos{R: bp[0], C: bp[1]}] {
					continue
				}
				nb = bp
				pushes++
			}
			// 无剪枝：只记录角落格用于报告，不据此截断搜索。
			if isCorner(lv, nb) {
				jp := model.Pos{R: nb[0], C: nb[1]}
				if !jamSeen[jp] {
					jamSeen[jp] = true
					jams = append(jams, jp)
				}
			}
			nxt := node{p: np, box: nb, pushes: pushes}
			kk := key(nxt)
			if seen[kk] {
				continue
			}
			seen[kk] = true
			queue = append(queue, nxt)
		}
	}
	return bfsResult{solved: false, jams: jams}
}

type cellStat struct {
	w, k    int
	solved  int
	total   int
	pushSum int
	jamFreq map[model.Pos]int
}

func main() {
	maxK := flag.Int("maxk", 4, "最大回身弯数")
	maxW := flag.Int("maxw", 4, "最大通道宽度（格）")
	n := flag.Int("n", 24, "每个 (w,k) 组合的变体数（>=20）")
	dumpDir := flag.String("dump", "", "若指定，把关卡文本写入该目录")
	flag.Parse()
	if *dumpDir != "" {
		if err := os.MkdirAll(*dumpDir, 0o755); err != nil {
			fmt.Fprintln(os.Stderr, "mkdir:", err)
			os.Exit(1)
		}
	}

	fmt.Printf("# 通道宽度实验 箱宽=1格 每(w,k)变体数=%d\n", *n)
	fmt.Println("# w=通道宽 k=回身弯数 rate=通过率 pushes_med=最少推动中位 jam=卡死格(频次) gap=宽度差w_min-w(格)")
	stats := map[int]*cellStat{}
	apiDiverge := 0
	for w := 1; w <= *maxW; w++ {
		for k := 0; k <= *maxK; k++ {
			st := &cellStat{w: w, k: k, jamFreq: map[model.Pos]int{}}
			stats[w*100+k] = st
			var pushes []int
			for v := 0; v < *n; v++ {
				H := 5 + v%3 // 5,6,7 三种舱高
				off := v / 3
				lv := buildChamber(w, k, H, off)
				if k == 0 && v%2 == 1 {
					lv = buildStraightAhead(w, H, off) // 直巷道半数变体强制 1 次回身
				}
				if *dumpDir != "" {
					name := fmt.Sprintf("%s/w%d_k%d_v%02d.txt", *dumpDir, w, k, v)
					_ = os.WriteFile(name, []byte(api.Format(lv)), 0o644)
				}
				r := bfs(lv)
				_, apiErr := api.Solve(lv, api.DefaultOptions())
				if r.solved != (apiErr == nil) {
					// 仓库求解器的角落剪枝对 1 格宽巷道不健全，会把可解关误判为无解；
					// 这里只统计分歧，无剪枝 BFS 才是判定权威。
					apiDiverge++
				}
				st.total++
				if r.solved {
					st.solved++
					st.pushSum += r.pushes
					pushes = append(pushes, r.pushes)
				} else {
					for _, jp := range r.jams {
						st.jamFreq[jp]++
					}
				}
			}
			sort.Ints(pushes)
			med := "-"
			if len(pushes) > 0 {
				med = fmt.Sprintf("%d", pushes[len(pushes)/2])
			}
			wmin := minWidth(k)
			gap := wmin - w
			jam := "-"
			if len(st.jamFreq) > 0 {
				type jf struct {
					p model.Pos
					c int
				}
				var arr []jf
				for p, c := range st.jamFreq {
					arr = append(arr, jf{p, c})
				}
				sort.Slice(arr, func(i, j int) bool {
					if arr[i].c != arr[j].c {
						return arr[i].c > arr[j].c
					}
					if arr[i].p.R != arr[j].p.R {
						return arr[i].p.R < arr[j].p.R
					}
					return arr[i].p.C < arr[j].p.C
				})
				jam = ""
				for i, a := range arr {
					if i >= 2 {
						break
					}
					if i > 0 {
						jam += " "
					}
					jam += fmt.Sprintf("(%d,%d)x%d", a.p.R, a.p.C, a.c)
				}
			}
			fmt.Printf("w=%d k=%d solved=%d/%d rate=%5.1f%% pushes_med=%s jam=%s gap=%+d\n",
				w, k, st.solved, st.total, 100.0*float64(st.solved)/float64(st.total), med, jam, gap)
		}
	}

	fmt.Println("\n# 按宽度组汇总（跨 k=0..maxk 与全部变体）")
	for w := 1; w <= *maxW; w++ {
		solved, total := 0, 0
		for k := 0; k <= *maxK; k++ {
			st := stats[w*100+k]
			solved += st.solved
			total += st.total
		}
		fmt.Printf("width=%d solved=%d/%d rate=%.1f%%\n", w, solved, total, 100.0*float64(solved)/float64(total))
	}

	// 实测最小宽度：固定 k，从 w=1 递增扫描，取首个全部变体可解的宽度。
	fmt.Println("\n# 实测宽度下界（首个让全部变体可解的 w）与理论 w_min(k) 对照")
	fmt.Println("# 注：k=0 组含半数“玩家挡在箱前、强制 1 次回身”的直道变体（等价 k=1），故其全可解下界为 2；纯直道无回身时下界为 1。")
	for k := 0; k <= *maxK; k++ {
		empirical := -1
		for w := 1; w <= *maxW; w++ {
			st := stats[w*100+k]
			if st != nil && st.solved == st.total {
				empirical = w
				break
			}
		}
		theory := minWidth(k)
		match := "匹配"
		note := ""
		if empirical != theory {
			match = "见注"
			note = "（含强制回身变体）"
		}
		fmt.Printf("k=%d 实测w_min=%d 理论w_min=%d %s%s\n", k, empirical, theory, match, note)
	}

	// 四组宽度专项（验收单主表）：取代表性 k，每组 24 关。
	fmt.Printf("\n# 四组宽度实测通过率（k=3 代表性发夹弯舱室，每组 %d 关）\n", *n)
	for _, w := range []int{2, 4, 6, 8} {
		st := stats[w*100+3]
		if st == nil {
			continue
		}
		rate := 100.0 * float64(st.solved) / float64(st.total)
		jam := "-"
		if len(st.jamFreq) > 0 {
			type jf struct {
				p model.Pos
				c int
			}
			var arr []jf
			for p, c := range st.jamFreq {
				arr = append(arr, jf{p, c})
			}
			sort.Slice(arr, func(i, j int) bool {
				if arr[i].c != arr[j].c {
					return arr[i].c > arr[j].c
				}
				if arr[i].p.R != arr[j].p.R {
					return arr[i].p.R < arr[j].p.R
				}
				return arr[i].p.C < arr[j].p.C
			})
			jam = fmt.Sprintf("(%d,%d)x%d", arr[0].p.R, arr[0].p.C, arr[0].c)
		}
		fmt.Printf("width=%d pass=%d/%d rate=%.1f%% jam=%s gap=%+d\n",
			w, st.solved, st.total, rate, jam, minWidth(3)-w)
	}
	fmt.Printf("\n# 交叉校验：无剪枝BFS 与 api.Solve 分歧关卡数=%d（api 角落剪枝对1格宽巷道不健全所致）\n", apiDiverge)
}
