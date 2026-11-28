# golevel

推箱子关卡的解析、求解与死锁检测。

- `api/` 对外入口，`Options` 是参数声明处
- `internal/model/` 关卡与状态定义
- `internal/grid/` 文本解析与还原，四邻域
- `internal/deadlock/` 角落死锁与冻结箱判定
- `internal/search/` 按推动次数的最少解搜索
- `internal/levelgen/` 确定性关卡生成器（SplitMix64，可跨版本复现）
- `internal/pushsolve/` 推动级可解性判定（与 `search` 差分对照）
- `internal/stats/` Wilson 区间、卡方与两比例检验
- `internal/expdesign/` 可解率实验的尺寸、种子与单元定义
- `cmd/golevel/` 命令行，`solve` 子命令
- `cmd/solvrate/` 可解率 vs 种子实验，结果写入 `artifacts/solvability/`

```
make test
go run ./cmd/golevel solve
go run ./cmd/solvrate -n 1200 -out artifacts/solvability
```

可解率实验的证明与实测见 `artifacts/solvability/REPORT.md`。

