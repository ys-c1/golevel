package levelgen

// NamedSpec 是带标签的生成参数，供测试与实验共用。
type NamedSpec struct {
	Name string
	Spec
}

// DefaultSpecs 返回实验用的两种尺寸。S 与 L 只在尺寸上不同，箱子数、
// 内墙密度、贴墙间距都相同，从而尺寸成为唯一变量。
func DefaultSpecs() []NamedSpec {
	return []NamedSpec{
		{Name: "S", Spec: Spec{W: 9, H: 6, Boxes: 3, WallP: 0.15, Clearance: 1}},
		{Name: "L", Spec: Spec{W: 13, H: 8, Boxes: 3, WallP: 0.15, Clearance: 1}},
	}
}
