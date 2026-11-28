# golevel

推箱子关卡的解析、求解与死锁检测。

- `api/` 对外入口，`Options` 是参数声明处
- `internal/model/` 关卡与状态定义
- `internal/grid/` 文本解析与还原，四邻域
- `internal/deadlock/` 角落死锁与冻结箱判定
- `internal/search/` 按推动次数的最少解搜索
- `cmd/golevel/` 命令行，`solve` 子命令

```
make test
go run ./cmd/golevel solve
```

## 双向搜索内存方案

`docs/bidirectional-memory-plan.md` 给出双向分层搜索在 32/128 MiB 预算下的整数层
深度分配区间、最优分配证明与峰值误差。配套测量探针 `cmd/memprobe`（前向推箱 /
后向拉箱分层 BFS）、分析脚本 `scripts/`、关卡与固化分层表 `testdata/`。
