// mirrorbench 生成四组关卡，分别用普通索引与镜像压缩索引求解，
// 对照状态数压缩比与实测内存，并按 32MiB / 128MiB 预算估算可容纳的状态数。
package main

import (
	"fmt"
	"math/rand"
	"os"
	"sort"

	"golevel/internal/grid"
	"golevel/internal/levelgen"
	"golevel/internal/mirror"
	"golevel/internal/model"
	"golevel/internal/search"
)

const (
	maxStates = 400000
	perGroup  = 12
	repeats   = 5
	mib       = 1 << 20
)

type group struct {
	name  string
	nSelf int // 组内自镜像关卡的确切数量
}

type row struct {
	lv         *model.Level
	self       bool
	pushes     int
	stPlain    int
	stMirror   int
	collisions int
	heapPlain  int64
	heapMirror int64
}

func genLevel(rng *rand.Rand, symmetric bool) *model.Level {
	for {
		rows := 7 + rng.Intn(3)
		cols := 7 + 2*rng.Intn(2) // 7 或 9，保持奇数以容纳中轴
		boxes := 2 + rng.Intn(3)
		text := levelgen.Random(rng, rows, cols, boxes, symmetric)
		lv, err := grid.Parse(text)
		if err != nil {
			continue
		}
		if mirror.SelfMirror(lv) != symmetric {
			continue
		}
		res, st, err := search.SolveIndexed(lv, false, maxStates)
		if err != nil || st.Truncated || res.Pushes < 3 {
			continue // 只要可解且不太平凡的关卡
		}
		return lv
	}
}

// measure 求解并取 repeats 次实测堆增量的中位数，降低 GC 噪声。
func measure(lv *model.Level, useMirror bool) (search.Result, search.IndexStats, error) {
	var res search.Result
	var st search.IndexStats
	heaps := make([]int64, 0, repeats)
	for i := 0; i < repeats; i++ {
		r, s, err := search.SolveIndexed(lv, useMirror, maxStates)
		if err != nil {
			return res, st, err
		}
		res, st = r, s
		heaps = append(heaps, s.HeapBytes)
	}
	sort.Slice(heaps, func(i, j int) bool { return heaps[i] < heaps[j] })
	st.HeapBytes = heaps[len(heaps)/2]
	return res, st, nil
}

func main() {
	rng := rand.New(rand.NewSource(20261129))
	groups := []group{
		{"A 全自镜像", 12},
		{"B 多数自镜像(2/3)", 8},
		{"C 少数自镜像(1/3)", 4},
		{"D 非自镜像", 0},
	}
	fmt.Println("| 组 | 关卡数 | 自镜像比例 | 状态总数(普通/压缩) | 状态压缩比 | 实测内存比 | 误差 | 哈希冲突 | 每状态字节(普通/压缩) | 32MiB 容纳状态(普通/压缩) | 128MiB 容纳状态(普通/压缩) |")
	fmt.Println("|---|---|---|---|---|---|---|---|---|---|---|")
	for _, g := range groups {
		// 组内自镜像数量固定，洗牌决定哪些关卡对称。
		flags := make([]bool, perGroup)
		for i := 0; i < g.nSelf; i++ {
			flags[i] = true
		}
		rng.Shuffle(len(flags), func(i, j int) { flags[i], flags[j] = flags[j], flags[i] })
		var rows []row
		for _, sym := range flags {
			lv := genLevel(rng, sym)
			rp, sp, err := measure(lv, false)
			if err != nil {
				continue
			}
			rm, sm, err := measure(lv, true)
			if err != nil {
				continue
			}
			if rp.Pushes != rm.Pushes {
				fmt.Fprintln(os.Stderr, "压缩后最优性被破坏，中止")
				os.Exit(1)
			}
			rows = append(rows, row{lv, mirror.SelfMirror(lv), rp.Pushes,
				sp.States, sm.States, sm.Collisions, sp.HeapBytes, sm.HeapBytes})
		}
		var nSelf, sumP, sumM, sumColl int
		var heapP, heapM int64
		for _, r := range rows {
			if r.self {
				nSelf++
			}
			sumP += r.stPlain
			sumM += r.stMirror
			sumColl += r.collisions
			heapP += r.heapPlain
			heapM += r.heapMirror
		}
		ratioS := float64(sumP) / float64(sumM)
		ratioM := float64(heapP) / float64(heapM)
		errPct := (ratioM - ratioS) / ratioS * 100
		if errPct < 0 {
			errPct = -errPct
		}
		bpsP := float64(heapP) / float64(sumP) // 每状态字节
		bpsM := float64(heapM) / float64(sumM)
		fit := func(budget float64, bps float64) int64 { return int64(budget / bps) }
		fmt.Printf("| %s | %d | %.0f%% | %d/%d | %.3f | %.3f | %.1f%% | %d | %.0f/%.0f | %dK/%dK | %dK/%dK |\n",
			g.name, len(rows), float64(nSelf)/float64(len(rows))*100,
			sumP, sumM, ratioS, ratioM, errPct, sumColl, bpsP, bpsM,
			fit(32*mib, bpsP)/1000, fit(32*mib, bpsM)/1000,
			fit(128*mib, bpsP)/1000, fit(128*mib, bpsM)/1000)
	}
}
