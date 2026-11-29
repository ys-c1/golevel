package generator

import (
	"testing"

	"golevel/internal/grid"
	"golevel/internal/model"
)

// forwardPushes 独立模拟正推：从 st 出发枚举所有“一次推动”可达的状态，
// 不依赖 ReverseMoves，用于验证倒推边与正推边严格互逆。
func forwardPushes(b *Board, st model.State) []model.State {
	boxSet := map[model.Pos]bool{}
	for _, x := range st.Boxes {
		boxSet[model.Pos{R: x[0], C: x[1]}] = true
	}
	comp := b.reachable(st.Player, st.Boxes)
	out := make([]model.State, 0)
	for _, x := range st.Boxes {
		bx := model.Pos{R: x[0], C: x[1]}
		for _, f := range dirs {
			stand := model.Pos{R: bx.R - f[0], C: bx.C - f[1]} // 推前玩家站位
			to := model.Pos{R: bx.R + f[0], C: bx.C + f[1]}    // 箱子落点
			if !comp[stand] {
				continue
			}
			if !b.free(to, boxSet) {
				continue
			}
			next := make([][2]int, 0, len(st.Boxes))
			for _, y := range st.Boxes {
				if y[0] == bx.R && y[1] == bx.C {
					continue
				}
				next = append(next, y)
			}
			next = append(next, [2]int{to.R, to.C})
			next = sortedBoxes(next)
			out = append(out, model.State{Player: bx, Boxes: next}) // 推后玩家落在原箱位
		}
	}
	return out
}

// sameState 按推动图的状态等价类比较：箱子布局相同，且玩家可达区域相同。
// 同一箱子布局下玩家可在连通域内任意走动，精确坐标不同不代表状态不同。
func sameState(b *Board, a, c model.State) bool {
	if len(a.Boxes) != len(c.Boxes) {
		return false
	}
	am := map[model.Pos]bool{}
	for _, x := range a.Boxes {
		am[model.Pos{R: x[0], C: x[1]}] = true
	}
	for _, x := range c.Boxes {
		if !am[model.Pos{R: x[0], C: x[1]}] {
			return false
		}
	}
	ca := b.reachable(a.Player, a.Boxes)
	cc := b.reachable(c.Player, c.Boxes)
	if len(ca) != len(cc) {
		return false
	}
	for p := range ca {
		if !cc[p] {
			return false
		}
	}
	return true
}

func TestSolvedIsZeroDistance(t *testing.T) {
	b, err := ParseBoard(DefaultBoard)
	if err != nil {
		t.Fatal(err)
	}
	st := b.Solved()
	// 玩家与箱子不得重叠。
	for _, x := range st.Boxes {
		if st.Player == (model.Pos{R: x[0], C: x[1]}) {
			t.Fatal("通关态玩家与箱子重叠")
		}
	}
	if d, ok := b.PushDistance(st); !ok || d != 0 {
		t.Fatalf("通关态距离应为 0，实际 d=%d ok=%v", d, ok)
	}
}

// 核心不变量一：每条倒推边都必须是某条正推边的逆。
func TestReverseEdgeIsValidForwardPush(t *testing.T) {
	b, err := ParseBoard(DefaultBoard)
	if err != nil {
		t.Fatal(err)
	}
	// 从通关态逐层枚举，覆盖前若干层的全部状态。
	frontier := []model.State{b.Solved()}
	seen := map[string]bool{}
	for depth := 0; depth < 6 && len(frontier) > 0; depth++ {
		var next []model.State
		for _, st := range frontier {
			for _, prev := range b.ReverseMoves(st) {
				// prev 必须能通过恰好一次正推回到 st（按状态等价类比较）。
				hit := false
				for _, fwd := range forwardPushes(b, prev) {
					if sameState(b, fwd, st) {
						hit = true
						break
					}
				}
				if !hit {
					t.Fatalf("depth=%d 倒推边 %+v -> %+v 找不到对应正推边", depth, prev, st)
				}
				k := b.stateKey(prev.Boxes, b.reachable(prev.Player, prev.Boxes))
				if !seen[k] {
					seen[k] = true
					next = append(next, prev)
				}
			}
		}
		frontier = next
	}
}

// 核心不变量二：倒推 n 步得到的关卡，其最优推动次数 d* 满足 0 < d* ≤ n。
func TestReverseThenSolveWithinSteps(t *testing.T) {
	b, err := ParseBoard(DefaultBoard)
	if err != nil {
		t.Fatal(err)
	}
	for n := 1; n <= 25; n++ {
		// 随机游走可能走进倒推死胡同（该状态没有可继续倒推的边），换种子重抽。
		var st model.State
		var err error
		for seed := int64(1000 + n); ; seed++ {
			st, err = New(b, seed).Generate(n)
			if err == nil {
				break
			}
			if seed > int64(1000+n+50) {
				t.Fatalf("n=%d 反复生成失败: %v", n, err)
			}
		}
		lv := b.Level(st)
		if _, err := grid.Parse(grid.Format(lv)); err != nil {
			t.Fatalf("n=%d 关卡无法往返解析: %v", n, err)
		}
		// 以按连通域归并的推动图 BFS（PushDistance）为权威求最优推动次数。
		// 注意 internal/search 的 BFS 把玩家精确坐标编入状态键、未按玩家连通域归并，
		// 会把同一推动状态的不同玩家位置割裂成多个节点，可能给出次优解，故此处不采用。
		d, ok := b.PushDistance(st)
		if !ok {
			t.Fatalf("n=%d PushDistance 判为无解", n)
		}
		if d == 0 {
			t.Fatalf("n=%d 倒推 %d 步不应得到通关态本身", n, n)
		}
		if d > n {
			t.Fatalf("n=%d 最优距离 %d 超过倒推步数", n, d)
		}
	}
}

// 大量关卡逐一验证“必可解”。
func TestAllGeneratedSolvable(t *testing.T) {
	b, err := ParseBoard(DefaultBoard)
	if err != nil {
		t.Fatal(err)
	}
	g := New(b, 7)
	for i := 0; i < 300; i++ {
		n := 1 + g.rng.Intn(20)
		st, err := g.Generate(n)
		if err != nil {
			// 走入倒推死胡同：跳过该次抽样，不影响“生成出的关卡必可解”结论。
			continue
		}
		if _, ok := b.PushDistance(st); !ok {
			t.Fatalf("第 %d 个关卡（n=%d）无解", i, n)
		}
	}
}

// 覆盖率实验要在“全部合法状态”上均匀抽样，先确认随机状态可被求解器正确判无解。
func TestPushDistanceDetectsUnsolvable(t *testing.T) {
	b, err := ParseBoard(DefaultBoard)
	if err != nil {
		t.Fatal(err)
	}
	// 把箱子放进非目标角落 (6,6)（下方、右方均为外墙），必无解。
	st := model.State{
		Player: model.Pos{R: 2, C: 2},
		Boxes: [][2]int{
			{6, 6}, // 角落死锁位，非目标
			{3, 3},
			{3, 4},
		},
	}
	if _, ok := b.PushDistance(st); ok {
		t.Fatal("角落死锁布局应判无解")
	}
}

func TestRejectsBoardWithoutGoal(t *testing.T) {
	if _, err := ParseBoard("###\n# #\n###\n"); err == nil {
		t.Fatal("无目标棋盘应报错")
	}
}
