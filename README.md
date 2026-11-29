# golevel

推箱子关卡的解析、求解与死锁检测，以及「箱子到达目标的先后次序」分析。

- `api/` 对外入口，`Options` 是参数声明处
- `internal/model/` 关卡与状态定义
- `internal/grid/` 文本解析与还原，四邻域
- `internal/deadlock/` 角落死锁与冻结箱判定
- `internal/search/` 按推动次数的最少解搜索
- `internal/order/` 到达次序约束求解、全排列枚举与堵点取证
- `cmd/golevel/` 命令行，`solve` 子命令
- `cmd/ordercheck/` 枚举四关全部到达次序，打印判定与堵点
- `cmd/orderdata/` 把次序分析结果输出为 JSON
- `cmd/sanity/` 校验四关无约束可解、但次序受限
- `docs/` 课堂报告（HTML/Markdown）与数据，由 `tools/` 脚本从 JSON 生成

## 到达次序分析

给 n 个箱子与 n 个目标各按行列编号，箱子 i 固定配对目标 i；一个到达次序
就是编号的一个排列，要求入位事件严格按该顺序发生，箱子入位即锁定。
`internal/order` 用带次序约束的 BFS 枚举全部 n! 个排列，判定可行条数，
并对每个不可行排列指出是哪两个箱子在争同一条宽度为 1 的通道。

四关结果（条数）：

| 关卡 | n | 全排列 n! | 可行 | 被堵死 | 可行占比 |
|---|---|---|---|---|---|
| L1 三箱单竖井 | 3 | 6 | 1 | 5 | 1/6 |
| L2 竖井+独立箱 | 3 | 6 | 3 | 3 | 1/2 |
| L3 四箱双竖井 | 4 | 24 | 6 | 18 | 1/4 |
| L4 四箱单竖井 | 4 | 24 | 1 | 23 | 1/24 |

## 常用命令

```
make test
go run ./cmd/golevel solve
go run ./cmd/ordercheck
go run ./cmd/orderdata > docs/data/orders.json
python3 -I tools/render_report.py      # 生成 docs/index.html
python3 -I tools/render_markdown.py    # 生成 docs/report.md
```
