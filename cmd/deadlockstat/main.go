// deadlockstat 抽样统计随机关卡的死锁占比，输出四组（样本量 × 方法）
// 置信区间宽度与 √n 反比律的实测对照。固定随机种子，可逐位复算。
//
// 用法：
//
//	go run ./cmd/deadlockstat -sizes 1000,10000 -seed 20261129 \
//	    -boot-seed 45063 -boot-reps 20000 -out artifacts/deadlock-stats.json
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"

	"golevel/internal/sampling"
)

type row struct {
	N                int     `json:"n"`
	Method           string  `json:"method"`
	Dead             int     `json:"dead"`
	Rate             float64 `json:"rate"`
	Lo               float64 `json:"lo"`
	Hi               float64 `json:"hi"`
	Width            float64 `json:"width"`
	TheoryWidthPhat  float64 `json:"theory_width_at_phat"`
	AbsError         float64 `json:"abs_error"`
	TheoryWidthPHalf float64 `json:"theory_width_p_half"`
}

type report struct {
	Seed       int64           `json:"seed"`
	BootSeed   int64           `json:"boot_seed"`
	BootReps   int             `json:"boot_reps"`
	Confidence float64         `json:"confidence"`
	Config     sampling.Config `json:"config"`
	JudgeScope string          `json:"judge_scope"`
	Interval   string          `json:"interval"`
	Flagged    map[string]int  `json:"flagged_by_criterion"`
	MinNFor    map[string]int  `json:"min_n_for"`
	Rows       []row           `json:"rows"`
	SqrtFit    sqrtFitJSON     `json:"sqrt_fit"`
}

type sqrtFitJSON struct {
	Model            string  `json:"model"`
	A                float64 `json:"a"`
	MaxAbsError      float64 `json:"max_abs_error"`
	MaxRelError      float64 `json:"max_rel_error"`
	RMSError         float64 `json:"rms_error"`
	WidthRatio10x    float64 `json:"width_ratio_10x"`
	IdealRatioSqrt10 float64 `json:"ideal_ratio_sqrt10"`
}

func main() {
	sizesFlag := flag.String("sizes", "1000,10000", "逗号分隔的样本量")
	seed := flag.Int64("seed", 20261129, "主随机种子")
	bootSeed := flag.Int64("boot-seed", 45063, "自助法重抽种子")
	bootReps := flag.Int("boot-reps", 20000, "自助法重抽次数")
	out := flag.String("out", "", "JSON 输出路径，留空只打印")
	flag.Parse()

	var sizes []int
	for _, s := range strings.Split(*sizesFlag, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil || n <= 0 {
			fmt.Fprintln(os.Stderr, "非法样本量:", s)
			os.Exit(2)
		}
		sizes = append(sizes, n)
	}
	sort.Ints(sizes)
	maxN := sizes[len(sizes)-1]

	// 逐张生成并判定；第 i 张只依赖 (seed, i)，小样本是大样本的前缀。
	cfg := sampling.DefaultConfig()
	dead := make([]bool, maxN)
	flaggedBy := map[string]int{"corner": 0, "frozen": 0}
	for i := 0; i < maxN; i++ {
		lv := sampling.Generate(cfg, rand.New(rand.NewSource(sampling.SubSeed(*seed, i))))
		if lv == nil {
			fmt.Fprintf(os.Stderr, "样本 %d 生成失败（超过重抽上限）\n", i)
			os.Exit(1)
		}
		d, kind := sampling.Flagged(lv)
		dead[i] = d
		if d {
			flaggedBy[kind]++
		}
	}

	rep := report{
		Seed: *seed, BootSeed: *bootSeed, BootReps: *bootReps,
		Confidence: 0.95, Config: cfg,
		JudgeScope: "仅初始状态：internal/deadlock 的角落死锁与冻结箱（充分条件，是真实死锁率的下界）。",
		Interval:   "Wald 正态近似为主口径；非参数自助法（百分位法）作对照。",
		Flagged:    flaggedBy,
		MinNFor: map[string]int{
			"width_0.04": sampling.MinN(0.04, sampling.Z95, 0.5),
			"width_0.02": sampling.MinN(0.02, sampling.Z95, 0.5),
			"width_0.01": sampling.MinN(0.01, sampling.Z95, 0.5),
		},
	}

	var ns []int
	var widths []float64
	for _, n := range sizes {
		k := 0
		for i := 0; i < n; i++ {
			if dead[i] {
				k++
			}
		}
		phat := float64(k) / float64(n)
		theory := 2 * sampling.Z95 * math.Sqrt(phat*(1-phat)/float64(n))
		theoryHalf := 2 * sampling.Z95 * 0.5 / math.Sqrt(float64(n))
		for _, m := range []struct {
			name string
			iv   sampling.Interval
		}{
			{"wald", sampling.Wald(k, n, sampling.Z95)},
			{"bootstrap", sampling.Bootstrap(k, n, *bootReps, *bootSeed, 0.05)},
		} {
			rep.Rows = append(rep.Rows, row{
				N: n, Method: m.name, Dead: k, Rate: phat,
				Lo: m.iv.Lo, Hi: m.iv.Hi, Width: m.iv.Width,
				TheoryWidthPhat:  theory,
				AbsError:         math.Abs(m.iv.Width - theory),
				TheoryWidthPHalf: theoryHalf,
			})
			ns = append(ns, n)
			widths = append(widths, m.iv.Width)
		}
	}

	fit := sampling.FitSqrtN(ns, widths)
	rep.SqrtFit = sqrtFitJSON{
		Model: "width = a / sqrt(n)", A: fit.A,
		MaxAbsError: fit.MaxAbsError, MaxRelError: fit.MaxRelError, RMSError: fit.RMSError,
		IdealRatioSqrt10: math.Sqrt(10),
	}
	// 十倍样本量的实测宽度比（取两种方法的均值）。
	if len(sizes) == 2 && sizes[1] == 10*sizes[0] {
		rep.SqrtFit.WidthRatio10x = (widths[0] + widths[1]) / (widths[2] + widths[3])
	}

	data, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "序列化失败:", err)
		os.Exit(1)
	}
	if *out != "" {
		if err := os.WriteFile(*out, append(data, '\n'), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "写入失败:", err)
			os.Exit(1)
		}
	}

	fmt.Printf("seed=%d boot-seed=%d boot-reps=%d 判据=角落+冻结箱（初始状态）\n", *seed, *bootSeed, *bootReps)
	fmt.Printf("%-7s %-10s %-6s %-8s %-22s %-10s %-10s\n", "n", "方法", "死锁数", "点估计", "95% 区间", "实测宽度", "公式宽度")
	for _, r := range rep.Rows {
		fmt.Printf("%-7d %-10s %-6d %-8.4f [%.4f, %.4f]   %-10.5f %-10.5f\n",
			r.N, r.Method, r.Dead, r.Rate, r.Lo, r.Hi, r.Width, r.TheoryWidthPhat)
	}
	fmt.Printf("√n 拟合: a=%.4f 最大绝对残差=%.6f 最大相对残差=%.4f%% 十倍样本量宽度比=%.4f（理论 √10=%.4f）\n",
		fit.A, fit.MaxAbsError, fit.MaxRelError*100, rep.SqrtFit.WidthRatio10x, math.Sqrt(10))
}
