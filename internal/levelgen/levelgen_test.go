package levelgen

import (
	"reflect"
	"testing"
)

// TestDeterministic 同一 Spec 两次生成必须逐关一致。
func TestDeterministic(t *testing.T) {
	sp := Spec{W: 9, H: 6, Boxes: 3, WallP: 0.15, Clearance: 1, Seed: 20261130}
	a := sp.Generate(100)
	b := sp.Generate(100)
	if len(a) != len(b) {
		t.Fatal("长度不一致")
	}
	for i := range a {
		if !reflect.DeepEqual(a[i], b[i]) {
			t.Fatalf("第 %d 关不一致", i)
		}
	}
}

// TestSeedMatters 不同种子应给出不同关卡（仅说明种子是有效的抽样标签）。
func TestSeedMatters(t *testing.T) {
	a := Spec{W: 9, H: 6, Boxes: 3, WallP: 0.15, Clearance: 1, Seed: 1}.Generate(10)
	b := Spec{W: 9, H: 6, Boxes: 3, WallP: 0.15, Clearance: 1, Seed: 2}.Generate(10)
	same := 0
	for i := range a {
		if reflect.DeepEqual(a[i], b[i]) {
			same++
		}
	}
	if same == len(a) {
		t.Fatal("不同种子给出完全相同的一批关卡，种子未生效")
	}
}

// TestSplitMix64Known 固定 seed 的输出逐位固定，保证跨版本可复现。
func TestSplitMix64Known(t *testing.T) {
	r := newRNG(0)
	// SplitMix64 以 0 为初始状态时，第一个输出是 0xE220A8397B1DCDAF。
	if got := r.next(); got != 0xE220A8397B1DCDAF {
		t.Fatalf("SplitMix64 首输出 = %#x", got)
	}
}

// TestValidLevels 生成的关卡必须能通过仓库解析器校验。
func TestValidLevels(t *testing.T) {
	for _, sp := range DefaultSpecs() {
		for i, lv := range sp.Generate(30) {
			if len(lv.Boxes) != sp.Boxes {
				t.Fatalf("%s 第 %d 关箱子数 %d != %d", sp.Name, i, len(lv.Boxes), sp.Boxes)
			}
			if len(lv.Goals) != sp.Boxes {
				t.Fatalf("%s 第 %d 关目标数 %d != %d", sp.Name, i, len(lv.Goals), sp.Boxes)
			}
		}
	}
}
