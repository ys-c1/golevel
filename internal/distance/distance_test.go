package distance

import (
	"testing"

	"golevel/internal/solutions"
)

func seq(pushes ...solutions.Push) []solutions.Push { return pushes }

func TestEditDistance(t *testing.T) {
	a := seq(solutions.Push{FromR: 2, FromC: 1, ToR: 1, ToC: 1},
		solutions.Push{FromR: 2, FromC: 2, ToR: 1, ToC: 2})
	b := seq(solutions.Push{FromR: 2, FromC: 2, ToR: 1, ToC: 2},
		solutions.Push{FromR: 2, FromC: 1, ToR: 1, ToC: 1})
	if d := Edit(a, a); d != 0 {
		t.Fatalf("自距离应为 0, 得 %d", d)
	}
	if d := Edit(a, b); d != 2 {
		t.Fatalf("交换两推应距离 2, 得 %d", d)
	}
	if Edit(a, b) != Edit(b, a) {
		t.Fatal("距离应对称")
	}
}

func TestEditTriangleInequality(t *testing.T) {
	p1 := solutions.Push{FromR: 1, ToR: 0}
	p2 := solutions.Push{FromR: 2, ToR: 1}
	p3 := solutions.Push{FromR: 3, ToR: 2}
	a := seq(p1, p2, p3)
	b := seq(p3, p2, p1)
	c := seq(p2, p1, p3)
	if Edit(a, b) > Edit(a, c)+Edit(c, b) {
		t.Fatal("应满足三角不等式")
	}
}

func TestDiameter(t *testing.T) {
	p1 := solutions.Push{FromR: 1, ToR: 0}
	p2 := solutions.Push{FromR: 2, ToR: 1}
	if d := Diameter(nil); d != 0 {
		t.Fatalf("空集直径应为 0, 得 %d", d)
	}
	if d := Diameter([][]solutions.Push{seq(p1, p2)}); d != 0 {
		t.Fatalf("单解直径应为 0, 得 %d", d)
	}
	sols := [][]solutions.Push{seq(p1, p2), seq(p2, p1)}
	if d := Diameter(sols); d != 2 {
		t.Fatalf("两解直径应为 2, 得 %d", d)
	}
}
