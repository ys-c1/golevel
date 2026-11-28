# golevel

推箱子关卡的解析、求解与死锁检测。

- `api/` 对外入口，`Options` 是参数声明处
- `internal/model/` 关卡与状态定义
- `internal/grid/` 文本解析与还原，四邻域
- `internal/deadlock/` 角落死锁与冻结箱判定
- `internal/search/` 按推动次数的最少解搜索
- `cmd/golevel/` 命令行，`solve` 子命令
- `analysis/cornerprobe/` 角落判据误报/漏报实验探针
- `docs/corner-deadlock-false-positives.md` 误报与漏报的边界情形、统计口径与区间估计

```
make test
go run ./cmd/golevel solve

# 角落判据误报/漏报实验（输出到 artifacts/corner-stats/）
go run ./analysis/cornerprobe -out artifacts/corner-stats
python3 -I analysis/intervals.py artifacts/corner-stats
```
