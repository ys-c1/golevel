package main

import (
	"fmt"

	"golevel/api"
	"golevel/internal/order"
)

func main() {
	entries, err := order.Levels()
	if err != nil {
		panic(err)
	}
	for _, e := range entries {
		res, err := api.Solve(e.Level, api.DefaultOptions())
		if err != nil {
			fmt.Printf("%s 无约束求解失败: %v\n", e.Name, err)
			continue
		}
		rep := order.Analyze(e)
		fmt.Printf("%s：无约束可解(pushes=%d)，但仅 %d/%d 条到达次序可行\n",
			e.Name, res.Pushes, rep.Feasible, rep.Total)
	}
}
