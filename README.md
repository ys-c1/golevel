# golevel

推箱子关卡的解析、求解与死锁检测。

- `api/` 对外入口，`Options` 是参数声明处
- `internal/model/` 关卡与状态定义
- `internal/grid/` 文本解析与还原，四邻域
- `internal/deadlock/` 角落死锁与冻结箱判定
- `internal/search/` 按推动次数的最少解搜索
- `internal/sampling/` 随机关卡生成与死锁占比的抽样统计
- `cmd/golevel/` 命令行，`solve` 子命令
- `cmd/deadlockstat/` 死锁占比抽样实验（固定种子，可复算）

```
make test
go run ./cmd/golevel solve
go run ./cmd/deadlockstat -sizes 1000,10000 -seed 20261129
```
