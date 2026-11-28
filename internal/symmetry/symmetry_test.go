package symmetry

import (
	"testing"

	"golevel/internal/grid"
	"golevel/internal/model"
)

func mustParse(t *testing.T, text string) *model.Level {
	t.Helper()
	lv, err := grid.Parse(text)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	return lv
}

func TestMirrorLetter(t *testing.T) {
	cases := map[byte]byte{'l': 'r', 'r': 'l', 'u': 'u', 'd': 'd'}
	for in, want := range cases {
		if got := MirrorLetter(in); got != want {
			t.Fatalf("MirrorLetter(%q)=%q, 期望 %q", in, got, want)
		}
	}
}

func TestMirrorPath(t *testing.T) {
	got := MirrorPath([]string{"u", "l", "d", "r", "r"})
	want := []string{"u", "r", "d", "l", "l"}
	if len(got) != len(want) {
		t.Fatalf("长度不一致: %v vs %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("位置 %d: %q != %q, 全序列 %v", i, got[i], want[i], got)
		}
	}
}

func TestMirrorInvolution(t *testing.T) {
	lv := mustParse(t, "######\n#    #\n# @$.#\n#    #\n######\n")
	back := Mirror(Mirror(lv))
	if grid.Format(back) != grid.Format(lv) {
		t.Fatal("镜像两次应还原原关卡")
	}
}

func TestSymmetric(t *testing.T) {
	asym := mustParse(t, "######\n#    #\n# @$.#\n#    #\n######\n")
	if Symmetric(asym) {
		t.Fatal("箱子在左、目标在右，关卡不应左右自对称")
	}
	sym := mustParse(t, "#######\n#     #\n#  @  #\n#  $  #\n#  .  #\n#     #\n#######\n")
	if !Symmetric(sym) {
		t.Fatal("该关卡左右镜像后应逐格相同")
	}
}

func TestCanonicalPairSharesKey(t *testing.T) {
	lv := mustParse(t, "######\n#    #\n# @$.#\n#    #\n######\n")
	k1, o1 := Canonical(lv)
	k2, o2 := Canonical(Mirror(lv))
	if k1 != k2 {
		t.Fatal("镜像对应规范化为同一哈希键")
	}
	if o1 == o2 {
		t.Fatal("镜像对的方向位应相反")
	}
}
