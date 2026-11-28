//go:build debug

package main

import "fmt"

func runDebug() {
	// 三箱，右端死胡同目标 + 两个普通目标，迫使箱穿越。
	w2 := `################
#@ $ $ $  . . .#
#              #
################`
	w3 := `################
#@ $ $ $  . . .#
#              #
#              #
################`
	w4 := `################
#@ $ $ $  . . .#
#              #
#              #
#              #
################`
	for name, text := range map[string]string{"w2": w2, "w3": w3, "w4": w4} {
		lv := parseLevel(name, 0, text)
		sol, err := lv.solvePushOptimal()
		if err != nil {
			fmt.Printf("%-3s 内宽=%d 无解\n", name, lv.Rows-2)
			continue
		}
		D := lv.manhattanLowerBound()
		fmt.Printf("%-3s 内宽=%d D=%d 推动=%d 额外推动=%d 步数=%d\n",
			name, lv.Rows-2, D, sol.Pushes, sol.Pushes-D, sol.Moves)
	}
}
