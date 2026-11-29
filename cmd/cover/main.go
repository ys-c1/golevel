// Command cover 测量“从通关态倒推 n 步”这一生成法对可解关卡的覆盖率。
//
// 实验设计：
//   - 固定棋盘（generator.DefaultBoard），状态空间 = 3 个箱子放在 36 个非墙格、
//     玩家放在其余空格的所有合法摆放（玩家不与箱子重叠）。
//   - 从该状态空间均匀随机抽样 1000 个状态（有放回），用推动图 BFS 求 d*：
//     可解且 d* ≤ n 即“被倒推 n 步生成法覆盖”。覆盖率 = 命中数 / 可解样本数，
//     同时报告可解样本占全部抽样的比例。
//   - 另对 n∈{0,5,10,20} 各直接倒推生成 1000 个关卡，统计其 d* 分布，
//     与抽样覆盖率互相印证。
//   - 阈值 0.6：求满足覆盖率 ≥ 0.6 的最小 n（下界），并给出反解方式。
package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"sort"

	"golevel/internal/generator"
	"golevel/internal/model"
)

func main() {
	samples := flag.Int("samples", 1000, "随机抽样次数")
	seed := flag.Int64("seed", 20261129, "随机种子")
	flag.Parse()

	board, err := generator.ParseBoard(generator.DefaultBoard)
	if err != nil {
		fmt.Fprintln(os.Stderr, "棋盘解析失败:", err)
		os.Exit(1)
	}
	floors := board.Floors()
	rng := rand.New(rand.NewSource(*seed))
	steps := []int{0, 5, 10, 20}
	threshold := 0.6

	fmt.Printf("棋盘非墙格数=%d 箱子数=%d 抽样次数=%d 阈值=%.2f\n\n",
		len(floors), len(board.Solved().Boxes), *samples, threshold)

	// ---- 第一部分：在全部合法状态上均匀抽样，求每个状态的 d* ----
	type stat struct {
		total, solvable int
		hit             map[int]int // 各 n 的命中数
		dist            map[int]int // 可解样本的 d* 分布
	}
	st := stat{hit: map[int]int{}, dist: map[int]int{}}
	maxD := 0
	for i := 0; i < *samples; i++ {
		if (i+1)%100 == 0 {
			fmt.Fprintf(os.Stderr, "抽样进度 %d/%d（可解 %d）\n", i+1, *samples, st.solvable)
		}
		s := sampleState(rng, floors, 3)
		st.total++
		// 快速排除：任一箱子落在非目标角落即永久死锁，无需整图 BFS。
		if cornerDeadlocked(board, s) {
			continue
		}
		d, ok := board.PushDistance(s)
		if !ok {
			continue
		}
		st.solvable++
		st.dist[d]++
		if d > maxD {
			maxD = d
		}
		for _, n := range steps {
			if d <= n {
				st.hit[n]++
			}
		}
	}

	fmt.Println("== 一、均匀随机抽样（全部合法状态空间） ==")
	fmt.Printf("有效抽样=%d  其中可解=%d（可解比例 %.3f）\n", st.total, st.solvable,
		float64(st.solvable)/float64(st.total))
	fmt.Println("d* 分布（可解样本）:")
	ds := make([]int, 0, len(st.dist))
	for d := range st.dist {
		ds = append(ds, d)
	}
	sort.Ints(ds)
	var cum int
	for _, d := range ds {
		cum += st.dist[d]
		fmt.Printf("  d*=%2d  样本=%3d  累计=%3d  经验 CDF=%.3f\n",
			d, st.dist[d], cum, float64(cum)/float64(st.solvable))
	}
	fmt.Println()
	fmt.Println("覆盖率 C(n) = #{可解且 d*≤n} / #{可解样本}:")
	for _, n := range steps {
		c := float64(st.hit[n]) / float64(st.solvable)
		mark := ""
		if c >= threshold {
			mark = "  ✓达标"
		}
		fmt.Printf("  n=%2d  命中=%4d  覆盖率=%.3f%s\n", n, st.hit[n], c, mark)
	}

	// ---- 阈值反解：求最小 n 使经验覆盖率 ≥ 0.6 ----
	lower := -1
	for n := 0; n <= maxD; n++ {
		h := 0
		for d, cnt := range st.dist {
			if d <= n {
				h += cnt
			}
		}
		if float64(h)/float64(st.solvable) >= threshold {
			lower = n
			break
		}
	}
	fmt.Printf("\n== 二、阈值反解（覆盖率 ≥ %.0f%%） ==\n", threshold*100)
	if lower < 0 {
		fmt.Println("在观测到的 d* 范围内无 n 达标")
	} else {
		h := 0
		for d, cnt := range st.dist {
			if d <= lower {
				h += cnt
			}
		}
		fmt.Printf("最小倒推步数下界 n* = %d（该点经验覆盖率 %.3f）\n",
			lower, float64(h)/float64(st.solvable))
		fmt.Println("反解方法：对经验 CDF 取逆 n* = min{ n : (1/S)Σ_{d≤n} count(d) ≥ 0.6 }")
	}

	// ---- 第二部分：直接倒推生成，统计生成关卡的 d* 分布 ----
	fmt.Println("\n== 三、倒推生成法实测（每组 1000 个关卡） ==")
	for _, n := range steps {
		gen := generator.New(board, *seed+int64(n))
		dist := map[int]int{}
		generated, deadEnds := 0, 0
		for generated < *samples {
			s, err := gen.Generate(n)
			if err != nil {
				deadEnds++
				// 死胡同后换新种子继续，保证凑满 samples 个成功样本
				gen = generator.New(board, *seed+int64(n)*7919+int64(deadEnds))
				continue
			}
			d, ok := board.PushDistance(s)
			if !ok {
				fmt.Fprintf(os.Stderr, "n=%d 出现无解关卡，理论不应发生\n", n)
				os.Exit(2)
			}
			dist[d]++
			generated++
		}
		dd := make([]int, 0, len(dist))
		for d := range dist {
			dd = append(dd, d)
		}
		sort.Ints(dd)
		minD, maxDg, sum := 1<<30, 0, 0
		for _, d := range dd {
			if d < minD {
				minD = d
			}
			if d > maxDg {
				maxDg = d
			}
			sum += d * dist[d]
		}
		within := 0
		for d, c := range dist {
			if d <= n {
				within += c
			}
		}
		fmt.Printf("n=%2d: 成功=%d 死胡同重试=%d  d*∈[%d,%d] 均值=%.2f  d*≤n 占比=%.3f\n",
			n, generated, deadEnds, minD, maxDg, float64(sum)/float64(generated),
			float64(within)/float64(generated))
	}
}

// sampleState 在 floors 上均匀抽 3 个互不相同的箱子格，再从剩余格抽玩家格。
func sampleState(rng *rand.Rand, floors []model.Pos, boxes int) model.State {
	idx := rng.Perm(len(floors))
	bs := make([][2]int, boxes)
	used := map[model.Pos]bool{}
	for i := 0; i < boxes; i++ {
		p := floors[idx[i]]
		bs[i] = [2]int{p.R, p.C}
		used[p] = true
	}
	var player model.Pos
	for {
		p := floors[rng.Intn(len(floors))]
		if !used[p] {
			player = p
			break
		}
	}
	return model.State{Player: player, Boxes: bs}
}

// cornerDeadlocked 判断是否有箱子落在非目标角落（两个相邻方向都是墙或边界）。
// 这样的箱子无法再被推动，属于永久死锁，可直接判无解而不必跑完整 BFS。
func cornerDeadlocked(board *generator.Board, s model.State) bool {
	blocked := func(r, c int) bool {
		if r < 0 || c < 0 || r >= board.Rows || c >= board.Cols {
			return true
		}
		return board.Walls[model.Pos{R: r, C: c}]
	}
	for _, x := range s.Boxes {
		p := model.Pos{R: x[0], C: x[1]}
		if board.Goals[p] {
			continue
		}
		up, down := blocked(x[0]-1, x[1]), blocked(x[0]+1, x[1])
		left, right := blocked(x[0], x[1]-1), blocked(x[0], x[1]+1)
		if (up && left) || (up && right) || (down && left) || (down && right) {
			return true
		}
	}
	return false
}
