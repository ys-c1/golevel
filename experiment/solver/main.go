// 推动最优求解器 + 通道宽度实验。
// 与生产代码 internal/search 不同，这里按“推动”为首要代价做 Dijkstra：
// 每个状态先对玩家做 flood-fill，再枚举所有合法推箱动作（每条边 = 1 次推动 +
// 走到箱后的最短步数），因此首次弹出终局即最少推动数，同推动数下步数最少。
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golevel/api"
)

type Pos struct{ R, C int }

type Level struct {
	Name   string
	Width  int // 通道内部宽度（格）
	Rows   int
	Cols   int
	Wall   map[Pos]bool
	Goals  map[Pos]bool
	Player Pos
	Boxes  []Pos
	Text   string
}

func parseLevel(name string, width int, text string) *Level {
	lines := splitLines(text)
	rows := len(lines)
	cols := 0
	for _, ln := range lines {
		if len(ln) > cols {
			cols = len(ln)
		}
	}
	lv := &Level{
		Name: name, Width: width, Rows: rows, Cols: cols, Text: text,
		Wall: map[Pos]bool{}, Goals: map[Pos]bool{},
	}
	for r, ln := range lines {
		for c := 0; c < cols; c++ {
			ch := byte(' ')
			if c < len(ln) {
				ch = ln[c]
			}
			p := Pos{r, c}
			switch ch {
			case '#':
				lv.Wall[p] = true
			case '.':
				lv.Goals[p] = true
			case '$':
				lv.Boxes = append(lv.Boxes, p)
			case '@':
				lv.Player = p
			case '*':
				lv.Boxes = append(lv.Boxes, p)
				lv.Goals[p] = true
			case '+':
				lv.Player = p
				lv.Goals[p] = true
			}
		}
	}
	sort.Slice(lv.Boxes, func(i, j int) bool {
		if lv.Boxes[i].R != lv.Boxes[j].R {
			return lv.Boxes[i].R < lv.Boxes[j].R
		}
		return lv.Boxes[i].C < lv.Boxes[j].C
	})
	return lv
}

func splitLines(text string) []string {
	var out []string
	cur := ""
	for _, ch := range text {
		if ch == '\n' {
			out = append(out, cur)
			cur = ""
		} else {
			cur += string(ch)
		}
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

var dirs = []struct {
	d  [2]int
	u  string // 推动（大写）
	mv string // 走动（小写）
	op string
}{
	{[2]int{-1, 0}, "U", "u", "d"},
	{[2]int{1, 0}, "D", "d", "u"},
	{[2]int{0, -1}, "L", "l", "r"},
	{[2]int{0, 1}, "R", "r", "l"},
}

func (lv *Level) free(p Pos, boxes map[Pos]bool) bool {
	if p.R < 0 || p.C < 0 || p.R >= lv.Rows || p.C >= lv.Cols {
		return false
	}
	return !lv.Wall[p] && !boxes[p]
}

// floodFill 返回玩家可达格及其最短步数。
func (lv *Level) floodFill(start Pos, boxes map[Pos]bool) map[Pos]int {
	dist := map[Pos]int{start: 0}
	queue := []Pos{start}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, dir := range dirs {
			np := Pos{cur.R + dir.d[0], cur.C + dir.d[1]}
			if !lv.free(np, boxes) {
				continue
			}
			if _, ok := dist[np]; ok {
				continue
			}
			dist[np] = dist[cur] + 1
			queue = append(queue, np)
		}
	}
	return dist
}

func (lv *Level) isCorner(p Pos) bool {
	if lv.Goals[p] {
		return false
	}
	up := lv.Wall[Pos{p.R - 1, p.C}] || p.R == 0
	down := lv.Wall[Pos{p.R + 1, p.C}] || p.R == lv.Rows-1
	left := lv.Wall[Pos{p.R, p.C - 1}] || p.C == 0
	right := lv.Wall[Pos{p.R, p.C + 1}] || p.C == lv.Cols-1
	return (up && left) || (up && right) || (down && left) || (down && right)
}

type state struct {
	player Pos
	boxes  []Pos
}

func sortedBoxes(bs []Pos) []Pos {
	out := append([]Pos(nil), bs...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].R != out[j].R {
			return out[i].R < out[j].R
		}
		return out[i].C < out[j].C
	})
	return out
}

func stateKey(rep Pos, boxes []Pos) string {
	sb := make([]byte, 0, 2+len(boxes)*2)
	sb = append(sb, byte(rep.R), byte(rep.C))
	for _, b := range boxes {
		sb = append(sb, byte(b.R), byte(b.C))
	}
	return string(sb)
}

func (lv *Level) solved(boxes []Pos) bool {
	for _, b := range boxes {
		if !lv.Goals[b] {
			return false
		}
	}
	return true
}

type parentInfo struct {
	parentKey string
	prevRep   Pos    // 父状态连通域代表元（重建走动路径的起点）
	prevBoxes []Pos  // 父状态箱子布局
	push      string // 推动字符（推动前玩家站在箱后 behind，推动后位于箱原位）
	behind    Pos    // 本次推动的箱后位置（走动路径终点）
}

type solution struct {
	Pushes   int
	Moves    int
	Sequence string
	States   int
}

// solvePushOptimal 用 Dijkstra 求推动最少解（推动数为首要代价，步数为次要代价）。
// 每次转换代价 = 走到箱后的最短步数 + 1 次推动；因此最优解的推动数全局最少，
// 同推动数下步数最少，且父链与真实动作序列严格一致。
func (lv *Level) solvePushOptimal() (solution, error) {
	boxSet := map[Pos]bool{}
	for _, b := range lv.Boxes {
		boxSet[b] = true
	}
	reach0 := lv.floodFill(lv.Player, boxSet)
	rep0 := minPos(reach0)
	key0 := stateKey(rep0, lv.Boxes)

	type cost struct{ pushes, moves int }
	type queueItem struct {
		key    string
		player Pos
		boxes  []Pos
		cost   cost
		idx    int
	}
	bestCost := map[string]cost{key0: {0, 0}}
	parents := map[string]parentInfo{}
	var pq []*queueItem
	less := func(a, b cost) bool {
		if a.pushes != b.pushes {
			return a.pushes < b.pushes
		}
		return a.moves < b.moves
	}
	pop := func() *queueItem {
		// 小规模关卡，线性取最小即可
		mi := 0
		for i := 1; i < len(pq); i++ {
			if less(pq[i].cost, pq[mi].cost) {
				mi = i
			}
		}
		it := pq[mi]
		pq = append(pq[:mi], pq[mi+1:]...)
		return it
	}

	first := &queueItem{key: key0, player: lv.Player, boxes: append([]Pos(nil), lv.Boxes...), cost: cost{0, 0}}
	pq = append(pq, first)
	settled := map[string]bool{}

	var terminalKey string
	var terminalCost cost

	for len(pq) > 0 {
		item := pop()
		if settled[item.key] {
			continue
		}
		settled[item.key] = true
		if lv.solved(item.boxes) {
			terminalKey = item.key
			terminalCost = item.cost
			break
		}
		bs := map[Pos]bool{}
		for _, b := range item.boxes {
			bs[b] = true
		}
		reach := lv.floodFill(item.player, bs)
		for bi, b := range item.boxes {
			for _, dir := range dirs {
				behind := Pos{b.R - dir.d[0], b.C - dir.d[1]}
				beyond := Pos{b.R + dir.d[0], b.C + dir.d[1]}
				walkDist, ok := reach[behind]
				if !ok || !lv.free(beyond, bs) {
					continue
				}
				if lv.isCorner(beyond) {
					continue // 角落死锁剪枝（非目标角落，可靠）
				}
				nb := append([]Pos(nil), item.boxes...)
				nb[bi] = beyond
				nb = sortedBoxes(nb)
				nbs := map[Pos]bool{}
				for _, x := range nb {
					nbs[x] = true
				}
				nreach := lv.floodFill(b, nbs)
				rep := minPos(nreach)
				nk := stateKey(rep, nb)
				if settled[nk] {
					continue
				}
				nc := cost{item.cost.pushes + 1, item.cost.moves + walkDist + 1}
				if old, ok := bestCost[nk]; ok && !less(nc, old) {
					continue
				}
				bestCost[nk] = nc
				parents[nk] = parentInfo{
					parentKey: item.key,
					prevRep:   minPos(reach),
					prevBoxes: append([]Pos(nil), item.boxes...),
					push:      dir.u,
					behind:    behind,
				}
				pq = append(pq, &queueItem{key: nk, player: b, boxes: nb, cost: nc})
			}
		}
	}
	if terminalKey == "" {
		return solution{}, fmt.Errorf("无解: %s", lv.Name)
	}
	// 回溯转换链，再对每个转换用最短路 BFS 重建真实走动序列
	type transition struct {
		prevBoxes []Pos
		from      Pos
		behind    Pos
		push      string
	}
	var chain []transition
	cur := terminalKey
	for cur != key0 {
		pi := parents[cur]
		chain = append(chain, transition{pi.prevBoxes, pi.prevRep, pi.behind, pi.push})
		cur = pi.parentKey
	}
	for i, j := 0, len(chain)-1; i < j; i, j = i+1, j-1 {
		chain[i], chain[j] = chain[j], chain[i]
	}
	var sb strings.Builder
	player := lv.Player
	totalMoves := 0
	for _, tr := range chain {
		bs := map[Pos]bool{}
		for _, b := range tr.prevBoxes {
			bs[b] = true
		}
		walk, n := lv.shortestWalk(player, tr.behind, bs)
		sb.WriteString(walk)
		sb.WriteString(tr.push)
		totalMoves += n + 1 // 走动 n 步 + 推动 1 步
		var d [2]int
		for _, dir := range dirs {
			if dir.u == tr.push {
				d = dir.d
			}
		}
		player = Pos{tr.behind.R + d[0], tr.behind.C + d[1]}
	}
	if totalMoves != terminalCost.moves {
		return solution{}, fmt.Errorf("%s 重建步数 %d 与搜索步数 %d 不一致", lv.Name, totalMoves, terminalCost.moves)
	}
	return solution{
		Pushes:   terminalCost.pushes,
		Moves:    terminalCost.moves,
		Sequence: sb.String(),
		States:   len(bestCost),
	}, nil
}

// shortestWalk 在给定箱子布局下返回 from→to 的最短走动串与步数。
func (lv *Level) shortestWalk(from, to Pos, boxes map[Pos]bool) (string, int) {
	if from == to {
		return "", 0
	}
	prevPos := map[Pos]Pos{}
	prevDir := map[Pos]string{}
	seen := map[Pos]bool{from: true}
	queue := []Pos{from}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur == to {
			break
		}
		for _, dir := range dirs {
			np := Pos{cur.R + dir.d[0], cur.C + dir.d[1]}
			if !lv.free(np, boxes) || seen[np] {
				continue
			}
			seen[np] = true
			prevPos[np] = cur
			prevDir[np] = dir.mv
			queue = append(queue, np)
		}
	}
	if !seen[to] {
		panic(fmt.Sprintf("%s: %v 不可达 %v", lv.Name, from, to))
	}
	var path []string
	cur := to
	for cur != from {
		path = append(path, prevDir[cur])
		cur = prevPos[cur]
	}
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return strings.Join(path, ""), len(path)
}

func minPos(m map[Pos]int) Pos {
	first := true
	var best Pos
	for p := range m {
		if first || p.R < best.R || (p.R == best.R && p.C < best.C) {
			best = p
			first = false
		}
	}
	return best
}

// manhattanLowerBound 用 3! 枚举求箱-目标最优指派下的曼哈顿距离总和（推动下界 D）。
func (lv *Level) manhattanLowerBound() int {
	n := len(lv.Boxes)
	goals := append([]Pos(nil), mapKeys(lv.Goals)...)
	perm := make([]int, n)
	for i := range perm {
		perm[i] = i
	}
	best := -1
	var perms [][]int
	genPerms(n, []int{}, map[int]bool{}, &perms)
	for _, p := range perms {
		sum := 0
		for i, gi := range p {
			sum += abs(lv.Boxes[i].R-goals[gi].R) + abs(lv.Boxes[i].C-goals[gi].C)
		}
		if best < 0 || sum < best {
			best = sum
		}
	}
	return best
}

func genPerms(n int, cur []int, used map[int]bool, out *[][]int) {
	if len(cur) == n {
		*out = append(*out, append([]int(nil), cur...))
		return
	}
	for i := 0; i < n; i++ {
		if used[i] {
			continue
		}
		used[i] = true
		genPerms(n, append(cur, i), used, out)
		delete(used, i)
	}
}

func mapKeys(m map[Pos]bool) []Pos {
	out := make([]Pos, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].R != out[j].R {
			return out[i].R < out[j].R
		}
		return out[i].C < out[j].C
	})
	return out
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// verify 独立复现完整序列，检查合法性与终局，并统计回身次数。
func (lv *Level) verify(seq string) (pushes, moves, reversals int, err error) {
	player := lv.Player
	boxes := map[Pos]bool{}
	boxList := append([]Pos(nil), lv.Boxes...)
	for _, b := range boxList {
		boxes[b] = true
	}
	dirOf := map[byte][2]int{'u': {-1, 0}, 'd': {1, 0}, 'l': {0, -1}, 'r': {0, 1}}
	opp := map[byte]byte{'u': 'd', 'd': 'u', 'l': 'r', 'r': 'l'}
	var prev byte
	for i := 0; i < len(seq); i++ {
		ch := seq[i]
		isPush := ch >= 'A' && ch <= 'Z'
		low := ch
		if isPush {
			low = ch + 32
		}
		d := dirOf[low]
		np := Pos{player.R + d[0], player.C + d[1]}
		if np.R < 0 || np.C < 0 || np.R >= lv.Rows || np.C >= lv.Cols || lv.Wall[np] {
			return 0, 0, 0, fmt.Errorf("第 %d 步撞墙: %c", i, ch)
		}
		if boxes[np] {
			if !isPush {
				return 0, 0, 0, fmt.Errorf("第 %d 步走入箱子却非推动: %c", i, ch)
			}
			bp := Pos{np.R + d[0], np.C + d[1]}
			if bp.R < 0 || bp.C < 0 || bp.R >= lv.Rows || bp.C >= lv.Cols || lv.Wall[bp] || boxes[bp] {
				return 0, 0, 0, fmt.Errorf("第 %d 步推箱受阻: %c", i, ch)
			}
			delete(boxes, np)
			boxes[bp] = true
			pushes++
		} else if isPush {
			return 0, 0, 0, fmt.Errorf("第 %d 步标记推动但前方无箱: %c", i, ch)
		}
		if prev != 0 && opp[prev] == low {
			reversals++
		}
		prev = low
		player = np
		moves++
	}
	for b := range boxes {
		if !lv.Goals[b] {
			return 0, 0, 0, fmt.Errorf("终局有箱不在目标上: %v", b)
		}
	}
	return pushes, moves, reversals, nil
}

type levelResult struct {
	Name       string `json:"name"`
	Width      int    `json:"width_cells"`
	Map        string `json:"map"`
	LowerBound int    `json:"manhattan_lower_bound_D"`
	PushOptimal struct {
		Pushes    int    `json:"pushes"`
		Moves     int    `json:"moves"`
		Reversals int    `json:"adjacent_step_reversals"`
		States    int    `json:"states_explored"`
		Sequence  string `json:"move_sequence"`
	} `json:"push_optimal"`
	Metrics    seqMetrics `json:"metrics"`
	RepoSolver struct {
		Pushes int `json:"pushes_reported"`
		Moves  int `json:"moves_reported"`
	} `json:"repo_move_bfs_solver"`
	Verified bool `json:"sequence_independently_verified"`
}

// seqMetrics 用多个口径刻画“回身/绕行”。单一的“相邻反向步”会漏掉
// 宽 2 那种 u…d、l…r 的长绕行（绕行中方向不相邻反转），故同时给出：
//   - WalkSteps：纯走动步数 = 总步数 − 推动数，绕行越多此值越大；
//   - MovesPerPush：每推动平均步数，即绕行倍率；
//   - WalkReversals：相邻反向步（狭义回身）；
//   - PushTurns：相邻两次推动的方向切换；
//   - 纵/横向推动次数。
type seqMetrics struct {
	WalkSteps        float64 `json:"walk_steps"`
	MovesPerPush     float64 `json:"moves_per_push"`
	WalkReversals    int     `json:"adjacent_step_reversals"`
	PushTurns        int     `json:"push_direction_turns"`
	VerticalPushes   int     `json:"vertical_pushes"`
	HorizontalPushes int     `json:"horizontal_pushes"`
}

// analyzeSequence 从完整动作串提取回身与绕行指标。
func analyzeSequence(seq string, pushes, moves int) seqMetrics {
	var m seqMetrics
	opp := map[byte]byte{'u': 'd', 'd': 'u', 'l': 'r', 'r': 'l'}
	axisV := map[byte]bool{'u': true, 'd': true}
	var pushDirs []byte
	var prevStep byte
	for i := 0; i < len(seq); i++ {
		ch := seq[i]
		isPush := ch >= 'A' && ch <= 'Z'
		low := ch
		if isPush {
			low = ch + 32
			pushDirs = append(pushDirs, low)
			if axisV[low] {
				m.VerticalPushes++
			} else {
				m.HorizontalPushes++
			}
		}
		// 狭义回身：本步与上一步互为反方向
		if prevStep != 0 && opp[prevStep] == low {
			m.WalkReversals++
		}
		prevStep = low
	}
	for i := 1; i < len(pushDirs); i++ {
		if pushDirs[i] != pushDirs[i-1] {
			m.PushTurns++
		}
	}
	m.WalkSteps = float64(moves - pushes)
	if pushes > 0 {
		m.MovesPerPush = float64(moves) / float64(pushes)
	}
	return m
}

// 四档宽度（1/2/3/4 格）、三箱的可解关卡族。
//
// 关键几何事实：宽度 2 的矩形通道里不存在纵向推动——玩家无法站到箱子的墙外侧，
// 只能横向推箱，第二条行仅供玩家绕行。因此宽 2/3/4 采用“纯横向几何恒定族”：
// 箱子（锚行 c3,c5,c7）与目标（同锚行 c9,c11,c13）在三档中坐标逐格相同，
// 曼哈顿下界 D 恒为 18；仅在锚行下方增减空行来改变通道宽度，把宽度隔离为唯一变量。
// 所有布局均经 solvePushOptimal 实测可解。
//
//	宽 1：单格主线 + 天井/目标井的极端特例（矩形宽 1 无法错箱，需专用结构）。
//	宽 2：锚行 + 1 条绕行行；宽 3/4：锚行 + 2/3 条绕行行。
func levels() []*Level {
	w1 := `# #       # #
#           #
#   $$$ @   #
#           #
#   #.#.#.# #
#############`
	w2 := `################
#@ $ $ $ . . . #
#              #
################`
	w3 := `################
#@ $ $ $ . . . #
#              #
#              #
################`
	w4 := `################
#@ $ $ $ . . . #
#              #
#              #
#              #
################`
	return []*Level{
		parseLevel("width-1", 1, w1),
		parseLevel("width-2", 2, w2),
		parseLevel("width-3", 3, w3),
		parseLevel("width-4", 4, w4),
	}
}

func main() {
	if os.Getenv("DBG") == "1" {
		runDebug()
		return
	}
	outDir := "experiment"
	if len(os.Args) > 1 {
		outDir = os.Args[1]
	}
	levelDir := filepath.Join(outDir, "levels")
	if err := os.MkdirAll(levelDir, 0o755); err != nil {
		panic(err)
	}
	var results []levelResult
	for _, lv := range levels() {
		if err := os.WriteFile(filepath.Join(levelDir, lv.Name+".txt"), []byte(lv.Text+"\n"), 0o644); err != nil {
			panic(err)
		}
		sol, err := lv.solvePushOptimal()
		if err != nil {
			fmt.Println("求解失败:", err)
			os.Exit(1)
		}
		p, m, rev, verr := lv.verify(sol.Sequence)
		if verr != nil || p != sol.Pushes || m != sol.Moves {
			panic(fmt.Sprintf("校验失败 %s: %v p=%d m=%d", lv.Name, verr, p, m))
		}
		metrics := analyzeSequence(sol.Sequence, sol.Pushes, sol.Moves)
		// 仓库自带求解器（按玩家步数 BFS）做交叉对照
		repoLv, perr := api.Parse(lv.Text)
		if perr != nil {
			panic(perr)
		}
		repoRes, rerr := api.Solve(repoLv, api.DefaultOptions())
		if rerr != nil {
			panic(rerr)
		}
		r := levelResult{Name: lv.Name, Width: lv.Width, Map: lv.Text, LowerBound: lv.manhattanLowerBound(), Verified: true}
		r.PushOptimal.Pushes = sol.Pushes
		r.PushOptimal.Moves = sol.Moves
		r.PushOptimal.Reversals = rev
		r.PushOptimal.States = sol.States
		r.PushOptimal.Sequence = sol.Sequence
		r.Metrics = metrics
		r.RepoSolver.Pushes = repoRes.Pushes
		r.RepoSolver.Moves = repoRes.Moves
		results = append(results, r)
	}
	data, _ := json.MarshalIndent(results, "", "  ")
	if err := os.WriteFile(filepath.Join(outDir, "results.json"), append(data, '\n'), 0o644); err != nil {
		panic(err)
	}
	for _, r := range results {
		fmt.Printf("%s 宽=%d D=%d 推动=%d 步数=%d 纯走动=%.0f 步/推=%.2f 相邻回身=%d 推动换向=%d 纵推=%d 横推=%d 状态=%d 仓库求解器(推动=%d 步数=%d)\n",
			r.Name, r.Width, r.LowerBound, r.PushOptimal.Pushes, r.PushOptimal.Moves,
			r.Metrics.WalkSteps, r.Metrics.MovesPerPush,
			r.PushOptimal.Reversals, r.Metrics.PushTurns, r.Metrics.VerticalPushes,
			r.Metrics.HorizontalPushes, r.PushOptimal.States,
			r.RepoSolver.Pushes, r.RepoSolver.Moves)
	}
}
