package solutions

import (
	"testing"

	"golevel/internal/grid"
)

func enumerate(t *testing.T, text string) (int, int) {
	t.Helper()
	lv, err := grid.Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	l, sols, truncated, err := Enumerate(lv, 100000)
	if err != nil {
		t.Fatal(err)
	}
	if truncated {
		t.Fatal("解数不应被截断")
	}
	return l, len(sols)
}

func TestEnumerateUniqueSolution(t *testing.T) {
	// 2 箱非对称：一箱在目标上不可动，另一箱路径唯一。
	l, n := enumerate(t, "########\n#*.    #\n#@#$   #\n#      #\n########\n")
	if l != 2 || n != 1 {
		t.Fatalf("L=%d N=%d, 期望 L=2 N=1", l, n)
	}
}

func TestEnumerateSymmetricTwoBox(t *testing.T) {
	// 2 箱上下对称：两个推动可交换顺序。
	l, n := enumerate(t, "#####\n# . #\n# $ #\n# @ #\n# $ #\n# . #\n#####\n")
	if l != 2 || n != 2 {
		t.Fatalf("L=%d N=%d, 期望 L=2 N=2", l, n)
	}
}

func TestEnumerateSymmetricThreeBox(t *testing.T) {
	// 3 箱左右对称：三个推动的全排列。
	l, n := enumerate(t, "#####\n#...#\n#$$$#\n# @ #\n#####\n")
	if l != 3 || n != 6 {
		t.Fatalf("L=%d N=%d, 期望 L=3 N=6", l, n)
	}
}

func TestEnumerateFiltersLongerSolutions(t *testing.T) {
	// 同一场景存在更长解，但只应保留推动数最优的解。
	lv, err := grid.Parse("#####\n#...#\n#$$$#\n# @ #\n#####\n")
	if err != nil {
		t.Fatal(err)
	}
	l, sols, _, err := Enumerate(lv, 100000)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range sols {
		if len(s) != l {
			t.Fatalf("混入了推动数 %d 的解，最优为 %d", len(s), l)
		}
	}
}
