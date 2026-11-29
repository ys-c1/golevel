// 分析工具：枚举关卡的全部解（推动图上的简单路径），
// 检测 D4 对称群，按稳定子大小对解分组，验证轨道-稳定子分解，
// 并统计每条解与各反射轴的交点。
package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"golevel/internal/grid"
	"golevel/internal/model"
)

// ---------- 坐标与 D4 变换 ----------

type P = model.Pos

// Trans 是 D4 的一个等距变换，r,c 为格子的行列（均从零起）。
type Trans struct {
	Name   string
	Apply  func(r, c, R, C int) (int, int)
	IsRefl bool
}

func id(r, c, _, _ int) (int, int) { return r, c }
func rot90(r, c, _, C int) (int, int) { return c, C - 1 - r }
func rot180(r, c, R, C int) (int, int) { return R - 1 - r, C - 1 - c }
func rot270(r, c, R, _ int) (int, int) { return R - 1 - c, r }
func reflH(r, c, R, _ int) (int, int) { return R - 1 - r, c }
func reflV(r, c, _, C int) (int, int) { return r, C - 1 - c }
func reflD(r, c, _, _ int) (int, int) { return c, r }           // 主对角线 r=c
func reflA(r, c, R, C int) (int, int) { return C - 1 - c, R - 1 - r } // 反对角线

var d4 = []Trans{
	{"e", id, false},
	{"r90", rot90, false},
	{"r180", rot180, false},
	{"r270", rot270, false},
	{"H", reflH, true},
	{"V", reflV, true},
	{"D", reflD, true},
	{"A", reflA, true},
}

func compose(g, h Trans) Trans {
	return Trans{
		Name: g.Name + "∘" + h.Name,
		Apply: func(r, c, R, C int) (int, int) {
			r1, c1 := h.Apply(r, c, R, C)
			return g.Apply(r1, c1, R, C)
		},
	}
}

func sameTrans(t1, t2 Trans, R, C int) bool {
	for r := 0; r < R; r++ {
		for c := 0; c < C; c++ {
			a, b := t1.Apply(r, c, R, C)
			d, e := t2.Apply(r, c, R, C)
			if a != d || b != e {
				return false
			}
		}
	}
	return true
}

// ---------- 状态 ----------

type State struct {
	Player P
	Boxes  [][2]int // 已按行列排序
}

func skey(s State) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d,%d", s.Player.R, s.Player.C)
	for _, x := range s.Boxes {
		fmt.Fprintf(&b, "|%d,%d", x[0], x[1])
	}
	return b.String()
}

func sortBoxes(b [][2]int) {
	sort.Slice(b, func(i, j int) bool {
		if b[i][0] != b[j][0] {
			return b[i][0] < b[j][0]
		}
		return b[i][1] < b[j][1]
	})
}

func initialState(lv *model.Level) State {
	b := make([][2]int, len(lv.Boxes))
	for i, p := range lv.Boxes {
		b[i] = [2]int{p.R, p.C}
	}
	sortBoxes(b)
	return State{Player: lv.Player, Boxes: b}
}

func isSolved(lv *model.Level, s State) bool {
	for _, bx := range s.Boxes {
		if !lv.Goals[P{R: bx[0], C: bx[1]}] {
			return false
		}
	}
	return true
}

func boxAt(s State, p P) int {
	for i, b := range s.Boxes {
		if b[0] == p.R && b[1] == p.C {
			return i
		}
	}
	return -1
}

// reachable 玩家在不动箱子的前提下能走到哪些格子。
func reachable(lv *model.Level, s State) map[P]bool {
	seen := map[P]bool{s.Player: true}
	q := []P{s.Player}
	for len(q) > 0 {
		cur := q[0]
		q = q[1:]
		for _, n := range grid.Neighbors(lv, cur) {
			if seen[n] || boxAt(s, n) >= 0 {
				continue
			}
			seen[n] = true
			q = append(q, n)
		}
	}
	return seen
}

type Edge struct {
	From, To State
	Dir      [2]int
	BoxDest  P
	Pushes   int // 恒为 1，保留语义
}

// pushEdges 列出该状态下所有合法推动（含角落死锁剪枝，与 search 包一致）。
func pushEdges(lv *model.Level, s State) []Edge {
	reach := reachable(lv, s)
	dirs := [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	var out []Edge
	for _, b := range s.Boxes {
		bp := P{R: b[0], C: b[1]}
		for _, d := range dirs {
			behind := P{R: bp.R - d[0], C: bp.C - d[1]}
			front := P{R: bp.R + d[0], C: bp.C + d[1]}
			if !reach[behind] {
				continue
			}
			if front.R < 0 || front.C < 0 || front.R >= lv.Rows || front.C >= lv.Cols || lv.Walls[front] {
				continue
			}
			if boxAt(s, front) >= 0 {
				continue
			}
			nb := make([][2]int, len(s.Boxes))
			copy(nb, s.Boxes)
			idx := boxAt(s, bp)
			nb[idx] = [2]int{front.R, front.C}
			sortBoxes(nb)
			if cornerDead(lv, nb) {
				continue
			}
			out = append(out, Edge{
				From: s, To: State{Player: bp, Boxes: nb},
				Dir: d, BoxDest: front, Pushes: 1,
			})
		}
	}
	return out
}

func cornerDead(lv *model.Level, boxes [][2]int) bool {
	for _, b := range boxes {
		p := P{R: b[0], C: b[1]}
		if lv.Goals[p] {
			continue
		}
		up := lv.Walls[P{R: p.R - 1, C: p.C}] || p.R == 0
		down := lv.Walls[P{R: p.R + 1, C: p.C}] || p.R == lv.Rows-1
		left := lv.Walls[P{R: p.R, C: p.C - 1}] || p.C == 0
		right := lv.Walls[P{R: p.R, C: p.C + 1}] || p.C == lv.Cols-1
		if (up && left) || (up && right) || (down && left) || (down && right) {
			return true
		}
	}
	return false
}

// ---------- 对称群 ----------

// transformLevel 检查 t 是否为关卡（含玩家起点）的对称变换。
func transformLevel(lv *model.Level, t Trans) (*model.Level, bool) {
	R, C := lv.Rows, lv.Cols
	nw := map[P]bool{}
	for p := range lv.Walls {
		nr, nc := t.Apply(p.R, p.C, R, C)
		nw[P{R: nr, C: nc}] = true
	}
	if len(nw) != len(lv.Walls) {
		return nil, false
	}
	for p := range nw {
		if !lv.Walls[p] {
			return nil, false
		}
	}
	ng := map[P]bool{}
	for p := range lv.Goals {
		nr, nc := t.Apply(p.R, p.C, R, C)
		ng[P{R: nr, C: nc}] = true
	}
	if len(ng) != len(lv.Goals) {
		return nil, false
	}
	for p := range ng {
		if !lv.Goals[p] {
			return nil, false
		}
	}
	pr, pc := t.Apply(lv.Player.R, lv.Player.C, R, C)
	if pr != lv.Player.R || pc != lv.Player.C {
		return nil, false
	}
	var nb []P
	for _, b := range lv.Boxes {
		nr, nc := t.Apply(b.R, b.C, R, C)
		nb = append(nb, P{R: nr, C: nc})
	}
	sort.Slice(nb, func(i, j int) bool {
		if nb[i].R != nb[j].R {
			return nb[i].R < nb[j].R
		}
		return nb[i].C < nb[j].C
	})
	for i, b := range lv.Boxes {
		if b != nb[i] {
			return nil, false
		}
	}
	return &model.Level{Rows: R, Cols: C, Walls: nw, Goals: ng, Player: lv.Player, Boxes: nb}, true
}

// symmetryGroup 生成由 allowed 中通过校验的变换构成的闭包。
func symmetryGroup(lv *model.Level, allowed []Trans) []Trans {
	var gens []Trans
	for _, t := range allowed {
		if _, ok := transformLevel(lv, t); ok {
			gens = append(gens, t)
		}
	}
	group := []Trans{d4[0]}
	changed := true
	for changed {
		changed = false
		for _, g := range gens {
			for _, h := range group {
				c := compose(g, h)
				found := false
				for _, x := range group {
					if sameTrans(x, c, lv.Rows, lv.Cols) {
						found = true
						break
					}
				}
				if !found {
					group = append(group, c)
					changed = true
				}
			}
		}
	}
	return group
}

func transformState(lv *model.Level, s State, t Trans) State {
	R, C := lv.Rows, lv.Cols
	pr, pc := t.Apply(s.Player.R, s.Player.C, R, C)
	nb := make([][2]int, len(s.Boxes))
	for i, b := range s.Boxes {
		nr, nc := t.Apply(b[0], b[1], R, C)
		nb[i] = [2]int{nr, nc}
	}
	sortBoxes(nb)
	return State{Player: P{R: pr, C: pc}, Boxes: nb}
}

// ---------- 反射轴 ----------

type Axis struct {
	Name string
	On   func(r, c, R, C int) bool
}

var axes = []Axis{
	{"H(水平)", func(r, c, R, C int) bool { return R%2 == 1 && r == R/2 }},
	{"V(竖直)", func(r, c, R, C int) bool { return C%2 == 1 && c == C/2 }},
	{"D(主对角)", func(r, c, R, C int) bool { return R == C && r == c }},
	{"A(反对角)", func(r, c, R, C int) bool { return R == C && r+c == R-1 }},
}

// ---------- 主流程 ----------

type Graph struct {
	States []State
	Adj    map[string][]Edge
	Solved map[string]bool
}

func buildGraph(lv *model.Level) *Graph {
	start := initialState(lv)
	g := &Graph{Adj: map[string][]Edge{}, Solved: map[string]bool{}}
	seen := map[string]bool{skey(start): true}
	q := []State{start}
	for len(q) > 0 {
		s := q[0]
		q = q[1:]
		g.States = append(g.States, s)
		k := skey(s)
		if isSolved(lv, s) {
			g.Solved[k] = true
		}
		edges := pushEdges(lv, s)
		g.Adj[k] = edges
		for _, e := range edges {
			kk := skey(e.To)
			if !seen[kk] {
				seen[kk] = true
				q = append(q, e.To)
			}
		}
	}
	return g
}

type PathInfo struct {
	Edges      []Edge
	Stab       int                       // 稳定子大小
	AxisHits   map[string]int            // 每条轴：推动落点在轴上的次数
	AnyHit     bool
	OrbitKey   string
}

// enumerate 对推动图做 DFS，枚举从 start 到任意解状态的简单路径。
// cap 为路径条数上限，达到后停止并把 capped 置位。
func enumerate(lv *model.Level, g *Graph, group []Trans, allowedAxes []Axis, cap int) (infos []PathInfo, capped bool) {
	start := initialState(lv)
	vis := map[string]bool{skey(start): true}

	var dfs func(s State, edges []Edge)
	dfs = func(s State, edges []Edge) {
		if capped {
			return
		}
		k := skey(s)
		if g.Solved[k] {
			pi := PathInfo{Edges: append([]Edge(nil), edges...), AxisHits: map[string]int{}}
			for _, ax := range allowedAxes {
				n := 0
				for _, e := range pi.Edges {
					if ax.On(e.BoxDest.R, e.BoxDest.C, lv.Rows, lv.Cols) {
						n++
					}
				}
				pi.AxisHits[ax.Name] = n
				if n > 0 {
					pi.AnyHit = true
				}
			}
			pi.Stab = stabilizer(lv, pi, group)
			pi.OrbitKey = orbitKey(lv, pi, group)
			infos = append(infos, pi)
			if len(infos) >= cap {
				capped = true
			}
			return
		}
		for _, e := range g.Adj[k] {
			kk := skey(e.To)
			if vis[kk] {
				continue
			}
			vis[kk] = true
			dfs(e.To, append(edges, e))
			vis[kk] = false
			if capped {
				return
			}
		}
	}
	dfs(start, nil)
	return infos, capped
}

func pathStates(lv *model.Level, pi PathInfo) []State {
	start := initialState(lv)
	out := []State{start}
	cur := start
	for _, e := range pi.Edges {
		cur = e.To
		out = append(out, cur)
	}
	return out
}

// stabilizer 返回使整条推动路径状态序列不变的群元素个数。
func stabilizer(lv *model.Level, pi PathInfo, group []Trans) int {
	sts := pathStates(lv, pi)
	n := 0
	for _, t := range group {
		ok := true
		for _, s := range sts {
			ts := transformState(lv, s, t)
			if skey(ts) != skey(s) {
				ok = false
				break
			}
		}
		if ok {
			n++
		}
	}
	return n
}

// orbitKey 用路径在群作用下各像的规范表示做轨道指纹。
func orbitKey(lv *model.Level, pi PathInfo, group []Trans) string {
	sts := pathStates(lv, pi)
	var keys []string
	for _, t := range group {
		var parts []string
		for _, s := range sts {
			parts = append(parts, skey(transformState(lv, s, t)))
		}
		keys = append(keys, strings.Join(parts, ">>"))
	}
	sort.Strings(keys)
	return keys[0]
}

// ---------- 移动级枚举（交叉验证，仅小关卡） ----------

func countMovePaths(lv *model.Level, capStates int) (int, int) {
	type mstate struct {
		player P
		boxes  [][2]int
	}
	mk := func(s mstate) string { return skey(State{Player: s.player, Boxes: s.boxes}) }
	start := mstate{player: lv.Player, boxes: boxSlice(lv)}
	seen := map[string]bool{mk(start): true}
	total, optimal := 0, 0
	var dfs func(s mstate, depth int, best int) int
	dfs = func(s mstate, depth int, best int) int {
		solvedNow := true
		for _, b := range s.boxes {
			if !lv.Goals[P{R: b[0], C: b[1]}] {
				solvedNow = false
			}
		}
		myBest := best
		if solvedNow {
			total++
			if best < 0 || depth < best {
				myBest = depth
			}
			return myBest
		}
		dirs := [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
		for _, d := range dirs {
			np := P{R: s.player.R + d[0], C: s.player.C + d[1]}
			if np.R < 0 || np.C < 0 || np.R >= lv.Rows || np.C >= lv.Cols || lv.Walls[np] {
				continue
			}
			nb := make([][2]int, len(s.boxes))
			copy(nb, s.boxes)
			bi := -1
			for i, b := range nb {
				if b[0] == np.R && b[1] == np.C {
					bi = i
				}
			}
			if bi >= 0 {
				fp := P{R: np.R + d[0], C: np.C + d[1]}
				if fp.R < 0 || fp.C < 0 || fp.R >= lv.Rows || fp.C >= lv.Cols || lv.Walls[fp] {
					continue
				}
				blocked := false
				for _, b := range nb {
					if b[0] == fp.R && b[1] == fp.C {
						blocked = true
					}
				}
				if blocked {
					continue
				}
				nb[bi] = [2]int{fp.R, fp.C}
				if cornerDead(lv, nb) {
					continue
				}
			}
			sortBoxes(nb)
			ns := mstate{player: np, boxes: nb}
			k := mk(ns)
			if seen[k] {
				continue
			}
			seen[k] = true
			r := dfs(ns, depth+1, myBest)
			if r >= 0 && (myBest < 0 || r < myBest) {
				myBest = r
			}
			seen[k] = false
		}
		return myBest
	}
	best := dfs(start, 0, -1)
	// 再数一遍最短长度的条数
	var dfs2 func(s mstate, depth int)
	dfs2 = func(s mstate, depth int) {
		solvedNow := true
		for _, b := range s.boxes {
			if !lv.Goals[P{R: b[0], C: b[1]}] {
				solvedNow = false
			}
		}
		if solvedNow {
			if depth == best {
				optimal++
			}
			return
		}
		if depth >= best {
			return
		}
		dirs := [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
		for _, d := range dirs {
			np := P{R: s.player.R + d[0], C: s.player.C + d[1]}
			if np.R < 0 || np.C < 0 || np.R >= lv.Rows || np.C >= lv.Cols || lv.Walls[np] {
				continue
			}
			nb := make([][2]int, len(s.boxes))
			copy(nb, s.boxes)
			bi := -1
			for i, b := range nb {
				if b[0] == np.R && b[1] == np.C {
					bi = i
				}
			}
			if bi >= 0 {
				fp := P{R: np.R + d[0], C: np.C + d[1]}
				if fp.R < 0 || fp.C < 0 || fp.R >= lv.Rows || fp.C >= lv.Cols || lv.Walls[fp] {
					continue
				}
				blocked := false
				for _, b := range nb {
					if b[0] == fp.R && b[1] == fp.C {
						blocked = true
					}
				}
				if blocked {
					continue
				}
				nb[bi] = [2]int{fp.R, fp.C}
				if cornerDead(lv, nb) {
					continue
				}
			}
			sortBoxes(nb)
			ns := mstate{player: np, boxes: nb}
			k := mk(ns)
			if seen[k] {
				continue
			}
			seen[k] = true
			dfs2(ns, depth+1)
			seen[k] = false
		}
	}
	seen = map[string]bool{mk(start): true}
	dfs2(start, 0)
	return total, optimal
}

func boxSlice(lv *model.Level) [][2]int {
	b := make([][2]int, len(lv.Boxes))
	for i, p := range lv.Boxes {
		b[i] = [2]int{p.R, p.C}
	}
	sortBoxes(b)
	return b
}

// ---------- 输出 ----------

const pathCap = 200000

func analyze(name, text string, groupSet string) {
	lv, err := grid.Parse(text)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: 解析失败: %v\n", name, err)
		os.Exit(1)
	}
	var allowed []Trans
	switch groupSet {
	case "d4":
		allowed = d4
	case "hv":
		allowed = []Trans{d4[0], d4[4], d4[5], d4[2]} // e,H,V,r180
	default:
		panic("bad group set")
	}
	group := symmetryGroup(lv, allowed)
	// 只保留反射变换确实属于该对称群的轴。
	axisTrans := map[string]Trans{"H(水平)": d4[4], "V(竖直)": d4[5], "D(主对角)": d4[6], "A(反对角)": d4[7]}
	var allowedAxes []Axis
	for _, ax := range axes {
		t := axisTrans[ax.Name]
		for _, gx := range group {
			if sameTrans(gx, t, lv.Rows, lv.Cols) {
				allowedAxes = append(allowedAxes, ax)
				break
			}
		}
	}
	g := buildGraph(lv)
	infos, capped := enumerate(lv, g, group, allowedAxes, pathCap)

	fmt.Printf("================ %s [%s] ================\n", name, groupSet)
	fmt.Print(grid.Format(lv))
	var gnames []string
	for _, t := range group {
		gnames = append(gnames, t.Name)
	}
	fmt.Printf("对称群阶 |G|=%d，元素: %v\n", len(group), gnames)
	fmt.Printf("可达状态数=%d，解状态数=%d\n", len(g.States), len(g.Solved))
	if capped {
		fmt.Printf("解的条数(推动图简单路径)>=%d（触达枚举上限，后续统计仅基于已枚举部分）\n", pathCap)
	} else {
		fmt.Printf("解的条数(推动图简单路径)=%d\n", len(infos))
	}

	// 按稳定子分组
	byStab := map[int]int{}
	orbitSeen := map[string]int{}
	orbitStab := map[string]int{}
	freeCount := 0
	hitCount := 0
	for _, pi := range infos {
		byStab[pi.Stab]++
		orbitSeen[pi.OrbitKey]++
		orbitStab[pi.OrbitKey] = pi.Stab
		if pi.Stab == 1 {
			freeCount++
		}
		if pi.AnyHit {
			hitCount++
		}
	}
	fmt.Println("按稳定子大小分组:")
	stabs := make([]int, 0, len(byStab))
	for k := range byStab {
		stabs = append(stabs, k)
	}
	sort.Ints(stabs)
	for _, s := range stabs {
		fmt.Printf("  |Stab|=%d 的解: %d 条\n", s, byStab[s])
	}
	// 轨道校验
	ok := true
	for k, n := range orbitSeen {
		want := len(group) / orbitStab[k]
		if n != want {
			ok = false
			fmt.Printf("  !! 轨道 %s 大小=%d，期望 |G|/|Stab|=%d\n", k[:minInt(12, len(k))], n, want)
		}
	}
	if ok {
		fmt.Printf("轨道-稳定子校验通过: 共 %d 条轨道，每条大小=|G|/|Stab|\n", len(orbitSeen))
	}
	divisible := len(infos)%len(group) == 0
	fmt.Printf("解数 %% |G| = %d %% %d = %d（%s）\n", len(infos), len(group), len(infos)%len(group),
		map[bool]string{true: "整除", false: "不整除"}[divisible])

	// 判定条件：每条解与每条轴交点为零
	fmt.Println("判定条件（所有解对每条轴的交点数均为 0）:")
	allZero := true
	for _, ax := range allowedAxes {
		nonzero := 0
		maxHit := 0
		for _, pi := range infos {
			if pi.AxisHits[ax.Name] > 0 {
				nonzero++
			}
			if pi.AxisHits[ax.Name] > maxHit {
				maxHit = pi.AxisHits[ax.Name]
			}
		}
		if nonzero > 0 {
			allZero = false
		}
		fmt.Printf("  轴 %s: 与该轴相交的解 %d 条，单条最多交点 %d\n", ax.Name, nonzero, maxHit)
	}
	fmt.Printf("判定结果: 零交点=%v；自由轨道解(Stab=1)=%d/%d\n", allZero, freeCount, len(infos))

	// 判错组：列出与轴相交的步数分布
		if !allZero {
			fmt.Println("与对称轴相交的步数（每条相交解）:")
			for i, pi := range infos {
				if pi.AnyHit {
					fmt.Printf("  解#%d (Stab=%d, 推动数=%d): %v\n", i+1, pi.Stab, len(pi.Edges), pi.AxisHits)
				}
			}
		}

	// 移动级交叉验证（仅小图）
	if len(g.States) <= 12 {
		total, optimal := countMovePaths(lv, 1<<20)
		fmt.Printf("交叉验证 移动级: 简单路径解=%d 条，其中最短移动解=%d 条\n", total, optimal)
	}
	fmt.Println()
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: analyzer <levels-dir|level-file ...>")
		os.Exit(2)
	}
	var targets []string
	for _, arg := range os.Args[1:] {
		fi, err := os.Stat(arg)
		if err != nil {
			panic(err)
		}
		if fi.IsDir() {
			entries, err := os.ReadDir(arg)
			if err != nil {
				panic(err)
			}
			for _, e := range entries {
				if strings.HasSuffix(e.Name(), ".txt") {
					targets = append(targets, arg+"/"+e.Name())
				}
			}
		} else {
			targets = append(targets, arg)
		}
	}
	sort.Strings(targets)
	for _, path := range targets {
		b, err := os.ReadFile(path)
		if err != nil {
			panic(err)
		}
		name := strings.TrimSuffix(path[strings.LastIndex(path, "/")+1:], ".txt")
		analyze(name, string(b), "d4")
		analyze(name, string(b), "hv")
	}
}
