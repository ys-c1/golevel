# golevel

推箱子关卡的解析、求解、死锁检测与必可解关卡生成。

- `api/` 对外入口，`Options` 是参数声明处
- `internal/model/` 关卡与状态定义
- `internal/grid/` 文本解析与还原，四邻域
- `internal/deadlock/` 角落死锁与冻结箱判定
- `internal/search/` 按推动次数的最少解搜索
- `internal/generator/` 从通关态倒推构造必可解关卡，含推动图最优距离
- `cmd/golevel/` 命令行，`solve` 子命令
- `cmd/cover/` 覆盖率实验：随机抽样 1000 次估计倒推生成对可解关卡的覆盖率
- `docs/generator.md` 生成器说明：可解性证明、覆盖率估计与步数阈值反解

```
make test
go run ./cmd/golevel solve
go run ./cmd/cover -samples 1000
```

