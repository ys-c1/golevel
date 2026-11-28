# golevel

推箱子关卡的解析、求解与死锁检测。

- `api/` 对外入口，`Options` 是参数声明处
- `internal/model/` 关卡与状态定义
- `internal/grid/` 文本解析与还原，四邻域
- `internal/deadlock/` 角落死锁与冻结箱判定
- `internal/search/` 按推动次数的最少解搜索
- `internal/symmetry/` 关卡的 D4 变换、稳定子、轨道与规范编码
- `internal/levelbank/` 对称性去重实验的四组基准关卡
- `cmd/golevel/` 命令行，`solve` 子命令
- `cmd/symmetrycheck/` 逐变换验证与去重比例报表

```
make test
go run ./cmd/golevel solve
```
