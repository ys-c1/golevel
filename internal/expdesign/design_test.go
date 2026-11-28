package expdesign

import "testing"

// TestSeedsDisjoint 两尺寸的种子范围必须不相交，否则跨尺寸比较会
// 共用随机数流。
func TestSeedsDisjoint(t *testing.T) {
	seen := map[int64]string{}
	for _, s := range SeedS {
		seen[s] = "S"
	}
	for _, s := range SeedL {
		if prev, ok := seen[s]; ok {
			t.Fatalf("种子 %d 同时用于 %s 与 L", s, prev)
		}
		seen[s] = "L"
	}
	if len(seen) != 8 {
		t.Fatalf("应有 8 个互不相同的种子，得到 %d", len(seen))
	}
}

// TestOnlySizeVaries S 与 L 除 W、H 外参数完全一致，保证尺寸是唯一变量。
func TestOnlySizeVaries(t *testing.T) {
	s, l := SSize, LSize
	s.W, s.H = l.W, l.H
	if s != l {
		t.Fatalf("除尺寸外参数不一致: %+v vs %+v", SSize, LSize)
	}
	if SSize.W == LSize.W || SSize.H == LSize.H {
		t.Fatal("两种尺寸应不同")
	}
}

func TestCellsCoverage(t *testing.T) {
	cells := Cells(250)
	if len(cells) != 8 {
		t.Fatalf("应有 8 个单元，得到 %d", len(cells))
	}
	for _, c := range cells {
		if c.Count < 200 {
			t.Fatalf("每格至少 200 关：%+v", c)
		}
		if c.Spec.W <= 0 || c.Spec.H <= 0 {
			t.Fatalf("尺寸无效: %+v", c)
		}
	}
}
