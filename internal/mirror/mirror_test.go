package mirror

import (
	"math/rand"
	"testing"

	"golevel/internal/grid"
	"golevel/internal/levelgen"
	"golevel/internal/model"
)

func parse(t *testing.T, text string) *model.Level {
	t.Helper()
	lv, err := grid.Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	return lv
}

// 引理一（良定义）：sigma 是对合，且把合法状态映到合法状态。
// 对自镜像关卡，镜像状态仍在同一关卡的状态空间里。
func TestMirrorMapsLegalToLegal(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	for i := 0; i < 50; i++ {
		lv := parse(t, levelgen.Random(rng, 7, 7, 3, true))
		if !SelfMirror(lv) {
			t.Fatal("生成的对称关卡应判定为自镜像")
		}
		// sigma 是对合。
		for r := 0; r < lv.Rows; r++ {
			for c := 0; c < lv.Cols; c++ {
				p := model.Pos{R: r, C: c}
				if Flip(lv, Flip(lv, p)) != p {
					t.Fatal("sigma 应满足 sigma.sigma = id")
				}
			}
		}
		// 随机游走产生合法状态，检查镜像仍合法。
		boxes := make([][2]int, len(lv.Boxes))
		for j, b := range lv.Boxes {
			boxes[j] = [2]int{b.R, b.C}
		}
		player := lv.Player
		for step := 0; step < 200; step++ {
			mp := Flip(lv, player)
			if lv.Walls[mp] {
				t.Fatalf("镜像玩家落墙: %v", mp)
			}
			for _, b := range Boxes(lv, boxes) {
				if lv.Walls[model.Pos{R: b[0], C: b[1]}] {
					t.Fatalf("镜像箱子落墙: %v", b)
				}
			}
			// 规范化键在镜像下不变：canon(s) = canon(sigma s)。
			a := Canon(lv, true, player, boxes)
			b := Canon(lv, true, Flip(lv, player), Boxes(lv, boxes))
			if a != b {
				t.Fatal("镜像等价状态的规范键应相同")
			}
			// 随机走一步（不推箱的合法走法）。
			ns := grid.Neighbors(lv, player)
			if len(ns) == 0 {
				break
			}
			player = ns[rng.Intn(len(ns))]
		}
	}
}

// 引理二：等价类大小只能是 1 或 2。
// 群 {id, sigma} 阶为 2，由轨道-稳定子定理轨道大小整除 2。
func TestOrbitSizeOneOrTwo(t *testing.T) {
	rng := rand.New(rand.NewSource(11))
	seen2 := false
	for i := 0; i < 50; i++ {
		lv := parse(t, levelgen.Random(rng, 7, 7, 2, true))
		boxes := make([][2]int, len(lv.Boxes))
		for j, b := range lv.Boxes {
			boxes[j] = [2]int{b.R, b.C}
		}
		// sigma 是对合：再镜像一次应还原，故轨道至多两个元素。
		mm := Boxes(lv, Boxes(lv, boxes))
		if Canon(lv, false, lv.Player, boxes) != Canon(lv, false, lv.Player, mm) {
			t.Fatal("sigma.sigma 应等于恒等")
		}
		mp := Flip(lv, lv.Player)
		mb := Boxes(lv, boxes)
		// 轨道大小为 1 当且仅当 sigma(s) = s，否则恰为 2。
		if mp == lv.Player && Canon(lv, false, lv.Player, boxes) == Canon(lv, false, mp, mb) {
			continue // 大小 1
		}
		seen2 = true
	}
	if !seen2 {
		t.Fatal("应观察到大小为 2 的轨道")
	}
}

// 非自镜像关卡的镜像落在另一关的状态空间，类退化为单点：
// 规范键必须等于状态自身编码，即压缩比恒为 1。
func TestNonSelfMirrorNoCompression(t *testing.T) {
	rng := rand.New(rand.NewSource(13))
	for i := 0; i < 50; i++ {
		lv := parse(t, levelgen.Random(rng, 7, 7, 3, false))
		if SelfMirror(lv) {
			continue
		}
		boxes := make([][2]int, len(lv.Boxes))
		for j, b := range lv.Boxes {
			boxes[j] = [2]int{b.R, b.C}
		}
		if Canon(lv, false, lv.Player, boxes) == Canon(lv, true, lv.Player, boxes) &&
			Canon(lv, true, lv.Player, boxes) != Canon(lv, true, Flip(lv, lv.Player), Boxes(lv, boxes)) {
			t.Fatal("非自镜像关卡不应合并不同状态")
		}
	}
}
