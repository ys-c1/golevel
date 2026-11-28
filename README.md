# golevel

推箱子关卡的解析、求解与死锁检测。

- `api/` 对外入口，`Options` 是参数声明处
- `internal/model/` 关卡与状态定义
- `internal/grid/` 文本解析与还原，四邻域
- `internal/deadlock/` 角落死锁与冻结箱判定
- `internal/search/` 按推动次数的最少解搜索；`CanonicalBatch` 按左右镜像规范形合并
- `internal/symmetry/` 左右镜像变换、方向字母对调与自对称判定
- `cmd/golevel/` 命令行，`solve` 子命令
- `cmd/benchmirror/` 四组关卡的镜像合并实测（`make bench-mirror`）
- `levels/` 实测关卡：镜像对组、自对称组、混合组

```
make test
go run ./cmd/golevel solve
make bench-mirror
```
