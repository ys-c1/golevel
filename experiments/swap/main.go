// 互换去重主张的反例与通行度判定实验。
//
// 语义约定：
//   - 仓库自带 search.Solve 是无标签语义（状态键对箱子坐标排序，目标任意匹配），
//     互换两箱位置在那里是同一个状态，可解性恒等——这正是"直接去重"主张成立的范围。
//   - 本实验另实现带身份语义：箱子按下标编号，目标也按下标配对（彩色箱-彩色门），
//     互换两个箱子的位置会改变"谁去哪个门"，可解性可能改变。
//   - 通行度 = 四邻非墙格数，与 search.NeighborCount / grid.Neighbors 同源。
package main

import (
	"fmt"
	"strings"

	"golevel/api"
	"golevel/internal/grid"
	"golevel/internal/model"
	"golevel/internal/search"
)

// ---------- 关卡 ----------

// L1：两箱窄道反例。行宽 9。
// 行2 是唯一的水平通道（上、下均为墙），G0 在左死端 (2,1)，G1 在右死端 (2,7)；
// B0=(2,2)、B1=(2,6)，玩家从正中凹室 (3,4) 进入。
const L1 = "#########\n" +
	"#########\n" +
	"#.$   $.#\n" +
	"####@####\n" +
	"#########\n"

// L2：两箱开放房间，四邻完全对称。
const L2 = "#######\n" +
	"#     #\n" +
	"# . . #\n" +
	"# $@$ #\n" +
	"#     #\n" +
	"#######\n"

// L3：三箱混合。左侧是一格宽水平槽（上下夹墙），其余为开放房间。
// G0=(2,1) 左死端，G1=(2,9) 右侧，G2=(4,5) 下方；
// B0=(2,2) 槽内，B1=(2,8)，B2=(3,5)，玩家 (2,5)。
const L3 = "###########\n" +
	"# #       #\n" +
	"#.$  @  $.#\n" +
	"# #  $    #\n" +
	"#    .    #\n" +
	"###########\n"

type pairSpec struct {
	name      string
	levelText string
	i, j      int // 互换的两个带身份箱子下标
}

var pairs = []pairSpec{
	{"P1 L1 窄道两侧箱", L1, 0, 1}, // 2 箱
	{"P2 L2 开放房两箱", L2, 0, 1}, // 2 箱
	{"P3 L3 槽内箱×房间箱", L3, 0, 2}, // 3 箱
	{"P4 L3 右箱×房间箱", L3, 1, 2}, // 3 箱
}

// ---------- 带身份 BFS（箱 i 必须到目标 i） ----------

type labeledResult struct {
	solvable bool
	pushes   int
	states   int
	order    string
}

// solveLabeled 在箱子/目标均带身份的语义下做 BFS。
// 目标按坐标排序后与箱子下标一一配对；dirOrder 只改变扩展顺序。
func solveLabeled(lv *model.Level, dirOrder string) labeledResult {
	n := len(lv.Boxes)
	start := make([][2]int, n)
	for i, b := range lv.Boxes {
		start[i] = [2]int{b.R, b.C}
	}
	goals := make([][2]int, 0, len(lv.Goals))
	for g := range lv.Goals {
		goals = append(goals, [2]int{g.R, g.C})
	}
	// 目标排序，保证与箱子初始下标配对稳定。
	sortGoals(goals)

	type state struct {
		player [2]int
		boxes  [][2]int
	}
	encode := func(p [2]int, boxes [][2]int) string {
		var b strings.Builder
		b.WriteByte(byte(p[0]) + 16)
		b.WriteByte(byte(p[1]) + 16)
		for _, bx := range boxes { // 保序：身份信息在顺序里，不能排序
			b.WriteByte(byte(bx[0]) + 16)
			b.WriteByte(byte(bx[1]) + 16)
		}
		return b.String()
	}
	occupied := func(boxes [][2]int, r, c int) bool {
		for _, bx := range boxes {
			if bx[0] == r && bx[1] == c {
				return true
			}
		}
		return false
	}
	solved := func(boxes [][2]int) bool {
		for i, g := range goals { // 箱 i 必须在目标 i 上
			if boxes[i][0] != g[0] || boxes[i][1] != g[1] {
				return false
			}
		}
		return true
	}

	dirs := dirsInOrder(dirOrder)
	root := state{player: [2]int{lv.Player.R, lv.Player.C}, boxes: start}
	seen := map[string]bool{encode(root.player, root.boxes): true}
	type queueItem struct {
		st     state
		pushes int
	}
	queue := []queueItem{{root, 0}}
	visited := 1
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if solved(cur.st.boxes) {
			return labeledResult{true, cur.pushes, visited, dirOrder}
		}
		for _, d := range dirs {
			pr, pc := cur.st.player[0]+d[0], cur.st.player[1]+d[1]
			if pr < 0 || pc < 0 || pr >= lv.Rows || pc >= lv.Cols || lv.Walls[model.Pos{R: pr, C: pc}] {
				continue
			}
			boxes := make([][2]int, n)
			copy(boxes, cur.st.boxes)
			pushes := cur.pushes
			if idx := indexOf(boxes, pr, pc); idx >= 0 {
				br, bc := pr+d[0], pc+d[1]
				if br < 0 || bc < 0 || br >= lv.Rows || bc >= lv.Cols || lv.Walls[model.Pos{R: br, C: bc}] {
					continue
				}
				if occupied(boxes, br, bc) {
					continue
				}
				boxes[idx] = [2]int{br, bc}
				pushes++
			}
			k := encode([2]int{pr, pc}, boxes)
			if seen[k] {
				continue
			}
			seen[k] = true
			visited++
			queue = append(queue, queueItem{state{[2]int{pr, pc}, boxes}, pushes})
		}
	}
	return labeledResult{false, -1, visited, dirOrder}
}

func sortGoals(g [][2]int) {
	for i := 1; i < len(g); i++ {
		for j := i; j > 0 && (g[j][0] < g[j-1][0] || g[j][0] == g[j-1][0] && g[j][1] < g[j-1][1]); j-- {
			g[j], g[j-1] = g[j-1], g[j]
		}
	}
}

func dirsInOrder(order string) [4][2]int {
	all := map[string][2]int{
		"u": {-1, 0}, "d": {1, 0}, "l": {0, -1}, "r": {0, 1},
	}
	out := [4][2]int{}
	for i := 0; i < 4; i++ {
		out[i] = all[string(order[i])]
	}
	return out
}

func indexOf(boxes [][2]int, r, c int) int {
	for i, b := range boxes {
		if b[0] == r && b[1] == c {
			return i
		}
	}
	return -1
}

// ---------- 关卡操作 ----------

// swappedLevel 交换下标 i、j 两个箱子的位置（身份随下标走），玩家与墙体不变。
func swappedLevel(lv *model.Level, i, j int) *model.Level {
	cp := *lv
	cp.Walls = lv.Walls
	cp.Goals = lv.Goals
	cp.Boxes = make([]model.Pos, len(lv.Boxes))
	copy(cp.Boxes, lv.Boxes)
	cp.Boxes[i], cp.Boxes[j] = cp.Boxes[j], cp.Boxes[i]
	return &cp
}

// degree 通行度：四邻非墙格数（与 search.NeighborCount 同源）。
func degree(lv *model.Level, p model.Pos) int { return search.NeighborCount(lv, p) }

// ---------- 主流程 ----------

func main() {
	fmt.Println(strings.Repeat("=", 78))
	fmt.Println("一、反例：窄道两侧两箱互换，带身份语义下 可解 -> 无解")
	fmt.Println(strings.Repeat("=", 78))
	demoCounterexample()

	fmt.Println()
	fmt.Println(strings.Repeat("=", 78))
	fmt.Println("二、四组箱对：真实可解性（带身份 BFS） vs 通行度判定（度差=0 预测保持）")
	fmt.Println(strings.Repeat("=", 78))

	type rowOut struct {
		spec                              pairSpec
		posI, posJ                        model.Pos
		degI, degJ, diff                  int
		before, afterA, afterB            labeledResult
		unlabeledBefore, unlabeledAfterOK bool
		predictKeep, misjudged            bool
	}
	var rows []rowOut
	misjudgeCount := 0
	errorSum := 0
	for _, sp := range pairs {
		lv, err := api.Parse(sp.levelText)
		must(err)
		pi, pj := lv.Boxes[sp.i], lv.Boxes[sp.j]
		di, dj := degree(lv, pi), degree(lv, pj)
		diff := di - dj
		if diff < 0 {
			diff = -diff
		}

		before := solveLabeled(lv, "udlr")
		sw := swappedLevel(lv, sp.i, sp.j)
		afterA := solveLabeled(sw, "udlr")
		afterB := solveLabeled(sw, "rlud") // 反向枚举顺序重跑，排除运气

		_, errBefore := api.Solve(lv, api.DefaultOptions())
		_, errAfter := api.Solve(sw, api.DefaultOptions())

		predictKeep := diff == 0
		actualKeep := before.solvable == afterA.solvable
		mis := predictKeep != actualKeep
		if mis {
			misjudgeCount++
			errorSum += diff
		}
		rows = append(rows, rowOut{
			spec: sp, posI: pi, posJ: pj, degI: di, degJ: dj, diff: diff,
			before: before, afterA: afterA, afterB: afterB,
			unlabeledBefore: errBefore == nil, unlabeledAfterOK: errAfter == nil,
			predictKeep: predictKeep, misjudged: mis,
		})
	}

	fmt.Printf("%-16s %-15s %-4s %-4s %-5s %-11s %-11s %-11s %-7s %s\n",
		"箱对", "两格(r,c)", "度i", "度j", "度差", "互换前", "互换后", "反向重跑", "度判定", "误判")
	for _, r := range rows {
		sol := func(x labeledResult) string {
			if x.solvable {
				return fmt.Sprintf("可解(p=%d)", x.pushes)
			}
			return fmt.Sprintf("无解(%d态)", x.states)
		}
		pred := "变化"
		if r.predictKeep {
			pred = "保持"
		}
		mis := ""
		if r.misjudged {
			mis = "★是"
		}
		fmt.Printf("%-16s (%d,%d)/(%d,%d) %-4d %-4d %-5d %-11s %-11s %-11s %-7s %s\n",
			r.spec.name,
			r.posI.R, r.posI.C, r.posJ.R, r.posJ.C,
			r.degI, r.degJ, r.diff,
			sol(r.before), sol(r.afterA), sol(r.afterB), pred, mis)
	}

	fmt.Println()
	fmt.Println("三、无标签求解器（仓库 search.Solve）对照——互换不改变占据集合：")
	for _, r := range rows {
		fmt.Printf("  %-16s 互换前可解=%-5v 互换后可解=%-5v\n",
			r.spec.name, r.unlabeledBefore, r.unlabeledAfterOK)
	}

	fmt.Println()
	fmt.Println(strings.Repeat("=", 78))
	fmt.Printf("误判数 = %d\n", misjudgeCount)
	fmt.Printf("误差   = %d （口径：各误判组 |度差| 之和；度相同而误判的组贡献 0）\n", errorSum)
	fmt.Println(strings.Repeat("=", 78))
	for _, r := range rows {
		if r.misjudged {
			fmt.Printf("判错组 %s：两格坐标 (%d,%d) 与 (%d,%d)，通行度分别为 %d、%d，度差 %d\n",
				r.spec.name, r.posI.R, r.posI.C, r.posJ.R, r.posJ.C,
				r.degI, r.degJ, r.diff)
		}
	}
}

func demoCounterexample() {
	lv, err := api.Parse(L1)
	must(err)
	fmt.Println(grid.Format(lv))
	fmt.Println("身份配对：B0=(2,2)->G0=(2,1)，B1=(2,6)->G1=(2,7)，玩家凹室 (3,4)")
	fmt.Printf("两格通行度：(2,2)=%d，(2,6)=%d，度差=0 -> 度判定预测互换保持可解\n",
		degree(lv, lv.Boxes[0]), degree(lv, lv.Boxes[1]))

	before := solveLabeled(lv, "udlr")
	fmt.Printf("互换前（带身份 BFS）：可解=%v，最少推动=%d，访问状态=%d\n",
		before.solvable, before.pushes, before.states)

	sw := swappedLevel(lv, 0, 1)
	fmt.Println()
	fmt.Println("互换 B0、B1 位置后（B0 被迫去右门 G1 方向、B1 去左门 G0 方向）：")
	fmt.Println(grid.Format(sw))
	a1 := solveLabeled(sw, "udlr")
	a2 := solveLabeled(sw, "rlud")
	fmt.Printf("互换后（扩展顺序 udlr）：可解=%v，访问状态=%d（搜索耗尽即穷举证明无解）\n",
		a1.solvable, a1.states)
	fmt.Printf("互换后（扩展顺序 rlud）：可解=%v，访问状态=%d（两种枚举顺序结论一致）\n",
		a2.solvable, a2.states)

	_, e1 := api.Solve(lv, api.DefaultOptions())
	_, e2 := api.Solve(sw, api.DefaultOptions())
	fmt.Printf("无标签求解器对照：互换前 err=%v，互换后 err=%v（占据集合相同，必然同解）\n", e1, e2)
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
