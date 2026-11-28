package symmetry

import (
	"testing"

	"golevel/internal/grid"
)

func stabSize(t *testing.T, text string) int {
	t.Helper()
	lv, err := grid.Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	return len(Stabilizer(lv))
}

func TestStabilizerAsymmetric(t *testing.T) {
	if n := stabSize(t, "########\n#*.    #\n#@#$   #\n#      #\n########\n"); n != 1 {
		t.Fatalf("非对称关卡稳定子应为 1, 得 %d", n)
	}
}

func TestStabilizerSymmetricTwoBox(t *testing.T) {
	// 上下、左右两个反射都保持关卡，稳定子为 Klein 四元群。
	if n := stabSize(t, "#####\n# . #\n# $ #\n# @ #\n# $ #\n# . #\n#####\n"); n != 4 {
		t.Fatalf("稳定子应为 4, 得 %d", n)
	}
}

func TestStabilizerSymmetricThreeBox(t *testing.T) {
	if n := stabSize(t, "#####\n#...#\n#$$$#\n# @ #\n#####\n"); n != 2 {
		t.Fatalf("稳定子应为 2, 得 %d", n)
	}
}
