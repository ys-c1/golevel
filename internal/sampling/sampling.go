// Package sampling 生成随机关卡，按现有死锁判据统计死锁占比，
// 并提供比例的置信区间（正态近似与自助法）与样本量公式。
package sampling

import (
	"math"
	"math/rand"
	"sort"

	"golevel/internal/deadlock"
	"golevel/internal/model"
)

// Z95 是 95% 双侧置信水平的标准正态分位数 z_{0.975}。
const Z95 = 1.959963984540054

// Config 描述随机关卡的生成分布。
type Config struct {
	MinRows, MaxRows   int     // 行数范围，含端点
	MinCols, MaxCols   int     // 列数范围，含端点
	WallProb           float64 // 内部格成为墙的概率
	MinBoxes, MaxBoxes int     // 箱子数范围，含端点；目标数等于箱子数
	MaxAttempts        int     // 连通性重抽上限
}

// DefaultConfig 返回本次统计采用的生成分布。
func DefaultConfig() Config {
	return Config{
		MinRows: 7, MaxRows: 9,
		MinCols: 7, MaxCols: 9,
		WallProb:    0.10,
		MinBoxes:    3,
		MaxBoxes:    5,
		MaxAttempts: 10000,
	}
}

// SubSeed 由主种子与样本下标混合出独立子种子（splitmix64）。
// 第 i 张关卡只依赖 (seed, i)，与样本总量无关，
// 因此 n=1000 的样本是 n=10000 样本的前缀。
func SubSeed(seed int64, i int) int64 {
	z := uint64(seed) + uint64(i)*0x9E3779B97F4A7C15
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	z = z ^ (z >> 31)
	return int64(z)
}

// Generate 按 cfg 生成一张随机关卡。外圈全为墙，内部格以 WallProb 为墙；
// 非墙格必须四连通，否则整盘重抽。箱子、目标、玩家从打乱后的地板格
// 依次不放回抽取，故初始状态不会已完成。MaxAttempts 次仍失败时返回 nil。
func Generate(cfg Config, rng *rand.Rand) *model.Level {
	for attempt := 0; attempt < cfg.MaxAttempts; attempt++ {
		rows := cfg.MinRows + rng.Intn(cfg.MaxRows-cfg.MinRows+1)
		cols := cfg.MinCols + rng.Intn(cfg.MaxCols-cfg.MinCols+1)
		walls := map[model.Pos]bool{}
		floor := make([]model.Pos, 0, rows*cols)
		for r := 0; r < rows; r++ {
			for c := 0; c < cols; c++ {
				p := model.Pos{R: r, C: c}
				if r == 0 || c == 0 || r == rows-1 || c == cols-1 || rng.Float64() < cfg.WallProb {
					walls[p] = true
				} else {
					floor = append(floor, p)
				}
			}
		}
		if !connected(floor, walls) {
			continue
		}
		nb := cfg.MinBoxes + rng.Intn(cfg.MaxBoxes-cfg.MinBoxes+1)
		if len(floor) < 2*nb+1 {
			continue
		}
		rng.Shuffle(len(floor), func(i, j int) { floor[i], floor[j] = floor[j], floor[i] })
		lv := &model.Level{Rows: rows, Cols: cols, Walls: walls, Goals: map[model.Pos]bool{}}
		lv.Boxes = append(lv.Boxes, floor[:nb]...)
		for _, p := range floor[nb : 2*nb] {
			lv.Goals[p] = true
		}
		lv.Player = floor[2*nb]
		sort.Slice(lv.Boxes, func(i, j int) bool {
			if lv.Boxes[i].R != lv.Boxes[j].R {
				return lv.Boxes[i].R < lv.Boxes[j].R
			}
			return lv.Boxes[i].C < lv.Boxes[j].C
		})
		return lv
	}
	return nil
}

// connected 判定地板格是否四连通。
func connected(floor []model.Pos, walls map[model.Pos]bool) bool {
	if len(floor) == 0 {
		return false
	}
	seen := map[model.Pos]bool{floor[0]: true}
	queue := []model.Pos{floor[0]}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			q := model.Pos{R: p.R + d[0], C: p.C + d[1]}
			if walls[q] || seen[q] {
				continue
			}
			seen[q] = true
			queue = append(queue, q)
		}
	}
	return len(seen) == len(floor)
}

// Flagged 用现有判据（internal/deadlock 的角落死锁与冻结箱）判定
// 初始状态是否死锁，并给出触发的判据名。
func Flagged(lv *model.Level) (bool, string) {
	boxes := make([][2]int, len(lv.Boxes))
	for i, b := range lv.Boxes {
		boxes[i] = [2]int{b.R, b.C}
	}
	if deadlock.CountCorner(lv, boxes) > 0 {
		return true, "corner"
	}
	for i := 0; i < len(lv.Boxes); i++ {
		for j := i + 1; j < len(lv.Boxes); j++ {
			if deadlock.Frozen(lv, lv.Boxes[i], lv.Boxes[j]) {
				return true, "frozen"
			}
		}
	}
	return false, ""
}

// Interval 是一个双侧置信区间，Width = Hi - Lo。
type Interval struct {
	Lo, Hi, Width float64
}

// Wald 返回比例的 Wald 正态近似区间：p̂ ± z·√(p̂(1-p̂)/n)。
func Wald(k, n int, z float64) Interval {
	p := float64(k) / float64(n)
	half := z * math.Sqrt(p*(1-p)/float64(n))
	return Interval{Lo: p - half, Hi: p + half, Width: 2 * half}
}

// Bootstrap 对 0/1 样本做非参数百分位自助法。
// 重抽 n 个 0/1 指示量之和精确服从 Binomial(n, p̂)，
// 故直接按二项分布抽重抽和，与逐个有放回重抽样本逐位等价。
// 分位点取下侧第 floor(α/2·reps) 个、上侧第 ceil((1-α/2)·reps)-1 个有序值（均 0 基）。
func Bootstrap(k, n, reps int, seed int64, alpha float64) Interval {
	rng := rand.New(rand.NewSource(seed))
	phat := float64(k) / float64(n)
	xs := make([]float64, reps)
	for r := 0; r < reps; r++ {
		cnt := 0
		for i := 0; i < n; i++ {
			if rng.Float64() < phat {
				cnt++
			}
		}
		xs[r] = float64(cnt) / float64(n)
	}
	sort.Float64s(xs)
	lo := xs[int(math.Floor(alpha/2*float64(reps)))]
	hi := xs[int(math.Ceil((1-alpha/2)*float64(reps)))-1]
	return Interval{Lo: lo, Hi: hi, Width: hi - lo}
}

// MinN 返回使正态近似区间宽度不超过 width 所需的最小样本量：
// n = 4·z²·p(1-p) / w²，p 未知时取 p=0.5 得 n = z²/w²。
func MinN(width, z, p float64) int {
	return int(math.Ceil(4 * z * z * p * (1 - p) / (width * width)))
}

// SqrtFit 是 w = a/√n 模型的最小二乘拟合结果。
type SqrtFit struct {
	A           float64 // 拟合常数
	MaxAbsError float64 // 各点 |w_i - a/√n_i| 的最大值
	MaxRelError float64 // 各点相对残差的最大值
	RMSError    float64 // 均方根残差
}

// FitSqrtN 用最小二乘把若干 (n, width) 点拟合到 w = a/√n。
func FitSqrtN(ns []int, widths []float64) SqrtFit {
	var num, den float64
	for i := range ns {
		inv := 1 / math.Sqrt(float64(ns[i]))
		num += widths[i] * inv
		den += inv * inv
	}
	a := num / den
	fit := SqrtFit{A: a}
	var sq float64
	for i := range ns {
		resid := math.Abs(widths[i] - a/math.Sqrt(float64(ns[i])))
		sq += resid * resid
		if resid > fit.MaxAbsError {
			fit.MaxAbsError = resid
		}
		if rel := resid / widths[i]; rel > fit.MaxRelError {
			fit.MaxRelError = rel
		}
	}
	fit.RMSError = math.Sqrt(sq / float64(len(ns)))
	return fit
}
