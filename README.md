# golevel

推箱子关卡的解析、求解与死锁检测。

- `api/` 对外入口，`Options` 是参数声明处
- `internal/model/` 关卡与状态定义
- `internal/grid/` 文本解析与还原，四邻域
- `internal/deadlock/` 角落死锁、冻结箱判定，以及只由墙预计算的死锁表
- `internal/search/` 按推动次数的最少解搜索
- `cmd/golevel/` 命令行：`solve`、`map`、`groups`

```
make test
go run ./cmd/golevel solve
go run ./cmd/golevel map            # 逐格标 X=死锁位、.=安全位
go run ./cmd/golevel map --at 1,2   # 按坐标查单格，带可推方向
go run ./cmd/golevel groups         # 四组地图的占比与误标
```

## 死锁表

判据：箱子在 u 格时能否沿方向 d 推动，要同时满足玩家站位 u-d 与落点 u+d 都
不是墙。四向都不可用即死锁位。只看邻墙会漏掉"落点朝外、背面贴墙"的死格，所以
判定必须连推动方向一起查。

判定只读墙：玩家与其它箱子只会让某个推动暂时不可用，而空场上可推意味着存在
走廊与落点，是地图的静态事实。因此表对每张地图只算一次，与箱子数量无关，
搜索时按坐标查 `table.Dead(r,c)` / `table.CanPush(r,c,dir)`。箱子若已停在
目标上则不裁剪 —— 表有意不看目标，目标可以开在死格上。

`TestTableMatchesSimulation` 用逐格摆箱、模拟玩家行走的独立实现与表比对，
四组地图的误标与漏标均为 0；`groups` 子命令给出占比。

