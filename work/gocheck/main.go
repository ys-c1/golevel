// 独立交叉验证（组件感知状态版）：状态 = (箱位掩码, 玩家自由格连通分支)。
// 位掩码 + 显式状态图，与 Python 实现数据结构不同，仅用标准库。
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Group struct {
	Group              string   `json:"group"`
	K                  int      `json:"k"`
	Rows               int      `json:"rows"`
	Cols               int      `json:"cols"`
	N                  int      `json:"n_nonWallCells"`
	Fcells             int      `json:"validBoxCells"`
	PlayerStart        string   `json:"playerStart"`
	C                  int      `json:"combinations_C"`
	Symmetric          bool     `json:"mirrorSymmetric"`
	Stab               int      `json:"stabilizer_s"`
	FixedCombos        int      `json:"mirrorFixedCombinations_F"`
	Distinct           int      `json:"distinctSignatures_D"`
	DistinctUpToMirror int      `json:"distinctUpToMirror_Dm"`
	FixedSigs          int      `json:"mirrorFixedSignatures"`
	Equivariant        *bool    `json:"mirrorEquivariant"`
	SigMin             int      `json:"signatureSizeMin"`
	SigMax             int      `json:"signatureSizeMax"`
	SigMean            float64  `json:"signatureSizeMean"`
	GivenSigSize       int      `json:"givenLevelSignatureSize"`
	ClashClasses       int      `json:"clashClasses"`
	ClashPairs         int      `json:"clashPairs"`
	LevelsInClashes    int      `json:"levelsInClashes"`
	ConflictRatePairs  float64  `json:"conflictRatePairs"`
	ConflictRateLevels float64  `json:"conflictRateLevels"`
	StateCount         int      `json:"stateCount"`
}

var dirs = [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

type parsed struct {
	rows, cols int
	wall       map[uint64]bool
	floor      []uint64
	p0         uint64
	given      []uint64
}

func parseLevel(path string) parsed {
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
	p := parsed{rows: rows, cols: cols, wall: map[uint64]bool{}}
	for r, ln := range lines {
		for c, ch := range ln {
			id := uint64(r*cols + c)
			switch ch {
			case '#':
				p.wall[id] = true
			case '@', '+':
				p.p0 = id
				p.floor = append(p.floor, id)
			case '$', '*':
				p.given = append(p.given, id)
				p.floor = append(p.floor, id)
			default:
				p.floor = append(p.floor, id)
			}
		}
	}
	sort.Slice(p.floor, func(i, j int) bool { return p.floor[i] < p.floor[j] })
	sort.Slice(p.given, func(i, j int) bool { return p.given[i] < p.given[j] })
	return p
}

func allMasks(cells []uint64, k int) []uint64 {
	var out []uint64
	var rec func(start int, mask uint64, left int)
	rec = func(start int, mask uint64, left int) {
		if left == 0 {
			out = append(out, mask)
			return
		}
		for i := start; i <= len(cells)-left; i++ {
			rec(i+1, mask|(1<<cells[i]), left-1)
		}
	}
	rec(0, 0, k)
	return out
}

func (p parsed) rc(id uint64) (int, int) { return int(id) / p.cols, int(id) % p.cols }

// 自由格连通分支标号：label[id] = 分支号（箱位/墙为 0）。
func (p parsed) components(mask uint64) map[uint64]int {
	label := map[uint64]int{}
	cur := 0
	for _, start := range p.floor {
		if mask&(1<<start) != 0 || label[start] != 0 {
			continue
		}
		cur++
		label[start] = cur
		q := []uint64{start}
		for len(q) > 0 {
			cell := q[0]
			q = q[1:]
			r, c := p.rc(cell)
			for _, d := range dirs {
				nr, nc := r+d[0], c+d[1]
				if nr < 0 || nc < 0 || nr >= p.rows || nc >= p.cols {
					continue
				}
				n := uint64(nr*p.cols + nc)
				if p.wall[n] || mask&(1<<n) != 0 || label[n] != 0 {
					continue
				}
				label[n] = cur
				q = append(q, n)
			}
		}
	}
	return label
}

func analyze(path string) Group {
	p := parseLevel(path)
	k := len(p.given)
	name := strings.TrimSuffix(filepath.Base(path), ".txt")

	var valid []uint64
	for _, id := range p.floor {
		if id != p.p0 {
			valid = append(valid, id)
		}
	}
	uMasks := allMasks(valid, k)
	C := len(uMasks)
	indexOf := map[uint64]int{}
	for i, m := range uMasks {
		indexOf[m] = i
	}
	allM := allMasks(p.floor, k)
	allIdx := map[uint64]int{}
	for i, m := range allM {
		allIdx[m] = i
	}

	// 每个组合的分支标号与状态号
	type comboInfo struct {
		label    map[uint64]int
		stateOf  map[int]int // 分支号 -> 全局状态号
	}
	infos := make([]comboInfo, len(allM))
	var adj [][]int
	stateCombo := []int{}
	sid := 0
	for i, mask := range allM {
		lab := p.components(mask)
		st := map[int]int{}
		labels := map[int]bool{}
		for _, l := range lab {
			labels[l] = true
		}
		ls := make([]int, 0, len(labels))
		for l := range labels {
			ls = append(ls, l)
		}
		sort.Ints(ls)
		for t, l := range ls {
			st[l] = sid + t
			stateCombo = append(stateCombo, i)
			adj = append(adj, nil)
		}
		sid += len(ls)
		infos[i] = comboInfo{label: lab, stateOf: st}
	}
	// 推动转移
	for i, mask := range allM {
		info := infos[i]
		var boxes []uint64
		for _, id := range p.floor {
			if mask&(1<<id) != 0 {
				boxes = append(boxes, id)
			}
		}
		for _, b := range boxes {
			r, c := p.rc(b)
			for _, d := range dirs {
				br, bc := r+d[0], c+d[1]
				pr, pc := r-d[0], c-d[1]
				if br < 0 || bc < 0 || br >= p.rows || bc >= p.cols {
					continue
				}
				if pr < 0 || pc < 0 || pr >= p.rows || pc >= p.cols {
					continue
				}
				ahead := uint64(br*p.cols + bc)
				stand := uint64(pr*p.cols + pc)
				if p.wall[ahead] || mask&(1<<ahead) != 0 {
					continue
				}
				labStand, ok := info.label[stand]
				if !ok {
					continue
				}
				nm := (mask &^ (1 << b)) | (1 << ahead)
				j := allIdx[nm]
				labPlayer := infos[j].label[b] // 玩家落在原箱位
				u := info.stateOf[labStand]
				v := infos[j].stateOf[labPlayer]
				adj[u] = append(adj[u], v)
			}
		}
	}
	bfs := func(start int) map[int]bool {
		seen := map[int]bool{start: true}
		q := []int{start}
		for len(q) > 0 {
			u := q[0]
			q = q[1:]
			for _, v := range adj[u] {
				if !seen[v] {
					seen[v] = true
					q = append(q, v)
				}
			}
		}
		return seen
	}

	// 可达集与签名类
	reachSets := make([]map[int]bool, C) // U 下标 -> U 下标集合
	sigToClass := map[string][]int{}
	sigSizes := make([]int, C)
	givenMask := uint64(0)
	for _, b := range p.given {
		givenMask |= 1 << b
	}
	givenSigSize := -1
	for i, mask := range uMasks {
		ci := allIdx[mask]
		startState := infos[ci].stateOf[infos[ci].label[p.p0]]
		states := bfs(startState)
		reachU := map[int]bool{}
		var ids []int
		for st := range states {
			j := stateCombo[st]
			if jj, ok := indexOf[allM[j]]; ok {
				if !reachU[jj] {
					reachU[jj] = true
					ids = append(ids, jj)
				}
			}
		}
		reachSets[i] = reachU
		sort.Ints(ids)
		parts := make([]string, len(ids))
		for t, v := range ids {
			parts[t] = fmt.Sprint(v)
		}
		key := strings.Join(parts, ",")
		sigToClass[key] = append(sigToClass[key], i)
		sigSizes[i] = C - len(reachU)
		if mask == givenMask {
			givenSigSize = sigSizes[i]
		}
	}

	// 镜像
	mirrorID := func(id uint64) uint64 {
		r, c := p.rc(id)
		return uint64(r*p.cols + (p.cols - 1 - c))
	}
	mirrorMask := func(m uint64) uint64 {
		out := uint64(0)
		for _, id := range valid {
			if m&(1<<id) != 0 {
				out |= 1 << mirrorID(id)
			}
		}
		return out
	}
	wallSym := true
	for w := range p.wall {
		if !p.wall[mirrorID(w)] {
			wallSym = false
		}
	}
	symmetric := wallSym && mirrorID(p.p0) == p.p0
	stab := 1
	if symmetric {
		stab = 2
	}
	fixed := 0
	if symmetric {
		for _, m := range uMasks {
			if mirrorMask(m) == m {
				fixed++
			}
		}
	}
	distinctMirror, fixedSigs := -1, -1
	var equiv *bool
	if symmetric {
		canon := map[string]bool{}
		fs := 0
		eq := true
		counted := map[string]bool{}
		for i, m := range uMasks {
			mi := indexOf[mirrorMask(m)]
			want := map[int]bool{}
			for j := range reachSets[i] {
				want[indexOf[mirrorMask(uMasks[j])]] = true
			}
			if len(want) != len(reachSets[mi]) {
				eq = false
			} else {
				for j := range want {
					if !reachSets[mi][j] {
						eq = false
					}
				}
			}
			ids := make([]int, 0, len(reachSets[i]))
			mids := make([]int, 0, len(reachSets[i]))
			for j := range reachSets[i] {
				ids = append(ids, j)
				mids = append(mids, indexOf[mirrorMask(uMasks[j])])
			}
			sort.Ints(ids)
			sort.Ints(mids)
			a, b := fmt.Sprint(ids), fmt.Sprint(mids)
			if a < b {
				canon[a] = true
			} else {
				canon[b] = true
			}
			if a == b {
				// 按签名类去重
				key := strings.Join(strings.Fields(a), "")
				if !counted[key] {
					counted[key] = true
					fs++
				}
			}
		}
		distinctMirror = len(canon)
		fixedSigs = fs
		equiv = &eq
	}

	clashClasses, clashPairs, inClash := 0, 0, 0
	minSig, maxSig, sum := sigSizes[0], sigSizes[0], 0
	for _, v := range sigSizes {
		if v < minSig {
			minSig = v
		}
		if v > maxSig {
			maxSig = v
		}
		sum += v
	}
	for _, members := range sigToClass {
		if len(members) >= 2 {
			clashClasses++
			clashPairs += len(members) * (len(members) - 1) / 2
			inClash += len(members)
		}
	}
	totalPairs := C * (C - 1) / 2
	pR, pC := p.rc(p.p0)
	return Group{
		Group: name, K: k, Rows: p.rows, Cols: p.cols, N: len(p.floor),
		Fcells: len(valid), PlayerStart: fmt.Sprintf("r%dc%d", pR, pC), C: C,
		Symmetric: symmetric, Stab: stab, FixedCombos: fixed,
		Distinct: len(sigToClass), DistinctUpToMirror: distinctMirror,
		FixedSigs: fixedSigs, Equivariant: equiv,
		SigMin: minSig, SigMax: maxSig, SigMean: float64(sum) / float64(C),
		GivenSigSize: givenSigSize,
		ClashClasses: clashClasses, ClashPairs: clashPairs, LevelsInClashes: inClash,
		ConflictRatePairs:  float64(clashPairs) / float64(totalPairs),
		ConflictRateLevels: float64(inClash) / float64(C),
		StateCount:         sid,
	}
}

func main() {
	dir := os.Args[1]
	entries, _ := os.ReadDir(dir)
	var groups []Group
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".txt") {
			groups = append(groups, analyze(filepath.Join(dir, e.Name())))
		}
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].Group < groups[j].Group })
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(groups)
}
