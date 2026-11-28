// Package expdesign 固定“可解率 vs 种子”实验的设计：两种尺寸、四个
// 种子块、每格样本量。把设计集中在一处，实验命令与可复现性测试共用，
// 避免两边参数漂移。
//
// 种子安排（int64，十进制）：
//
//	尺寸 S：20261130, 20261131, 20261132, 20261133（块 B1..B4）
//	尺寸 L：20261230, 20261231, 20261232, 20261233（块 B1..B4）
//
// 两种尺寸的种子范围互不相交，因此同一块号在 S 与 L 上的样本相互独立，
// 跨尺寸比较不会被同一个随机数流前缀污染。
package expdesign

import "golevel/internal/levelgen"

// SSize、LSize 是两种尺寸的生成参数。两者除 W×H 外完全一致，
// 因此尺寸是唯一变化的参数。
var (
	SSize = levelgen.Spec{W: 9, H: 6, Boxes: 3, WallP: 0.15, Clearance: 1}
	LSize = levelgen.Spec{W: 13, H: 8, Boxes: 3, WallP: 0.15, Clearance: 1}
)

// SeedS 与 SeedL 是各尺寸四个块的种子，下标 0..3 对应块 B1..B4。
var (
	SeedS = []int64{20261130, 20261131, 20261132, 20261133}
	SeedL = []int64{20261230, 20261231, 20261232, 20261233}
)

// Size 是一种命名尺寸。
type Size struct {
	Label string
	Spec  levelgen.Spec
}

// Sizes 按固定顺序返回两种尺寸。
func Sizes() []Size {
	return []Size{{"S", SSize}, {"L", LSize}}
}

// BlockSeed 返回尺寸与块号对应的种子。block 从 1 数起，取 1..4。
func BlockSeed(size string, block int) int64 {
	switch size {
	case "S":
		return SeedS[block-1]
	case "L":
		return SeedL[block-1]
	}
	panic("expdesign: 未知尺寸 " + size)
}

// Cell 是一个 (尺寸, 种子块) 单元。
type Cell struct {
	Size  string
	Block string
	Spec  levelgen.Spec
	Count int
}

// Cells 返回全部单元，顺序为尺寸优先、块号次之（S-B1..S-B4, L-B1..L-B4）。
func Cells(perCell int) []Cell {
	var out []Cell
	for _, sz := range Sizes() {
		for b := 1; b <= 4; b++ {
			sp := sz.Spec
			sp.Seed = BlockSeed(sz.Label, b)
			out = append(out, Cell{
				Size:  sz.Label,
				Block: "B" + string(rune('0'+b)),
				Spec:  sp,
				Count: perCell,
			})
		}
	}
	return out
}
