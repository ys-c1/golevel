// Command goreach 计算推箱子关卡中“某个箱子能被推到哪些目标”。
//
// 三套相互独立的计算：
//   - physical：物理状态推动 BFS（位棋盘），给状态数 V 与推动直径 D，并跟全部标记箱
//   - micro：0-1 BFS（玩家逐格走 0 权 / 推动 1 权），逐箱交叉校验首达推动层
//   - naive：朴素单箱（忽略其余箱子）
//
// 坐标 (row,col) 零起，与 internal/model.Pos 一致。
package main

import (
	"container/list"
	"fmt"
	"math/bits"
	"os"
	"sort"
	"strings"
)

var dirs = [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

type level struct {
	rows, cols int
	walls      uint64
	goals      uint64
	player     uint64
	boxes      []uint64
}

func parse(text string) level {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	rows := len(lines)
	cols := 0
	for _, l := range lines {
		if len(l) > cols {
			cols = len(l)
		}
	}
	var lv level
	lv.rows, lv.cols = rows, cols
	for r, ln := range lines {
		for c := 0; c < cols; c++ {
			ch := byte(' ')
			if c < len(ln) {
				ch = ln[c]
			}
			bit := uint64(1) << (r*cols + c)
			switch ch {
			case '#':
				lv.walls |= bit
			case '.':
				lv.goals |= bit
			case '$':
				lv.boxes = append(lv.boxes, bit)
			case '@':
				lv.player = bit
			case '*':
				lv.boxes = append(lv.boxes, bit)
				lv.goals |= bit
			case '+':
				lv.player = bit
				lv.goals |= bit
			}
		}
	}
	return lv
}

// 几何掩码
var (
	gCols       int
	rowOK       uint64
	notLastCol  uint64
	notFirstCol uint64
)

func setGeometry(rows, cols int) {
	gCols = cols
	rowOK, notLastCol, notFirstCol = 0, 0, 0
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			bit := uint64(1) << (r*cols + c)
			rowOK |= bit
			if c+1 < cols {
				notLastCol |= bit
			}
			if c-1 >= 0 {
				notFirstCol |= bit
			}
		}
	}
}

func flood(free, start uint64) uint64 {
	region := start
	for {
		prev := region
		region |= (region << 1) & notLastCol & free
		region |= (region >> 1) & notFirstCol & free
		region |= (region << gCols) & rowOK & free
		region |= (region >> gCols) & free
		if region == prev {
			return region
		}
	}
}

func bitAt(r, c int) uint64 { return uint64(1) << (r*gCols + c) }

// pstate 是物理状态：玩家位 + 箱布局位掩码。
type pstate struct {
	player uint64
	boxes  uint64
}

// physicalResult 汇总物理 BFS 结果（与箱子身份无关）。
type physicalResult struct {
	v        int
	diameter int
}

// physicalBFS 跑物理推动 BFS，只给状态数 V 与推动直径 D。
// 状态=(玩家位, 箱布局集合)；箱子排列置换不产生新状态，故不跟踪具体箱身份。
func physicalBFS(lv level) physicalResult {
	setGeometry(lv.rows, lv.cols)
	free0 := (^lv.walls) & rowOK
	var boxes0 uint64
	for _, b := range lv.boxes {
		boxes0 |= b
	}
	start := pstate{lv.player, boxes0}
	dist := map[pstate]int{start: 0}
	queue := []pstate{start}
	diam := 0
	for len(queue) > 0 {
		st := queue[0]
		queue = queue[1:]
		layer := dist[st]
		region := flood(free0&^st.boxes, st.player)
		for bbits := st.boxes; bbits != 0; {
			low := bbits & -bbits
			bbits ^= low
			idx := bits.TrailingZeros64(low)
			r, c := idx/gCols, idx%gCols
			for _, d := range dirs {
				br, bc := r-d[0], c-d[1]
				ar, ac := r+d[0], c+d[1]
				if br < 0 || br >= lv.rows || bc < 0 || bc >= lv.cols {
					continue
				}
				if ar < 0 || ar >= lv.rows || ac < 0 || ac >= lv.cols {
					continue
				}
				behind, ahead := bitAt(br, bc), bitAt(ar, ac)
				if region&behind == 0 {
					continue
				}
				if (lv.walls|st.boxes)&ahead != 0 {
					continue
				}
				nboxes := (st.boxes ^ low) | ahead
				key := pstate{low, nboxes} // 玩家落在原箱格
				if _, ok := dist[key]; ok {
					continue
				}
				nl := layer + 1
				dist[key] = nl
				if nl > diam {
					diam = nl
				}
				queue = append(queue, key)
			}
		}
	}
	return physicalResult{v: len(dist), diameter: diam}
}

// macroTag 是宏观推动 BFS（独立于 micro 的 0-1 BFS）。
// 状态显式带标记箱所在格 tag；每次洪水填充找玩家可达区，再枚举可行推动，
// 一次推动一层。返回 标记箱各格 -> 首达推动层。
func macroTag(lv level, tagIdx int) map[uint64]int {
	setGeometry(lv.rows, lv.cols)
	free0 := (^lv.walls) & rowOK
	var boxes0 uint64
	for _, b := range lv.boxes {
		boxes0 |= b
	}
	tag0 := lv.boxes[tagIdx]
	type tstate struct {
		player, boxes, tag uint64
		layer              int
	}
	seen := map[[3]uint64]bool{{lv.player, boxes0, tag0}: true}
	queue := []tstate{{lv.player, boxes0, tag0, 0}}
	first := map[uint64]int{tag0: 0}
	for len(queue) > 0 {
		st := queue[0]
		queue = queue[1:]
		region := flood(free0&^st.boxes, st.player)
		for bbits := st.boxes; bbits != 0; {
			low := bbits & -bbits
			bbits ^= low
			idx := bits.TrailingZeros64(low)
			r, c := idx/gCols, idx%gCols
			for _, d := range dirs {
				br, bc := r-d[0], c-d[1]
				ar, ac := r+d[0], c+d[1]
				if br < 0 || br >= lv.rows || bc < 0 || bc >= lv.cols {
					continue
				}
				if ar < 0 || ar >= lv.rows || ac < 0 || ac >= lv.cols {
					continue
				}
				behind, ahead := bitAt(br, bc), bitAt(ar, ac)
				if region&behind == 0 {
					continue
				}
				if (lv.walls|st.boxes)&ahead != 0 {
					continue
				}
				nboxes := (st.boxes ^ low) | ahead
				ntag := st.tag
				if low == st.tag {
					ntag = ahead
				}
				key := [3]uint64{low, nboxes, ntag} // 玩家落在原箱格 low
				if seen[key] {
					continue
				}
				seen[key] = true
				nl := st.layer + 1
				if _, ok := first[ntag]; !ok {
					first[ntag] = nl
				}
				queue = append(queue, tstate{low, nboxes, ntag, nl})
			}
		}
	}
	return first
}

// microTag 是独立 0-1 BFS，跟单个标记箱，返回 格位->首达推动层。
func microTag(lv level, tagIdx int) map[uint64]int {
	setGeometry(lv.rows, lv.cols)
	var boxes0 uint64
	for _, b := range lv.boxes {
		boxes0 |= b
	}
	tag0 := lv.boxes[tagIdx]
	type mstate struct {
		player, boxes, tag uint64
	}
	start := mstate{lv.player, boxes0, tag0}
	dist := map[mstate]int{start: 0}
	// 标准 0-1 BFS：deque，0 权边 push front、1 权边 push back，统一从 front pop。
	deque := list.New()
	deque.PushFront(start)
	first := map[uint64]int{tag0: 0}
	for deque.Len() > 0 {
		front := deque.Front()
		st := deque.Remove(front).(mstate)
		du := dist[st]
		idx := bits.TrailingZeros64(st.player)
		r, c := idx/gCols, idx%gCols
		for _, d := range dirs {
			nr, nc := r+d[0], c+d[1]
			if nr < 0 || nr >= lv.rows || nc < 0 || nc >= lv.cols {
				continue
			}
			q := bitAt(nr, nc)
			if lv.walls&q != 0 {
				continue
			}
			if st.boxes&q != 0 {
				ar, ac := nr+d[0], nc+d[1]
				if ar < 0 || ar >= lv.rows || ac < 0 || ac >= lv.cols {
					continue
				}
				ahead := bitAt(ar, ac)
				if (lv.walls|st.boxes)&ahead != 0 {
					continue
				}
				nboxes := (st.boxes ^ q) | ahead
				ntag := st.tag
				if q == st.tag {
					ntag = ahead
				}
				key := mstate{q, nboxes, ntag}
				nd := du + 1
				if old, ok := dist[key]; !ok || nd < old {
					dist[key] = nd
					deque.PushBack(key) // 1 权：后端
					if _, ok := first[ntag]; !ok || nd < first[ntag] {
						first[ntag] = nd
					}
				}
			} else {
				key := mstate{q, st.boxes, st.tag}
				nd := du
				if old, ok := dist[key]; !ok || nd < old {
					dist[key] = nd
					deque.PushFront(key) // 0 权：前端
				}
			}
		}
	}
	return first
}

// naiveSingle 朴素单箱（忽略其余箱子），返回可达目标位掩码。
func naiveSingle(lv level, box uint64) uint64 {
	setGeometry(lv.rows, lv.cols)
	free0 := (^lv.walls) & rowOK
	start := pstate{lv.player, box}
	seen := map[pstate]bool{start: true}
	queue := []pstate{start}
	reach := box
	for len(queue) > 0 {
		st := queue[0]
		queue = queue[1:]
		region := flood(free0&^st.boxes, st.player)
		idx := bits.TrailingZeros64(st.boxes)
		r, c := idx/gCols, idx%gCols
		for _, d := range dirs {
			br, bc := r-d[0], c-d[1]
			ar, ac := r+d[0], c+d[1]
			if br < 0 || br >= lv.rows || bc < 0 || bc >= lv.cols {
				continue
			}
			if ar < 0 || ar >= lv.rows || ac < 0 || ac >= lv.cols {
				continue
			}
			behind, ahead := bitAt(br, bc), bitAt(ar, ac)
			if region&behind == 0 || lv.walls&ahead != 0 {
				continue
			}
			key := pstate{st.boxes, ahead}
			if seen[key] {
				continue
			}
			seen[key] = true
			reach |= ahead
			queue = append(queue, key)
		}
	}
	return reach & lv.goals
}

// solvable 判断是否存在所有箱子都在目标上的可达状态（物理推动 BFS）。
func solvable(lv level) bool {
	setGeometry(lv.rows, lv.cols)
	free0 := (^lv.walls) & rowOK
	var boxes0 uint64
	for _, b := range lv.boxes {
		boxes0 |= b
	}
	start := pstate{lv.player, boxes0}
	seen := map[pstate]bool{start: true}
	queue := []pstate{start}
	for len(queue) > 0 {
		st := queue[0]
		queue = queue[1:]
		if st.boxes&^lv.goals == 0 { // 所有箱都落在目标位
			return true
		}
		region := flood(free0&^st.boxes, st.player)
		for bbits := st.boxes; bbits != 0; {
			low := bbits & -bbits
			bbits ^= low
			idx := bits.TrailingZeros64(low)
			r, c := idx/gCols, idx%gCols
			for _, d := range dirs {
				br, bc := r-d[0], c-d[1]
				ar, ac := r+d[0], c+d[1]
				if br < 0 || br >= lv.rows || bc < 0 || bc >= lv.cols {
					continue
				}
				if ar < 0 || ar >= lv.rows || ac < 0 || ac >= lv.cols {
					continue
				}
				behind, ahead := bitAt(br, bc), bitAt(ar, ac)
				if region&behind == 0 || (lv.walls|st.boxes)&ahead != 0 {
					continue
				}
				nboxes := (st.boxes ^ low) | ahead
				key := pstate{low, nboxes}
				if seen[key] {
					continue
				}
				seen[key] = true
				queue = append(queue, key)
			}
		}
	}
	return false
}

func bitsToCoords(mask uint64) [][2]int {
	var out [][2]int
	for mask != 0 {
		low := mask & -mask
		mask ^= low
		idx := bits.TrailingZeros64(low)
		out = append(out, [2]int{idx / gCols, idx % gCols})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i][0] != out[j][0] {
			return out[i][0] < out[j][0]
		}
		return out[i][1] < out[j][1]
	})
	return out
}

func comb(n, k int) uint64 {
	if k < 0 || k > n {
		return 0
	}
	if k > n-k {
		k = n - k
	}
	var res uint64 = 1
	for i := 1; i <= k; i++ {
		res = res * uint64(n-k+i) / uint64(i)
	}
	return res
}

func analyze(name, text string, cross bool) {
	lv := parse(text)
	setGeometry(lv.rows, lv.cols)
	nCells := lv.rows*lv.cols - bits.OnesCount64(lv.walls)
	b := len(lv.boxes)
	g := bits.OnesCount64(lv.goals)

	pr := physicalBFS(lv)
	tStar := 0
	type boxInfo struct {
		sat      int
		goalBits uint64
		first    map[uint64]int
	}
	infos := make([]boxInfo, b)
	for i := 0; i < b; i++ {
		// 主力：宏观推动 BFS（标记格显式入状态，按推动分层）
		fv := macroTag(lv, i)
		if cross {
			// 独立交叉校验：微观 0-1 BFS（逐格走 0 权 / 推动 1 权）
			chk := microTag(lv, i)
			if !mapsEqual(chk, fv) {
				panic(fmt.Sprintf("%s 箱%d: macro 与 micro 首达层不一致", name, i))
			}
		}
		sat := 0
		for _, l := range fv {
			if l > sat {
				sat = l
			}
		}
		if sat > tStar {
			tStar = sat
		}
		var gb uint64
		for cell := range fv {
			if cell&lv.goals != 0 {
				gb |= cell
			}
		}
		infos[i] = boxInfo{sat: sat, goalBits: gb, first: fv}
	}

	kLoose := uint64(nCells)*comb(nCells, b) - 1
	kTight := uint64(nCells-b)*comb(nCells, b) - 1
	events := 0
	for i := range infos {
		events += len(infos[i].first)
	}

	fmt.Println(strings.Repeat("=", 80))
	fmt.Printf("关卡 %s: 网格 %dx%d  非墙格 N=%d  箱子 B=%d  目标 G=%d\n",
		name, lv.rows, lv.cols, nCells, b, g)
	fmt.Println(strings.TrimRight(text, "\n"))
	fmt.Println(strings.Repeat("-", 80))
	fmt.Printf("实测可达联合状态数 V = %d（物理状态：玩家位 × 箱布局，去重）\n", pr.v)
	fmt.Printf("实测推动直径 D（初态出发最长最短推动链）= %d\n", pr.diameter)
	sats := make([]int, b)
	for i := range infos {
		sats[i] = infos[i].sat
	}
	fmt.Printf("各箱饱和步数 T*(i) = %v，整体饱和步数 T* = %d\n", sats, tStar)
	fmt.Printf("标记箱首达 (箱,格) 事件总数 = %d，事件维上限 B*N = %d（目标维 B*G = %d）\n",
		events, b*nCells, b*g)
	fmt.Printf("计数上界  K  = N*C(N,B)-1    = %d*C(%d,%d)-1 = %d\n", nCells, nCells, b, kLoose)
	fmt.Printf("紧致上界  K2 = (N-B)*C(N,B)-1 = %d\n", kTight)
	chain := tStar <= pr.diameter && pr.diameter <= pr.v-1 &&
		uint64(pr.v-1) <= kTight && kTight <= kLoose
	fmt.Printf("链 T*<=D<=V-1<=K2<=K : %d<=%d<=%d<=%d<=%d  %s\n",
		tStar, pr.diameter, pr.v-1, kTight, kLoose, map[bool]string{true: "成立", false: "不成立!"}[chain])
	fmt.Println(strings.Repeat("-", 80))
	allMatch := true
	for i := 0; i < b; i++ {
		exact := bitsToCoords(infos[i].goalBits)
		naive := bitsToCoords(naiveSingle(lv, lv.boxes[i]))
		extra := diffCoords(naive, exact)
		missing := diffCoords(exact, naive)
		match := len(extra) == 0 && len(missing) == 0
		if !match {
			allMatch = false
		}
		start := bitsToCoords(lv.boxes[i])[0]
		fmt.Printf("箱%d 初始格 %v  T*(i)=%d\n", i, start, infos[i].sat)
		fmt.Printf("  精确(逐层扩张=穷尽实测) 可达目标 %d 个: %v\n", len(exact), exact)
		fmt.Printf("  朴素单箱(忽略其余箱子)   可达目标 %d 个: %v\n", len(naive), naive)
		if match {
			fmt.Println("  与实测一致，无多算无遗漏")
		} else {
			fmt.Printf("  *** 与实测不符 *** 多算目标坐标: %v；漏掉目标坐标: %v\n",
				nonEmpty(extra), nonEmpty(missing))
		}
	}
	if allMatch {
		fmt.Println("组结论：四邻域联合扩张与两套穷尽实测完全一致")
	} else {
		fmt.Println("组结论：存在偏差（见上，朴素算法多算）")
	}
}

func mapsEqual(a, b map[uint64]int) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func diffCoords(a, b [][2]int) [][2]int {
	set := map[[2]int]bool{}
	for _, x := range b {
		set[x] = true
	}
	var out [][2]int
	for _, x := range a {
		if !set[x] {
			out = append(out, x)
		}
	}
	return out
}

func nonEmpty(x [][2]int) interface{} {
	if len(x) == 0 {
		return "无"
	}
	return x
}

func main() {
	cross := true
	solveCheck := false
	var files []string
	for _, a := range os.Args[1:] {
		switch a {
		case "--no-cross":
			cross = false
		case "--solve":
			solveCheck = true
		default:
			files = append(files, a)
		}
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			panic(err)
		}
		if solveCheck {
			lv := parse(string(data))
			fmt.Printf("%s solvable=%v\n", f, solvable(lv))
			continue
		}
		analyze(f, string(data), cross)
	}
}
