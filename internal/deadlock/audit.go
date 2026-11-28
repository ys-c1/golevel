package deadlock

// 死锁表的独立校验。
//
// 校验不读表中的位，而是把箱子固定在某一格，模拟玩家在地图上走动：若能走到
// 某个位置并把箱子推动一格，该格就是活格，否则是实测死锁格。把实测结果与表
// 逐格比对，差额即误标。
//
// 同时给出两个"只看墙"的错误做法作对照：
//   - AnyWall：只要四个邻格有一个是墙就判死锁（把单面贴墙的活格全标错）；
//   - DestOnly：只查落点 u+d 是否为墙，不查玩家站位 u-d（漏掉背面贴墙的死格）。
//
// 这两个对照的误标数是"连推动方向一起查"必要性的量化证据。

import "golevel/internal/model"

// AuditResult 是一张地图的校验结果。
type AuditResult struct {
	Rows, Cols    int
	Floor         int // 空地格数
	Dead          int // 表中死锁格数
	OracleDead    int // 实测死锁格数
	FalseDead     int // 表判死、实测活 —— 误标
	MissedDead    int // 表判活、实测死 —— 漏标
	AnyWallWrong  int // "任一邻墙即死" 与实测不符的格数
	DestOnlyWrong int // "只查落点" 与实测不符的格数
}

// Mismatch 是两类误标之和。
func (a AuditResult) Mismatch() int { return a.FalseDead + a.MissedDead }

// Auditor 保存玩家行走所需的图：可站立格、四邻接与玩家起点。
type Auditor struct {
	w     WallGrid
	start model.Pos
}

// NewAuditor 以墙位图与玩家起点构造校验器。起点用来检验"与主区域断开的死角"
// 是否被正确算作死锁 —— 表看不到连通性，所以必须由起点侧的可达性兜住。
func NewAuditor(w WallGrid, start model.Pos) *Auditor {
	return &Auditor{w: w, start: start}
}

// canPushAt 独立模拟：箱子固定在 (r,c)，玩家从地图上任意可站立格出发，能不能
// 走到某个能把箱子推动一格的位置。箱子所在格对玩家不可穿越，也不可推动。
func (a *Auditor) canPushAt(r, c int) bool {
	w := a.w
	reach := a.playerReach(r, c) // 箱子格挡住了这条路
	// 玩家在箱子某一侧，且另一侧为空地，就能推。
	for d := Dir(0); d < 4; d++ {
		dr, dc := dir[d][0], dir[d][1]
		pr, pc := r-dr, c-dc // 玩家站位
		rr, rc := r+dr, c+dc // 落点
		if reach[model.Pos{R: pr, C: pc}] && w.Floor(rr, rc) {
			return true
		}
	}
	return false
}

// playerReach 在"除箱子格外"的空地上，从玩家起点做广度优先，返回可达集合。
func (a *Auditor) playerReach(boxR, boxC int) map[model.Pos]bool {
	w := a.w
	seen := map[model.Pos]bool{}
	if !w.Floor(a.start.R, a.start.C) || (a.start.R == boxR && a.start.C == boxC) {
		return seen
	}
	seen[a.start] = true
	queue := []model.Pos{a.start}
	for len(queue) > 0 {
		q := queue[0]
		queue = queue[1:]
		for _, e := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			n := model.Pos{R: q.R + e[0], C: q.C + e[1]}
			if !w.Floor(n.R, n.C) || (n.R == boxR && n.C == boxC) || seen[n] {
				continue
			}
			seen[n] = true
			queue = append(queue, n)
		}
	}
	return seen
}

// AnyWall 是错误做法一：任一邻格为墙即判死锁。
func (a *Auditor) AnyWall(r, c int) bool {
	if !a.w.Floor(r, c) {
		return false
	}
	return a.w.IsWall(r-1, c) || a.w.IsWall(r+1, c) || a.w.IsWall(r, c-1) || a.w.IsWall(r, c+1)
}

// DestOnly 是错误做法二：只查落点，不查玩家站位。
func (a *Auditor) DestOnly(r, c int) bool {
	if !a.w.Floor(r, c) {
		return false
	}
	for d := Dir(0); d < 4; d++ {
		dr, dc := dir[d][0], dir[d][1]
		if !a.w.IsWall(r+dr, c+dc) {
			return false // 某方向落点非墙，即认为可推
		}
	}
	return true
}

// Audit 逐格比对表与实测。
func (a *Auditor) Audit(t *Table) AuditResult {
	res := AuditResult{Rows: t.Rows, Cols: t.Cols}
	for r := 0; r < t.Rows; r++ {
		for c := 0; c < t.Cols; c++ {
			if !t.Floor(r, c) {
				continue
			}
			res.Floor++
			dead := t.Dead(r, c)
			oracle := !a.canPushAt(r, c)
			if dead {
				res.Dead++
			}
			if oracle {
				res.OracleDead++
			}
			switch {
			case dead && !oracle:
				res.FalseDead++
			case !dead && oracle:
				res.MissedDead++
			}
			if a.AnyWall(r, c) != oracle {
				res.AnyWallWrong++
			}
			if a.DestOnly(r, c) != oracle {
				res.DestOnlyWrong++
			}
		}
	}
	return res
}
