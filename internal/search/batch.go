package search

import (
	"golevel/internal/grid"
	"golevel/internal/model"
	"golevel/internal/symmetry"
)

// BatchStats 汇总一批关卡在规范化镜像缓存下的求解情况。
type BatchStats struct {
	Levels   int // 批内关卡数
	CacheHit int // 命中规范化缓存（由镜像对合并免算）的关卡数
	Explored int // 实际搜索累计入队状态数；命中缓存的关卡贡献 0
}

// canonicalEntry 是规范形关卡的求解缓存项。
type canonicalEntry struct {
	canonical *model.Level
	result    Result
	explored  int
}

// CanonicalBatch 按左右镜像的规范形合并重复关卡。
//
// 缓存键是 symmetry.Canonical 返回的规范化关卡文本（按规范形重新
// 哈希）：同一镜像对 {L, m(L)} 文本不同但规范形相同，因此第二次
// 命中缓存，不再搜索；解出的移动序列按左右对调还原到当前关卡方向。
type CanonicalBatch struct {
	cache map[string]canonicalEntry
	stats BatchStats
}

// NewCanonicalBatch 创建空的批求解器。
func NewCanonicalBatch() *CanonicalBatch {
	return &CanonicalBatch{cache: map[string]canonicalEntry{}}
}

// Solve 求解一个关卡；与其镜像等价的关卡此前解过时直接复用。
func (b *CanonicalBatch) Solve(lv *model.Level) (Result, error) {
	b.stats.Levels++
	text, orient := symmetry.Canonical(lv)
	if e, ok := b.cache[text]; ok {
		b.stats.CacheHit++
		res := e.result
		// 规范形与当前关卡方向相反时，序列逐字母左右对调。
		if orient == 1 {
			res.Path = symmetry.MirrorPath(res.Path)
		}
		return res, nil
	}
	canonical, err := grid.Parse(text)
	if err != nil {
		return Result{}, err
	}
	res, st, err := SolveWithStats(canonical)
	if err != nil {
		return Result{}, err
	}
	b.cache[text] = canonicalEntry{canonical: canonical, result: res, explored: st.Explored}
	b.stats.Explored += st.Explored
	// 返回给调用方的路径方向必须对应当前关卡。
	if orient == 1 {
		res.Path = symmetry.MirrorPath(res.Path)
	}
	return res, nil
}

// Stats 返回当前累计的批统计。
func (b *CanonicalBatch) Stats() BatchStats {
	return b.stats
}
