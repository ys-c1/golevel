// Command cornerprobe 是角落判据误报/漏报的实验探针。
//
// 它不使用 internal/deadlock 的判定来求可达性，而是先构建关卡的精确状态图
// （玩家位置 × 箱子集合，逐格移动），再在反向图上做多源 BFS，精确算出
// 每个可达状态“继续走能否到达解”。随后把两种角落判据当作过滤器检验：
//
//   - wallonly: 只看相邻两面是否为墙（不看目标），即任务描述的“只看墙不看箱子”，
//     等价于 internal/deadlock.Corner 去掉目标豁免。
//   - current:  现行 internal/deadlock.Corner（含目标豁免）。
//
// 统计口径（每个可达状态逐一判定）：
//
//	判据触发  = 该状态有箱子落在判据认为的死锁格。
//	状态误报  = 判据触发 且 该状态仍可解到目标。
//	状态漏报  = 判据未触发 且 该状态不可解（非终局）。
//	关卡误报  = 该关在初始状态可解，但初始状态被判据过滤（求解器会直接失败）。
//	到达误报  = 存在可解状态被判据触发，求解器一旦走到该状态即剪枝（包含初始）。
//
// 用法：
//
//	go run ./analysis/cornerprobe -out artifacts/corner-stats
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"golevel/api"
	"golevel/internal/deadlock"
	"golevel/internal/model"
)

// ---------------------------------------------------------------------------
// 精确状态图
// ---------------------------------------------------------------------------

type state struct {
	pl    [2]int
	boxes string // 箱子坐标按行优先排序后编码
}

type graph struct {
	lv       *model.Level
	start    int
	states   []state
	index    map[string]int
	adj      [][]int // 逐格移动后继
	solved   []bool
	canSolve []bool
}

func boxKey(boxes [][2]int) string {
	sorted := make([][2]int, len(boxes))
	copy(sorted, boxes)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i][0] != sorted[j][0] {
			return sorted[i][0] < sorted[j][0]
		}
		return sorted[i][1] < sorted[j][1]
	})
	b := make([]byte, 0, len(sorted)*2)
	for _, x := range sorted {
		b = append(b, byte(x[0]), byte(x[1]))
	}
	return string(b)
}

func keyOf(pl [2]int, boxes string) string {
	return string([]byte{byte(pl[0]), byte(pl[1])}) + boxes
}

func walkable(lv *model.Level, r, c int) bool {
	if r < 0 || c < 0 || r >= lv.Rows || c >= lv.Cols {
		return false
	}
	return !lv.Walls[model.Pos{R: r, C: c}]
}

func (g *graph) add(s state) (int, bool) {
	k := keyOf(s.pl, s.boxes)
	if i, ok := g.index[k]; ok {
		return i, false
	}
	i := len(g.states)
	g.index[k] = i
	g.states = append(g.states, s)
	g.adj = append(g.adj, nil)
	g.solved = append(g.solved, false)
	return i, true
}

func (g *graph) build(lv *model.Level) {
	g.lv = lv
	g.index = map[string]int{}
	boxes := make([][2]int, len(lv.Boxes))
	for i, b := range lv.Boxes {
		boxes[i] = [2]int{b.R, b.C}
	}
	startState := state{pl: [2]int{lv.Player.R, lv.Player.C}, boxes: boxKey(boxes)}
	g.start, _ = g.add(startState)
	queue := []int{g.start}
	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	for qi := 0; qi < len(queue); qi++ {
		cur := queue[qi]
		s := g.states[cur]
		all := true
		for i := 0; i+1 < len(s.boxes); i += 2 {
			if !lv.Goals[model.Pos{R: int(s.boxes[i]), C: int(s.boxes[i+1])}] {
				all = false
				break
			}
		}
		g.solved[cur] = all
		for _, d := range dirs {
			nr, nc := s.pl[0]+d[0], s.pl[1]+d[1]
			if !walkable(lv, nr, nc) {
				continue
			}
			bs := boxesFromKey(s.boxes)
			idx := -1
			for i, b := range bs {
				if b[0] == nr && b[1] == nc {
					idx = i
					break
				}
			}
			if idx >= 0 {
				br, bc := nr+d[0], nc+d[1]
				if !walkable(lv, br, bc) {
					continue
				}
				occupied := false
				for _, b := range bs {
					if b[0] == br && b[1] == bc {
						occupied = true
						break
					}
				}
				if occupied {
					continue
				}
				bs[idx] = [2]int{br, bc}
			}
			ns := state{pl: [2]int{nr, nc}, boxes: boxKey(bs)}
			ni, fresh := g.add(ns)
			g.adj[cur] = append(g.adj[cur], ni)
			if fresh {
				queue = append(queue, ni)
			}
		}
	}
	// 反向图多源 BFS：所有解状态可解，能回到解状态的可解。
	rev := make([][]int, len(g.states))
	for v, ws := range g.adj {
		for _, w := range ws {
			rev[w] = append(rev[w], v)
		}
	}
	g.canSolve = make([]bool, len(g.states))
	var q []int
	for i, ok := range g.solved {
		if ok {
			g.canSolve[i] = true
			q = append(q, i)
		}
	}
	for len(q) > 0 {
		v := q[0]
		q = q[1:]
		for _, w := range rev[v] {
			if !g.canSolve[w] {
				g.canSolve[w] = true
				q = append(q, w)
			}
		}
	}
}

func boxesFromKey(k string) [][2]int {
	out := make([][2]int, 0, len(k)/2)
	for i := 0; i+1 < len(k); i += 2 {
		out = append(out, [2]int{int(k[i]), int(k[i+1])})
	}
	return out
}

// solvingUnder 只在 allowed 为真的状态上搜索，判断能否到解。
// 与产品求解器一致：判据触发的状态既不扩张也不进入。
func (g *graph) solvingUnder(allowed func(int) bool) bool {
	if !allowed(g.start) {
		return false
	}
	seen := make([]bool, len(g.states))
	seen[g.start] = true
	q := []int{g.start}
	for len(q) > 0 {
		v := q[0]
		q = q[1:]
		if g.solved[v] {
			return true
		}
		for _, w := range g.adj[v] {
			if !seen[w] && allowed(w) {
				seen[w] = true
				q = append(q, w)
			}
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// 判据
// ---------------------------------------------------------------------------

// wallOnlyCorner 只看相邻两面是否为墙（含出界），不看目标。
func wallOnlyCorner(lv *model.Level, p model.Pos) bool {
	up := lv.Walls[model.Pos{R: p.R - 1, C: p.C}] || p.R == 0
	down := lv.Walls[model.Pos{R: p.R + 1, C: p.C}] || p.R == lv.Rows-1
	left := lv.Walls[model.Pos{R: p.R, C: p.C - 1}] || p.C == 0
	right := lv.Walls[model.Pos{R: p.R, C: p.C + 1}] || p.C == lv.Cols-1
	return (up && left) || (up && right) || (down && left) || (down && right)
}

type boxPred func(*model.Level, model.Pos) bool

func hitBoxes(lv *model.Level, boxes [][2]int, f boxPred) []model.Pos {
	var out []model.Pos
	for _, b := range boxes {
		p := model.Pos{R: b[0], C: b[1]}
		if f(lv, p) {
			out = append(out, p)
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// 统计
// ---------------------------------------------------------------------------

type pos struct {
	R int `json:"r"`
	C int `json:"c"`
}

type levelStat struct {
	Name              string `json:"name"`
	Group             string `json:"group"`
	Text              string `json:"text"`
	Boxes             int    `json:"boxes"`
	States            int    `json:"reachable_states"`
	SolvingStates     int    `json:"solvable_reachable_states"`
	CornerGoalCells   int    `json:"corner_cells_that_are_goals"`
	StaticCorners     int    `json:"static_corner_cells"`
	StaticGoalCorners int    `json:"static_corner_goal_cells"`

	WallHit    int `json:"wallonly_hit_states"`
	WallFP     int `json:"wallonly_fp_states"`
	CurrentHit int `json:"current_hit_states"`
	CurrentFP  int `json:"current_fp_states"`
	Missed     int `json:"missed_states_both"`

	StartSolvable        bool `json:"start_solvable"`
	StartWallFiltered    bool `json:"start_wallonly_filtered"`
	StartCurrentFiltered bool `json:"start_current_filtered"`
	WallLevelFP          bool `json:"wallonly_level_fp"`
	CurrentLevelFP       bool `json:"current_level_fp"`
	WallPrunedLost       bool `json:"wallonly_pruned_solver_fails"`
	CurrentPrunedLost    bool `json:"current_pruned_solver_fails"`
	// 初始状态是否即被误杀（仅初始口径）。
	WallStartFalseReject    bool `json:"wallonly_start_false_reject"`
	CurrentStartFalseReject bool `json:"current_start_false_reject"`

	WallFPBoxes     []pos `json:"wallonly_fp_boxes"`
	WallFPStates    int   `json:"wallonly_fp_state_count"`
	CurrentFPBoxes  []pos `json:"current_fp_boxes"`
	CurrentFPStates int   `json:"current_fp_state_count"`
	// 每个箱子所在格子的可达状态数/可解状态数，键为 "r,c"。
	Cells map[string][2]int `json:"cells_states_solvable"`
}

func analyze(group, name, text string) (*levelStat, error) {
	lv, err := api.Parse(text)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	g := &graph{}
	g.build(lv)
	st := &levelStat{Group: group, Name: name, Text: text, Boxes: len(lv.Boxes), States: len(g.states)}

	// 静态角落格与其中是目标的数量（用于“误报只在角上恰有目标”的论证）。
	for r := 0; r < lv.Rows; r++ {
		for c := 0; c < lv.Cols; c++ {
			p := model.Pos{R: r, C: c}
			if lv.Walls[p] {
				continue
			}
			if wallOnlyCorner(lv, p) {
				st.StaticCorners++
				if lv.Goals[p] {
					st.StaticGoalCorners++
				}
			}
		}
	}

	seenWall := map[[2]int]bool{}
	seenCur := map[[2]int]bool{}
	st.Cells = map[string][2]int{}
	for i, s := range g.states {
		boxes := boxesFromKey(s.boxes)
		if g.canSolve[i] {
			st.SolvingStates++
		}
		for _, b := range boxes {
			k := fmt.Sprintf("%d,%d", b[0], b[1])
			v := st.Cells[k]
			v[0]++
			if g.canSolve[i] {
				v[1]++
			}
			st.Cells[k] = v
		}
		wallHits := hitBoxes(lv, boxes, wallOnlyCorner)
		if len(wallHits) > 0 {
			st.WallHit++
			if g.canSolve[i] {
				st.WallFP++
				st.WallFPStates++
				for _, p := range wallHits {
					if !seenWall[[2]int{p.R, p.C}] {
						seenWall[[2]int{p.R, p.C}] = true
						st.WallFPBoxes = append(st.WallFPBoxes, pos{p.R, p.C})
					}
				}
			}
		}
		curHits := hitBoxes(lv, boxes, deadlock.Corner)
		if len(curHits) > 0 {
			st.CurrentHit++
			if g.canSolve[i] {
				st.CurrentFP++
				st.CurrentFPStates++
				for _, p := range curHits {
					if !seenCur[[2]int{p.R, p.C}] {
						seenCur[[2]int{p.R, p.C}] = true
						st.CurrentFPBoxes = append(st.CurrentFPBoxes, pos{p.R, p.C})
					}
				}
			}
		}
		// 漏报：两种判据都未触发，而该状态不可解且非终局。
		if len(wallHits) == 0 && len(curHits) == 0 && !g.canSolve[i] && !g.solved[i] {
			st.Missed++
		}
	}
	st.StartSolvable = g.canSolve[g.start]
	startBoxes := boxesFromKey(g.states[g.start].boxes)
	st.StartWallFiltered = len(hitBoxes(lv, startBoxes, wallOnlyCorner)) > 0
	st.StartCurrentFiltered = len(hitBoxes(lv, startBoxes, deadlock.Corner)) > 0
	st.WallLevelFP = st.StartSolvable && st.StartWallFiltered
	st.CurrentLevelFP = st.StartSolvable && st.StartCurrentFiltered
	st.WallStartFalseReject = st.WallLevelFP
	st.CurrentStartFalseReject = st.CurrentLevelFP

	// 更精确的关卡口径：用判据剪枝后，求解器是否仍能解出。
	// 剪枝求解 = 只在“判据不触发”的状态上做 BFS。
	st.WallPrunedLost = st.StartSolvable && !g.solvingUnder(func(i int) bool {
		return len(hitBoxes(lv, boxesFromKey(g.states[i].boxes), wallOnlyCorner)) == 0
	})
	st.CurrentPrunedLost = st.StartSolvable && !g.solvingUnder(func(i int) bool {
		return len(hitBoxes(lv, boxesFromKey(g.states[i].boxes), deadlock.Corner)) == 0
	})

	// 交叉校验：探针的可解判定必须与产品求解器一致。
	if _, err := api.Solve(lv, api.DefaultOptions()); (err == nil) != st.StartSolvable {
		return nil, fmt.Errorf("%s: 探针可解=%v 与 api.Solve 不一致（err=%v）", name, st.StartSolvable, err)
	}
	return st, nil
}

// ---------------------------------------------------------------------------
// 角落格级统计：每个静态角落格，单独看“箱子在该格且仍可解”的状态数
// ---------------------------------------------------------------------------

type cornerCellStat struct {
	Group                 string `json:"group"`
	Level                 string `json:"level"`
	R                     int    `json:"r"`
	C                     int    `json:"c"`
	IsGoal                bool   `json:"is_goal"`
	Boxes                 int    `json:"boxes"`
	StatesWithBoxAtCell   int    `json:"states_with_box_at_cell"`
	SolvableWithBoxAtCell int    `json:"solvable_states_with_box_at_cell"`
	// 该状态中角落格数量（v1 就是该格自身的角落数，等于 1）
	CornerCellsOccupied int `json:"corner_cells_occupied"`
}

func analyzeCornerCells(group, name, text string) ([]cornerCellStat, error) {
	lv, err := api.Parse(text)
	if err != nil {
		return nil, err
	}
	g := &graph{}
	g.build(lv)
	var out []cornerCellStat
	for r := 0; r < lv.Rows; r++ {
		for c := 0; c < lv.Cols; c++ {
			p := model.Pos{R: r, C: c}
			if lv.Walls[p] || !wallOnlyCorner(lv, p) {
				continue
			}
			cs := cornerCellStat{Group: group, Level: name, R: r, C: c, IsGoal: lv.Goals[p], Boxes: len(lv.Boxes)}
			for i, s := range g.states {
				boxes := boxesFromKey(s.boxes)
				at := false
				corner := 0
				for _, b := range boxes {
					if b[0] == r && b[1] == c {
						at = true
					}
					bp := model.Pos{R: b[0], C: b[1]}
					if wallOnlyCorner(lv, bp) {
						corner++
					}
				}
				if !at {
					continue
				}
				cs.StatesWithBoxAtCell++
				if g.canSolve[i] {
					cs.SolvableWithBoxAtCell++
				}
				cs.CornerCellsOccupied = corner
			}
			if cs.StatesWithBoxAtCell > 0 {
				out = append(out, cs)
			}
		}
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// 汇总
// ---------------------------------------------------------------------------

type levelBoxes struct {
	Level string `json:"level"`
	Boxes []pos  `json:"boxes"`
}

type groupSummary struct {
	Group              string       `json:"group"`
	Levels             int          `json:"levels"`
	LevelsSolvable     int          `json:"levels_solvable"`
	States             int          `json:"states_all_levels"`
	SolvingStates      int          `json:"states_on_solvable_levels"`
	WallHit            int          `json:"wallonly_hit_states"`
	WallFP             int          `json:"wallonly_fp_states"`
	WallFPRate         float64      `json:"wallonly_fp_rate_percent_states"`
	CurrentHit         int          `json:"current_hit_states"`
	CurrentFP          int          `json:"current_fp_states"`
	CurrentFPRate      float64      `json:"current_fp_rate_percent_states"`
	Missed             int          `json:"missed_states"`
	LevelWallFP        int          `json:"wallonly_level_fp"`
	LevelWallFPRate    float64      `json:"wallonly_fp_rate_percent_levels"`
	LevelCurrentFP     int          `json:"current_level_fp"`
	LevelCurrentFPRate float64      `json:"current_fp_rate_percent_levels"`
	StartRejectWall    int          `json:"wallonly_start_reject_levels"`
	StartRejectCurrent int          `json:"current_start_reject_levels"`
	WallFPLevels       []string     `json:"wallonly_fp_levels"`
	CurrentFPLevels    []string     `json:"current_fp_levels"`
	WallRejectLevels   []string     `json:"wallonly_start_reject_level_names"`
	CurRejectLevels    []string     `json:"current_start_reject_level_names"`
	WallFPBoxes        []levelBoxes `json:"wallonly_fp_boxes"`
	CurrentFPBoxes     []levelBoxes `json:"current_fp_boxes"`
}

func summarize(group string, stats []*levelStat) groupSummary {
	s := groupSummary{
		Group: group, Levels: len(stats),
		WallFPLevels: []string{}, CurrentFPLevels: []string{},
		WallRejectLevels: []string{}, CurRejectLevels: []string{},
	}
	for _, st := range stats {
		s.States += st.States
		s.WallHit += st.WallHit
		s.WallFP += st.WallFP
		s.CurrentHit += st.CurrentHit
		s.CurrentFP += st.CurrentFP
		s.Missed += st.Missed
		if st.StartSolvable {
			s.LevelsSolvable++
			s.SolvingStates += st.States
		}
		if st.WallPrunedLost {
			s.LevelWallFP++
			s.WallFPLevels = append(s.WallFPLevels, st.Name)
		}
		if st.CurrentPrunedLost {
			s.LevelCurrentFP++
			s.CurrentFPLevels = append(s.CurrentFPLevels, st.Name)
		}
		if st.StartSolvable && st.StartWallFiltered {
			s.StartRejectWall++
			s.WallRejectLevels = append(s.WallRejectLevels, st.Name)
		}
		if st.StartSolvable && st.StartCurrentFiltered {
			s.StartRejectCurrent++
			s.CurRejectLevels = append(s.CurRejectLevels, st.Name)
		}
		if len(st.WallFPBoxes) > 0 {
			s.WallFPBoxes = append(s.WallFPBoxes, levelBoxes{st.Name, st.WallFPBoxes})
		}
		if len(st.CurrentFPBoxes) > 0 {
			s.CurrentFPBoxes = append(s.CurrentFPBoxes, levelBoxes{st.Name, st.CurrentFPBoxes})
		}
	}
	if s.WallHit > 0 {
		s.WallFPRate = 100 * float64(s.WallFP) / float64(s.WallHit)
	}
	if s.CurrentHit > 0 {
		s.CurrentFPRate = 100 * float64(s.CurrentFP) / float64(s.CurrentHit)
	}
	if s.LevelsSolvable > 0 {
		s.LevelWallFPRate = 100 * float64(s.LevelWallFP) / float64(s.LevelsSolvable)
		s.LevelCurrentFPRate = 100 * float64(s.LevelCurrentFP) / float64(s.LevelsSolvable)
	}
	return s
}

func main() {
	out := flag.String("out", "artifacts/corner-stats", "输出目录")
	flag.Parse()
	if err := os.MkdirAll(*out, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "mkdir:", err)
		os.Exit(1)
	}
	var groups []groupSummary
	var details []*levelStat
	var cells []cornerCellStat
	for _, grp := range allGroups() {
		var stats []*levelStat
		for _, lv := range grp.levels {
			st, err := analyze(grp.name, lv.name, lv.text)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			cs, err := analyzeCornerCells(grp.name, lv.name, lv.text)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			cells = append(cells, cs...)
			stats = append(stats, st)
			details = append(details, st)
			fmt.Printf("%-26s states=%-5d wallHit=%-4d wallFP=%-4d curFP=%-3d missed=%d\n",
				lv.name, st.States, st.WallHit, st.WallFP, st.CurrentFP, st.Missed)
		}
		gs := summarize(grp.name, stats)
		groups = append(groups, gs)
		fmt.Printf("== %-14s levels=%d solvable=%d states=%d | wallFP=%d/%d=%.2f%% curFP=%d/%d=%.2f%% missed=%d\n",
			gs.Group, gs.Levels, gs.LevelsSolvable, gs.SolvingStates,
			gs.WallFP, gs.WallHit, gs.WallFPRate, gs.CurrentFP, gs.CurrentHit, gs.CurrentFPRate, gs.Missed)
	}
	writeJSON(filepath.Join(*out, "summary.json"), groups)
	writeJSON(filepath.Join(*out, "details.json"), details)
	writeJSON(filepath.Join(*out, "corner_cells.json"), cells)
}

func writeJSON(path string, v any) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "marshal:", err)
		os.Exit(1)
	}
	b = append(b, '\n')
	if err := os.WriteFile(path, b, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "write:", err)
		os.Exit(1)
	}
}
