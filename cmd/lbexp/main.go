package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"text/tabwriter"

	"golevel/internal/bound"
	"golevel/internal/grid"
	"golevel/internal/search"
)

type row struct {
	tier   string
	id     int
	boxes  int
	l0     int
	t      int
	raised int
	pushes int
	dev    int
	pct    float64
}

func main() {
	n := flag.Int("n", 40, "每档关卡数")
	seed := flag.Int64("seed", 20261129, "随机种子")
	cap := flag.Int("cap", 3000000, "单关搜索状态上限")
	flag.Parse()
	rng := rand.New(rand.NewSource(*seed))
	tiers := []struct {
		name string
		mode int
	}{
		{"2格", bound.Width2},
		{"3格", bound.Width3},
		{"2/3混合", bound.WidthMixed},
	}
	var rows []row
	examples := map[string]string{}
	for _, tier := range tiers {
		got, attempts := 0, 0
		for got < *n && attempts < *n*500 {
			attempts++
			lv := bound.GenCorridor(rng, bound.GenOptions{
				Mode:   tier.mode,
				Boxes:  3 + rng.Intn(2),
				Pulls:  60,
				MinLen: 10,
				MaxLen: 14,
			})
			res, err := search.SolveCap(lv, *cap)
			if err != nil || res.Pushes == 0 {
				continue
			}
			l0, l1, t, err := bound.Raised(lv, res.Path)
			if err != nil {
				continue
			}
			dev := res.Pushes - l1
			if dev < 0 {
				fmt.Fprintf(os.Stderr, "警告: 下界 %d 超过实测 %d，关卡:\n%s", l1, res.Pushes, grid.Format(lv))
				continue
			}
			got++
			rows = append(rows, row{
				tier: tier.name, id: got, boxes: len(lv.Boxes),
				l0: l0, t: t, raised: l1, pushes: res.Pushes,
				dev: dev, pct: 100 * float64(dev) / float64(l1),
			})
			if _, ok := examples[tier.name]; !ok && t >= 1 {
				examples[tier.name] = fmt.Sprintf("L0=%d T=%d L1=%d 实测=%d\n推动序列: %v\n%s", l0, t, l1, res.Pushes, res.Path, grid.Format(lv))
			}
		}
		if got < *n {
			fmt.Fprintf(os.Stderr, "警告: 档位 %s 只生成 %d/%d 关\n", tier.name, got, *n)
		}
	}

	// 汇总
	fmt.Println("## 汇总")
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "档位\t关卡数\t含回身关数\t平均回身(次)\t平均偏差(步)\t最大偏差(步)\t偏差>20%数")
	for _, tier := range tiers {
		var cnt, sumDev, maxDev, outliers, withT, sumT int
		for _, r := range rows {
			if r.tier != tier.name {
				continue
			}
			cnt++
			sumDev += r.dev
			sumT += r.t
			if r.t > 0 {
				withT++
			}
			if r.dev > maxDev {
				maxDev = r.dev
			}
			if r.pct > 20 {
				outliers++
			}
		}
		mean, meanT := 0.0, 0.0
		if cnt > 0 {
			mean = float64(sumDev) / float64(cnt)
			meanT = float64(sumT) / float64(cnt)
		}
		fmt.Fprintf(w, "%s\t%d\t%d\t%.2f\t%.1f\t%d\t%d\n", tier.name, cnt, withT, meanT, mean, maxDev, outliers)
	}
	w.Flush()

	// 明细
	fmt.Println("\n## 明细")
	w = tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "档位\t编号\t箱数\tL0\t回身T\tL1=L0+2T\t实测推动\t偏差(步)\t偏差%")
	for _, r := range rows {
		fmt.Fprintf(w, "%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%.1f\n",
			r.tier, r.id, r.boxes, r.l0, r.t, r.raised, r.pushes, r.dev, r.pct)
	}
	w.Flush()

	// 偏差超过两成的关卡，附回身次数
	fmt.Println("\n## 偏差超过两成的关卡")
	any := false
	for _, r := range rows {
		if r.pct > 20 {
			fmt.Printf("- %s 第 %d 关：L0=%d，回身次数 T=%d，抬高后下界 L1=%d，实测推动=%d，偏差=%d 步（%.1f%%）\n",
				r.tier, r.id, r.l0, r.t, r.raised, r.pushes, r.dev, r.pct)
			any = true
		}
	}
	if !any {
		fmt.Println("无")
	}

	fmt.Println("\n## 各档首个含回身的样例关卡")
	for _, tier := range tiers {
		if s, ok := examples[tier.name]; ok {
			fmt.Printf("\n### %s\n%s", tier.name, s)
		}
	}
}
