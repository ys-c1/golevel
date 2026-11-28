# golevel

推箱子关卡的解析、求解与死锁检测。

- `api/` 对外入口，`Options` 是参数声明处
- `internal/model/` 关卡与状态定义
- `internal/grid/` 文本解析与还原，四邻域
- `internal/deadlock/` 角落死锁与冻结箱判定
- `internal/search/` 按推动次数的最少解搜索，`SolveLimit` 带状态上限
- `cmd/golevel/` 命令行，`solve` 子命令
- `cmd/boxcap/` 8×8 布局可解箱数区间实验，报告见 `docs/boxcap-report.md`

```
make test
go run ./cmd/golevel solve
```
