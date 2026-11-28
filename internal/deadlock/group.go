package deadlock

// 四组地图的批量重算。

import "golevel/internal/model"

// RunGroups 对 Families 的每张地图生成含箱与零箱两张同墙关卡，计算占比并校验。
func RunGroups() []GroupResult {
	var out []GroupResult
	for _, m := range Families() {
		player := m.Open[0]
		boxes := pickBoxes(m, 6)
		lvBox := m.Level(boxes, player)
		w := WallsOf(lvBox)
		table := Build(w)
		aud := NewAuditor(w, lvBox.Player)
		ar := aud.Audit(table)

		// 同墙、零箱子：死锁表应逐位相同，占比自然相同。
		lvNo := m.Level(nil, player)
		tableNo := Build(WallsOf(lvNo))

		out = append(out, GroupResult{
			Name:          m.Name,
			Rows:          m.Rows,
			Cols:          m.Cols,
			Floor:         ar.Floor,
			Total:         m.Rows * m.Cols,
			TableDead:     ar.Dead,
			WithBoxesFrac: Frac(ar.Dead, ar.Floor),
			NoBoxesFrac:   Frac(tableNo.DeadCount(), tableNo.FloorCount()),
			WithBoxesGrid: GridFrac(ar.Dead, m.Rows, m.Cols),
			NoBoxesGrid:   GridFrac(tableNo.DeadCount(), m.Rows, m.Cols),
			Boxes:         len(boxes),
			Measured:      ar.OracleDead,
			MeasuredFrac:  Frac(ar.OracleDead, ar.Floor),
			FalseDead:     ar.FalseDead,
			Missed:        ar.MissedDead,
			AnyWallWrong:  ar.AnyWallWrong,
			DestOnlyWrong: ar.DestOnlyWrong,
		})
	}
	return out
}

// pickBoxes 在活格上挑最多 n 只箱子，彼此至少隔一格，避开玩家与死锁位。
func pickBoxes(m MapSpec, n int) []model.Pos {
	table := Build(WallsOf(m.Level(nil, m.Open[0])))
	var chosen []model.Pos
	for _, p := range m.Open {
		if len(chosen) >= n {
			break
		}
		if p == m.Open[0] || table.Dead(p.R, p.C) {
			continue
		}
		ok := true
		for _, q := range chosen {
			if abs(p.R-q.R)+abs(p.C-q.C) < 2 {
				ok = false
				break
			}
		}
		if ok {
			chosen = append(chosen, p)
		}
	}
	return chosen
}
