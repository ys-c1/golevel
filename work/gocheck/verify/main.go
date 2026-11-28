// 第三重验证：用仓库自带 search.Solve 核对
//   可解(S,G)  ⇔  G 属于 S 的推动可达集
// 小网格全量核对，g3 固定种子抽样。
package main

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golevel/api"
	
)

type board struct {
	rows, cols int
	wall       map[api.Pos]bool
	floor      []api.Pos
	p0         api.Pos
}

func parse(path string) (board, int) {
	b, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	rows, cols := len(lines), 0
	for _, ln := range lines {
		if len(ln) > cols {
			cols = len(ln)
		}
	}
	bd := board{rows: rows, cols: cols, wall: map[api.Pos]bool{}}
	k := 0
	for r, ln := range lines {
		for c, ch := range ln {
			p := api.Pos{R: r, C: c}
			switch ch {
			case '#':
				bd.wall[p] = true
			case '@', '+':
				bd.p0 = p
				bd.floor = append(bd.floor, p)
			case '$', '*':
				k++
				bd.floor = append(bd.floor, p)
			default:
				bd.floor = append(bd.floor, p)
			}
		}
	}
	sort.Slice(bd.floor, func(i, j int) bool {
		if bd.floor[i].R != bd.floor[j].R {
			return bd.floor[i].R < bd.floor[j].R
		}
		return bd.floor[i].C < bd.floor[j].C
	})
	return bd, k
}

func combos(cells []api.Pos, k int) [][]api.Pos {
	var out [][]api.Pos
	var rec func(start int, cur []api.Pos)
	rec = func(start int, cur []api.Pos) {
		if len(cur) == k {
			cp := make([]api.Pos, k)
			copy(cp, cur)
			out = append(out, cp)
			return
		}
		for i := start; i <= len(cells)-(k-len(cur)); i++ {
			rec(i+1, append(cur, cells[i]))
		}
	}
	rec(0, nil)
	return out
}

var dirs = [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

// 推动 BFS：返回从 S 可达的全部 k 元组合（全非墙格口径），用 map key 表示。
// 推动 BFS（组件感知）：状态 = (箱位组合, 玩家自由格连通分支)。
// 返回从 start 可达的全部 k 元组合 key（玩家分支取并集）。
func (bd board) reach(start []api.Pos) map[string]bool {
	key := func(boxes []api.Pos) string {
		cp := make([]api.Pos, len(boxes))
		copy(cp, boxes)
		sort.Slice(cp, func(i, j int) bool {
			if cp[i].R != cp[j].R {
				return cp[i].R < cp[j].R
			}
			return cp[i].C < cp[j].C
		})
		var sb strings.Builder
		for _, p := range cp {
			fmt.Fprintf(&sb, "%d,%d;", p.R, p.C)
		}
		return sb.String()
	}
	// 自由格连通分支标号
	components := func(boxset map[api.Pos]bool) map[api.Pos]int {
		label := map[api.Pos]int{}
		cur := 0
		for _, s := range bd.floor {
			if boxset[s] || label[s] != 0 {
				continue
			}
			cur++
			label[s] = cur
			q := []api.Pos{s}
			for len(q) > 0 {
				cell := q[0]
				q = q[1:]
				for _, d := range dirs {
					np := api.Pos{R: cell.R + d[0], C: cell.C + d[1]}
					if np.R < 0 || np.C < 0 || np.R >= bd.rows || np.C >= bd.cols {
						continue
					}
					if bd.wall[np] || boxset[np] || label[np] != 0 {
						continue
					}
					label[np] = cur
					q = append(q, np)
				}
			}
		}
		return label
	}
	type state struct {
		combo string
		comp  int
	}
	startBox := map[api.Pos]bool{}
	for _, b := range start {
		startBox[b] = true
	}
	startLab := components(startBox)
	first := state{combo: key(start), comp: startLab[bd.p0]}
	seen := map[state]bool{first: true}
	q := []state{first}
	combos := map[string][]api.Pos{key(start): start}
	reachedCombos := map[string]bool{key(start): true}
	for len(q) > 0 {
		cur := q[0]
		q = q[1:]
		boxes := combos[cur.combo]
		boxset := map[api.Pos]bool{}
		for _, b := range boxes {
			boxset[b] = true
		}
		label := components(boxset)
		for _, b := range boxes {
			for _, d := range dirs {
				stand := api.Pos{R: b.R - d[0], C: b.C - d[1]}
				ahead := api.Pos{R: b.R + d[0], C: b.C + d[1]}
				if stand.R < 0 || stand.C < 0 || stand.R >= bd.rows || stand.C >= bd.cols {
					continue
				}
				if ahead.R < 0 || ahead.C < 0 || ahead.R >= bd.rows || ahead.C >= bd.cols {
					continue
				}
				if bd.wall[ahead] || boxset[ahead] || label[stand] != cur.comp {
					continue
				}
				nxt := make([]api.Pos, 0, len(boxes))
				for _, x := range boxes {
					if x != b {
						nxt = append(nxt, x)
					}
				}
				nxt = append(nxt, ahead)
				nk := key(nxt)
				combos[nk] = nxt
				nxtBox := map[api.Pos]bool{}
				for _, x := range nxt {
					nxtBox[x] = true
				}
				nLab := components(nxtBox)
				ns := state{combo: nk, comp: nLab[b]} // 玩家落在原箱位 b
				if !seen[ns] {
					seen[ns] = true
					q = append(q, ns)
					reachedCombos[nk] = true
				}
			}
		}
	}
	return reachedCombos
}

func solve(bd board, boxes, goals []api.Pos) bool {
	goalset := map[api.Pos]bool{}
	for _, g := range goals {
		goalset[g] = true
	}
	lv := &api.Level{
		Rows: bd.rows, Cols: bd.cols,
		Walls:  bd.wall,
		Goals:  goalset,
		Player: bd.p0,
		Boxes:  append([]api.Pos(nil), boxes...),
	}
	_, err := api.Solve(lv, api.DefaultOptions())
	return err == nil
}

func main() {
	dir := os.Args[1]
	entries, _ := os.ReadDir(dir)
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	rng := rand.New(rand.NewSource(20261129))
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".txt") {
			continue
		}
		bd, k := parse(filepath.Join(dir, e.Name()))
		var valid []api.Pos
		for _, p := range bd.floor {
			if p != bd.p0 {
				valid = append(valid, p)
			}
		}
		starts := combos(valid, k)     // U
		allGoals := combos(bd.floor, k) // 目标可取任意非墙格（含 p0）
		type pair struct{ s, g int }
		var pairs []pair
		full := len(starts) * len(allGoals)
		if full <= 400000 {
			for s := range starts {
				for g := range allGoals {
					pairs = append(pairs, pair{s, g})
				}
			}
		} else {
			for len(pairs) < 6000 {
				pairs = append(pairs, pair{rng.Intn(len(starts)), rng.Intn(len(allGoals))})
			}
		}
		bad := 0
		// 预计算每个 S 的可达集
		reachCache := make([]map[string]bool, len(starts))
		for s := range starts {
			reachCache[s] = bd.reach(starts[s])
		}
		keyOf := func(boxes []api.Pos) string {
			cp := append([]api.Pos(nil), boxes...)
			sort.Slice(cp, func(i, j int) bool {
				if cp[i].R != cp[j].R {
					return cp[i].R < cp[j].R
				}
				return cp[i].C < cp[j].C
			})
			var sb strings.Builder
			for _, p := range cp {
				fmt.Fprintf(&sb, "%d,%d;", p.R, p.C)
			}
			return sb.String()
		}
		for _, pr := range pairs {
			got := solve(bd, starts[pr.s], allGoals[pr.g])
			want := reachCache[pr.s][keyOf(allGoals[pr.g])]
			if got != want {
				bad++
				if bad <= 5 {
					fmt.Printf("  MISMATCH %s s=%v g=%v solver=%v reach=%v\n",
						e.Name(), starts[pr.s], allGoals[pr.g], got, want)
				}
			}
		}
		fmt.Printf("%s: checked=%d (of %d possible) mismatches=%d\n",
			e.Name(), len(pairs), full, bad)
		if bad != 0 {
			os.Exit(1)
		}
	}
	fmt.Println("ALL CHECKS PASSED")
}
