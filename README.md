# golevel

推箱子关卡的解析、求解与死锁检测。

- `api/` 对外入口，`Options` 是参数声明处
- `internal/model/` 关卡与状态定义
- `internal/grid/` 文本解析与还原，四邻域
- `internal/deadlock/` 卡死位置（角落）谓词、整表预计算与冻结箱判定
- `internal/analysis/` 卡死集合、通道拐点、死端/孤立格、简单死格的结构分析
- `internal/search/` 按推动次数的最少解搜索，卡死判定查预计算表
- `cmd/golevel/` 命令行，`solve` 与 `precheck` 子命令
- `levels/` 四组关卡，每组含同墙布局的 2 箱（b2）与 3 箱（b3）两关
- `tools/gen/` 关卡构造与可解性筛选的一次性工具

```
make test
go run ./cmd/golevel solve
go run ./cmd/golevel precheck --dir levels
```

## 卡死位置与死格

- **卡死位置（freeze square）**：非目标格，且两个互相垂直的方向都是墙
  （边界外视为墙）。箱子一旦停上去就再也无法被推动，任何解都必须绕开。
- **死格（dead square）**：箱子在该格上不可能被推到任何目标，由反向
  推箱可达性 BFS 从目标出发计算。卡死位置是死格的一个真子集（S ⊆ D），
  二者不是一回事：直道尽头、远离目标的普通格可以是死格却不是卡死位置。

卡死表只引用墙、目标与网格尺寸，与箱子初始位置、玩家位置无关，因此同一
墙布局只需预计算一次。搜索期对每个状态的箱子判定都查这同一张表
（`deadlock.Precompute`），预计算与搜索判定同源，不会出现两套逻辑漏判。
