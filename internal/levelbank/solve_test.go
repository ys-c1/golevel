package levelbank

import (
	"testing"

	"golevel/internal/search"
)

// TestGroupsSolvable 保证四组基准关卡都可解，避免拿死关做对称性统计。
func TestGroupsSolvable(t *testing.T) {
	for _, g := range Groups() {
		res, err := search.Solve(g.Level)
		if err != nil {
			t.Fatalf("%s 不可解: %v", g.Key, err)
		}
		t.Logf("%s 最少推动 %d", g.Key, res.Pushes)
	}
}
