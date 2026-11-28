# golevel

推箱子关卡的解析、求解与死锁检测。

- `api/` 对外入口，`Options` 是参数声明处
- `internal/model/` 关卡与状态定义
- `internal/grid/` 文本解析与还原，四邻域
- `internal/deadlock/` 角落死锁与冻结箱判定
- `internal/search/` 按推动次数的最少解搜索
- `cmd/golevel/` 命令行，`solve` 子命令
- `cmd/genlevels/` 同一生成器、三套种子产出三批关卡并逐关求解
- `cmd/verify/` 用独立实现的 push 最优 BFS 复核采集结果
- `analysis/` 分档、偏态、四分位、正态拟合残差与批次位移统计

## 求解语义

`search.Solve` 在 (玩家位置, 箱子配置) 状态空间上以**推动为边**做 BFS：
每层先 flood-fill 出玩家不推箱可达的格子，再枚举所有推动边，因此节点严格按
推动次数出队，返回的 `Pushes` 是最少推动次数，`Moves` 是该推动解对应的最少
走路步数（层间转移用可达距离累计），`Path` 是推动方向序列。

> 历史问题：早先实现以玩家步数为边做 BFS，`Pushes` 只是最短步数路径上的附带
> 计数，并不保证推动次数最少（实测约 18% 随机关卡偏多）。`internal/search` 的
> 回归测试用一个"步数最优需 8 推、推动最优仅 6 推"的关卡锁死该语义。

## 最短解长度分布分析

长度以**推动次数**计，箱子数取 2 与 3；三批关卡（B1/B2/B3）来自同一个生成器，
只有随机种子不同，换生成器不可比。

```
make test
go run ./cmd/genlevels --out artifacts/push_data.jsonl   # 生成并求解 620 关
go run ./cmd/verify artifacts/push_data.jsonl            # 独立求解器逐条复核
python3 -I analysis/stats.py                             # 统计 -> stats.json / tables.md
python3 -I analysis/dashboard.py                         # 仪表盘 -> dashboard.html
```

四分位采用线性插值（R type 7），Q1/Q3 上下端各报一个数；正态拟合对原始推动
次数估计 μ、σ，分档残差 = 实测频数 − 期望频数（首末档为开放区间，期望之和
等于样本量）；批次位移以三批合并区间为参考，|相对位移| > 20% 标记并附样本量。
