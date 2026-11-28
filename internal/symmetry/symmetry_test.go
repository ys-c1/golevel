package symmetry_test

import (
	"math/rand"
	"strings"
	"testing"

	"golevel/internal/grid"
	"golevel/internal/levelbank"
	"golevel/internal/model"
	"golevel/internal/symmetry"
)

// permOf 把变换在 n×n 网格上的作用写成点集上的置换。
func permOf(t symmetry.Transform, n int) [][2]int {
	out := make([][2]int, n*n)
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			q, rows, cols := symmetry.MapPos(t, n, n, model.Pos{R: r, C: c})
			if rows != n || cols != n {
				panic("方形网格的变换不应改变行列")
			}
			out[r*n+c] = [2]int{q.R, q.C}
		}
	}
	return out
}

// TestEightDistinctPermutations 验证 8 个变换两两不同，且每个都是网格的置换。
func TestEightDistinctPermutations(t *testing.T) {
	const n = 5
	perms := make([][][2]int, len(symmetry.All))
	for i, tr := range symmetry.All {
		perms[i] = permOf(tr, n)
		seen := make(map[[2]int]bool, n*n)
		for _, q := range perms[i] {
			if q[0] < 0 || q[0] >= n || q[1] < 0 || q[1] >= n {
				t.Fatalf("%v 把格点映出了棋盘: %v", tr, q)
			}
			if seen[q] {
				t.Fatalf("%v 不是单射: %v 出现两次", tr, q)
			}
			seen[q] = true
		}
	}
	for i := range perms {
		for j := i + 1; j < len(perms); j++ {
			same := true
			for k := range perms[i] {
				if perms[i][k] != perms[j][k] {
					same = false
					break
				}
			}
			if same {
				t.Fatalf("%v 与 %v 作用相同", symmetry.All[i], symmetry.All[j])
			}
		}
	}
}

// TestGroupAxioms 在点集置换上验证封闭性、恒等元与逆元，确认 8 个变换构成群。
func TestGroupAxioms(t *testing.T) {
	const n = 5
	perms := make([][][2]int, len(symmetry.All))
	index := make(map[symmetry.Transform]int, len(symmetry.All))
	for i, tr := range symmetry.All {
		perms[i] = permOf(tr, n)
		index[tr] = i
	}

	// 恒等元。
	id := index[symmetry.Identity]
	for k := 0; k < n*n; k++ {
		r, c := k/n, k%n
		if perms[id][k] != [2]int{r, c} {
			t.Fatalf("恒等元不是恒等映射: %v", perms[id][k])
		}
	}

	// 封闭性：先作用 b 再作用 a，结果必须是 All 中的某个变换。
	compose := func(a, b int) (int, bool) {
		comp := make([][2]int, n*n)
		for k := 0; k < n*n; k++ {
			q := perms[b][k]
			comp[k] = perms[a][q[0]*n+q[1]]
		}
		for i := range perms {
			same := true
			for k := 0; k < n*n; k++ {
				if perms[i][k] != comp[k] {
					same = false
					break
				}
			}
			if same {
				return i, true
			}
		}
		return 0, false
	}
	for i := range perms {
		for j := range perms {
			if _, ok := compose(i, j); !ok {
				t.Fatalf("%v ∘ %v 不在变换集中，封闭性失败", symmetry.All[i], symmetry.All[j])
			}
		}
	}

	// 每个元素都有逆元（从而构成群）。
	for i := range perms {
		hasInv := false
		for j := range perms {
			if c, _ := compose(i, j); c == index[symmetry.Identity] {
				hasInv = true
				break
			}
		}
		if !hasInv {
			t.Fatalf("%v 没有逆元", symmetry.All[i])
		}
	}

	// rot90 的阶为 4，rot180 的阶为 2。
	order := func(i int) int {
		cur := index[symmetry.Identity]
		for k := 1; k <= 8; k++ {
			cur, _ = compose(i, cur)
			if cur == index[symmetry.Identity] {
				return k
			}
		}
		return -1
	}
	if got := order(index[symmetry.Rot90]); got != 4 {
		t.Fatalf("rot90 的阶应为 4，实得 %d", got)
	}
	if got := order(index[symmetry.Rot180]); got != 2 {
		t.Fatalf("rot180 的阶应为 2，实得 %d", got)
	}
}

// TestOrbitStabilizerOnGroups 核对四组基准关卡：|Orbit|·|Stab| = 8。
func TestOrbitStabilizerOnGroups(t *testing.T) {
	for _, g := range levelbank.Groups() {
		stab := len(symmetry.Stabilizer(g.Level))
		orbit := symmetry.OrbitSize(g.Level)
		if orbit*stab != len(symmetry.All) {
			t.Fatalf("%s: |Orbit|·|Stab| = %d·%d = %d，应为 8", g.Key, orbit, stab, orbit*stab)
		}
		if stab != g.ExpectStab || orbit != g.ExpectOrbit {
			t.Fatalf("%s: 设计稳定子/轨道 = %d/%d，实测 = %d/%d",
				g.Key, g.ExpectStab, g.ExpectOrbit, stab, orbit)
		}
	}
}

// TestFiberSizeEqualsStabilizer 验证每个不同像恰好被 |Stab| 个变换产生。
func TestFiberSizeEqualsStabilizer(t *testing.T) {
	for _, g := range levelbank.Groups() {
		fiber := map[string]int{}
		for _, tr := range symmetry.All {
			fiber[symmetry.Key(symmetry.Apply(g.Level, tr))]++
		}
		stab := len(symmetry.Stabilizer(g.Level))
		for k, n := range fiber {
			if n != stab {
				t.Fatalf("%s: 某个不同像出现 %d 次，稳定子大小 %d", g.Key, n, stab)
			}
			_ = k
		}
		if len(fiber) != 8/stab {
			t.Fatalf("%s: 不同像 %d 个，应为 8/%d", g.Key, len(fiber), stab)
		}
	}
}

// TestOrbitStabilizerRandom 在随机方形关卡上验证定理不是巧合。
func TestOrbitStabilizerRandom(t *testing.T) {
	rng := rand.New(rand.NewSource(20261129))
	const n = 6
	for iter := 0; iter < 300; iter++ {
		lv := &model.Level{Rows: n, Cols: n, Walls: map[model.Pos]bool{}, Goals: map[model.Pos]bool{}}
		for r := 0; r < n; r++ {
			for c := 0; c < n; c++ {
				if r == 0 || c == 0 || r == n-1 || c == n-1 {
					lv.Walls[model.Pos{R: r, C: c}] = true
					continue
				}
				if rng.Intn(4) == 0 {
					lv.Walls[model.Pos{R: r, C: c}] = true
				}
			}
		}
		// 随机放 2 个箱子和 2 个目标，玩家随机落在一个空格。
		floor := make([]model.Pos, 0, n*n)
		for r := 1; r < n-1; r++ {
			for c := 1; c < n-1; c++ {
				p := model.Pos{R: r, C: c}
				if !lv.Walls[p] {
					floor = append(floor, p)
				}
			}
		}
		if len(floor) < 5 {
			continue
		}
		perm := rng.Perm(len(floor))
		lv.Boxes = []model.Pos{floor[perm[0]], floor[perm[1]]}
		lv.Goals = map[model.Pos]bool{floor[perm[2]]: true, floor[perm[3]]: true}
		lv.Player = floor[perm[4]]
		stab := len(symmetry.Stabilizer(lv))
		orbit := symmetry.OrbitSize(lv)
		if orbit*stab != 8 {
			t.Fatalf("随机样本 %d: |Orbit|·|Stab| = %d·%d ≠ 8", iter, orbit, stab)
		}
	}
}

// TestCanonicalInvariant 验证同一轨道上的关卡规范编码相同。
func TestCanonicalInvariant(t *testing.T) {
	for _, g := range levelbank.Groups() {
		want := symmetry.Canonical(g.Level)
		for _, tr := range symmetry.All {
			if got := symmetry.Canonical(symmetry.Apply(g.Level, tr)); got != want {
				t.Fatalf("%s: 变换 %v 后规范编码变了", g.Key, tr)
			}
		}
	}
}

// TestMirrorOnlyMissesRotations 固化“只验镜像”的漏算结论。
func TestMirrorOnlyMissesRotations(t *testing.T) {
	wantMissing := map[string][]symmetry.Transform{
		"A": nil,
		"B": nil, // B 的对称恰好是一个镜像，只验镜像不会漏
		"C": {symmetry.Rot90, symmetry.Rot180, symmetry.Rot270},
		"D": {symmetry.Rot90, symmetry.Rot180, symmetry.Rot270},
	}
	for _, g := range levelbank.Groups() {
		inMirror := map[symmetry.Transform]bool{}
		for _, tr := range symmetry.MirrorsOnly {
			inMirror[tr] = true
		}
		var got []symmetry.Transform
		for _, tr := range symmetry.Stabilizer(g.Level) {
			if !inMirror[tr] {
				got = append(got, tr)
			}
		}
		want := wantMissing[g.Key]
		if len(got) != len(want) {
			t.Fatalf("%s: 漏掉 %v，预期 %v", g.Key, got, want)
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("%s: 漏掉 %v，预期 %v", g.Key, got, want)
			}
		}
	}
}

// TestRotationOnlyMissesMirrors 固化“只验旋转”的漏算结论。
func TestRotationOnlyMissesMirrors(t *testing.T) {
	for _, g := range levelbank.Groups() {
		inRot := map[symmetry.Transform]bool{}
		for _, tr := range symmetry.RotationsOnly {
			inRot[tr] = true
		}
		var got []symmetry.Transform
		for _, tr := range symmetry.Stabilizer(g.Level) {
			if !inRot[tr] {
				got = append(got, tr)
			}
		}
		switch g.Key {
		case "D":
			if len(got) != 4 {
				t.Fatalf("D 组只验旋转应漏掉 4 个镜像，实得 %v", got)
			}
		case "B":
			if len(got) != 1 || got[0] != symmetry.MirrorLR {
				t.Fatalf("B 组只验旋转应漏掉 mirror-LR，实得 %v", got)
			}
		default:
			if len(got) != 0 {
				t.Fatalf("%s 组只验旋转不应漏项，实得 %v", g.Key, got)
			}
		}
	}
}

// TestDedupDifferenceIsZero 理论比例与逐副本实测比例应完全一致。
func TestDedupDifferenceIsZero(t *testing.T) {
	groups := levelbank.Groups()
	copies, distinct := 0, 0
	sumInvStab := 0.0
	for _, g := range groups {
		copies += len(symmetry.All)
		distinct += symmetry.OrbitSize(g.Level)
		sumInvStab += 1 / float64(len(symmetry.Stabilizer(g.Level)))
	}
	predicted := 1 - sumInvStab/float64(len(groups))
	measured := 1 - float64(distinct)/float64(copies)
	if predicted != measured {
		t.Fatalf("理论 %.12f ≠ 实测 %.12f", predicted, measured)
	}
	// 四组平均 0.53125；17/32 精确相等。
	if measured != 17.0/32.0 {
		t.Fatalf("实测应恰为 17/32，实得 %.12f", measured)
	}
}

// TestBurnsideCorpus 在“四组各 8 个变换副本”的题库上验证 Burnside 引理：
// 等价类个数 = (1/8)Σ_g |Fix(g)|，并说明它不等于“总题数 ÷ 某个稳定子大小”。
func TestBurnsideCorpus(t *testing.T) {
	groups := levelbank.Groups()
	distinct := map[string]*model.Level{}
	for _, g := range groups {
		for _, tr := range symmetry.All {
			lv := symmetry.Apply(g.Level, tr)
			distinct[symmetry.Key(lv)] = lv
		}
	}
	if len(distinct) != 15 {
		t.Fatalf("32 个副本去重后应为 15 个不同关卡，实得 %d", len(distinct))
	}
	sum := 0
	for _, tr := range symmetry.All {
		for _, lv := range distinct {
			if symmetry.Equal(symmetry.Apply(lv, tr), lv) {
				sum++
			}
		}
	}
	if sum != 32 {
		t.Fatalf("Σ|Fix(g)| 应为 32，实得 %d", sum)
	}
	if sum/8 != len(groups) {
		t.Fatalf("Burnside 等价类个数 = %d，应为 %d", sum/8, len(groups))
	}
	// 四个种子互不等价。
	canon := map[string]bool{}
	for _, g := range groups {
		canon[symmetry.Canonical(g.Level)] = true
	}
	if len(canon) != len(groups) {
		t.Fatalf("四组种子应互不等价，规范编码只有 %d 个", len(canon))
	}
}

// naiveTransform 直接用字符矩阵实现 8 个变换，作为 MapPos/Apply 的独立对照。
func naiveTransform(text string, t symmetry.Transform) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	rows := len(lines)
	cols := 0
	for _, ln := range lines {
		if len(ln) > cols {
			cols = len(ln)
		}
	}
	in := make([][]byte, rows)
	for r := range in {
		in[r] = make([]byte, cols)
		for c := range in[r] {
			in[r][c] = ' '
			if c < len(lines[r]) {
				in[r][c] = lines[r][c]
			}
		}
	}
	mapRC := func(r, c int) (int, int, int, int) {
		switch t {
		case symmetry.Identity:
			return r, c, rows, cols
		case symmetry.Rot90:
			return c, rows - 1 - r, cols, rows
		case symmetry.Rot180:
			return rows - 1 - r, cols - 1 - c, rows, cols
		case symmetry.Rot270:
			return cols - 1 - c, r, cols, rows
		case symmetry.MirrorLR:
			return r, cols - 1 - c, rows, cols
		case symmetry.MirrorTB:
			return rows - 1 - r, c, rows, cols
		case symmetry.MirrorDiag:
			return c, r, cols, rows
		case symmetry.MirrorAntiDiag:
			return cols - 1 - c, rows - 1 - r, cols, rows
		}
		panic("bad transform")
	}
	_, _, outRows, outCols := mapRC(0, 0)
	out := make([][]byte, outRows)
	for r := range out {
		out[r] = make([]byte, outCols)
		for c := range out[r] {
			out[r][c] = ' '
		}
	}
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			q := in[r][c]
			nr, nc, _, _ := mapRC(r, c)
			if q == ' ' {
				// 保留原来的空格（包括补齐的空格），其余字符直接搬运。
			}
			out[nr][nc] = q
		}
	}
	var sb strings.Builder
	for _, row := range out {
		sb.Write(row)
		sb.WriteByte('\n')
	}
	return sb.String()
}

// TestApplyMatchesNaiveText 用字符矩阵独立实现 8 个变换，逐字符核对 Apply。
func TestApplyMatchesNaiveText(t *testing.T) {
	cases := []string{
		"#########\n#       #\n#  $ $  #\n#       #\n#   @   #\n#       #\n#  . .  #\n#       #\n#########\n",
		"########\n#      #\n# $  . #\n# @    #\n#   .$ #\n#      #\n########\n",
		"#########\n#       #\n# .$  . #\n#     $ #\n#   @   #\n# $     #\n# .  $. #\n#       #\n#########\n",
	}
	for ci, text := range cases {
		lv, err := grid.Parse(text)
		if err != nil {
			t.Fatalf("case %d: %v", ci, err)
		}
		for _, tr := range symmetry.All {
			want := naiveTransform(text, tr)
			got := grid.Format(symmetry.Apply(lv, tr))
			if got != want {
				t.Fatalf("case %d %v:\n got:\n%s\nwant:\n%s", ci, tr, got, want)
			}
		}
	}
}

// TestDistinctCountViaText 用 grid.Format 的文本去重，独立核对 OrbitSize。
func TestDistinctCountViaText(t *testing.T) {
	for _, g := range levelbank.Groups() {
		texts := map[string]bool{}
		for _, tr := range symmetry.All {
			texts[grid.Format(symmetry.Apply(g.Level, tr))] = true
		}
		if len(texts) != symmetry.OrbitSize(g.Level) {
			t.Fatalf("%s: 文本去重 %d，OrbitSize %d", g.Key, len(texts), symmetry.OrbitSize(g.Level))
		}
	}
}

// TestOrbitStabilizerNonSquare 在非方形棋盘上验证轨道–稳定子定理。
// 非方形时转置类变换会交换行列，不可能固定关卡，稳定子只能落在 V4 中。
func TestOrbitStabilizerNonSquare(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	for iter := 0; iter < 200; iter++ {
		rows := 4 + rng.Intn(4) // 4..7
		cols := 4 + rng.Intn(4) // 4..7
		if rows == cols {
			cols++
		}
		lv := &model.Level{Rows: rows, Cols: cols, Walls: map[model.Pos]bool{}, Goals: map[model.Pos]bool{}}
		var floor []model.Pos
		for r := 0; r < rows; r++ {
			for c := 0; c < cols; c++ {
				if r == 0 || c == 0 || r == rows-1 || c == cols-1 || rng.Intn(5) == 0 {
					lv.Walls[model.Pos{R: r, C: c}] = true
				} else {
					floor = append(floor, model.Pos{R: r, C: c})
				}
			}
		}
		if len(floor) < 5 {
			continue
		}
		perm := rng.Perm(len(floor))
		lv.Boxes = []model.Pos{floor[perm[0]]}
		lv.Goals = map[model.Pos]bool{floor[perm[1]]: true}
		lv.Player = floor[perm[2]]
		stab := len(symmetry.Stabilizer(lv))
		orbit := symmetry.OrbitSize(lv)
		if orbit*stab != 8 {
			t.Fatalf("非方形样本 %d (%dx%d): |Orbit|·|Stab| = %d·%d ≠ 8", iter, rows, cols, orbit, stab)
		}
		for _, tr := range symmetry.Stabilizer(lv) {
			if tr == symmetry.Rot90 || tr == symmetry.Rot270 || tr == symmetry.MirrorDiag || tr == symmetry.MirrorAntiDiag {
				t.Fatalf("非方形样本 %d: 转置类变换 %v 不应固定关卡", iter, tr)
			}
		}
	}
}
