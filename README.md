# golevel

推箱子关卡的解析、求解与死锁检测。

- `api/` 对外入口，`Options` 是参数声明处
- `internal/model/` 关卡与状态定义
- `internal/grid/` 文本解析与还原，四邻域
- `internal/deadlock/` 角落死锁与冻结箱判定
- `internal/search/` 按推动次数的最少解搜索
- `internal/solutions/` 枚举全部推动最优解
- `internal/distance/` 解之间的编辑距离与解空间直径
- `internal/symmetry/` 关卡在 D4 群下的稳定子
- `cmd/golevel/` 命令行，`solve` 子命令
- `cmd/diameter/` 解空间直径实测，`docs/diameter.md` 是分析报告

```
make test
go run ./cmd/golevel solve
go run ./cmd/diameter levels/*.txt
```
