package pushsolve

import (
	"testing"

	"golevel/internal/grid"
	"golevel/internal/model"
)

func mustParse(t *testing.T, s string) *model.Level {
	t.Helper()
	lv, err := grid.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return lv
}

func TestKnownLevels(t *testing.T) {
	cases := []struct {
		name string
		text string
		want Result
	}{
		{"一步可解", "#####\n#@$.#\n#####\n", Solvable},
		{"墙角死锁", "#####\n#@$ #\n#  .#\n#####\n", Unsolvable},
		{"开阔房间", "######\n#    #\n#@$ .#\n#    #\n######\n", Solvable},
		{"两箱互换", "########\n# .$ $. #\n#   @    #\n########\n", Solvable},
		{"两箱各自就位", "######\n#*@* #\n######\n", Solvable},
	}
	for _, c := range cases {
		if got := Solve(mustParse(t, c.text)); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}

func TestInputNotMutated(t *testing.T) {
	lv := mustParse(t, "######\n#    #\n#@$.#\n#    #\n######\n")
	before := len(lv.Boxes)
	_ = Solve(lv)
	if len(lv.Boxes) != before {
		t.Fatal("Solve 不应修改关卡")
	}
}
