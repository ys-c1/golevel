# golevel

推箱子关卡的解析、求解与死锁检测。

- `api/` 对外入口，`Options` 是参数声明处
- `internal/model/` 关卡与状态定义
- `internal/grid/` 文本解析与还原，四邻域
- `internal/deadlock/` 角落死锁与冻结箱判定
- `internal/search/` 按推动次数的最少解搜索（0-1 BFS，返回推动序列）
- `internal/bound/` 推动步数下界（曼哈顿指派 + 回身修正）与通道关卡生成
- `cmd/golevel/` 命令行，`solve` 子命令
- `cmd/lbexp/` 下界实验：三档通道宽度批量对比下界与实测推动数
- `docs/lower-bound.md` 教材章节，`docs/lbexp-results.md` 实验明细

```
make test
go run ./cmd/golevel solve
go run ./cmd/lbexp -n 100
```
