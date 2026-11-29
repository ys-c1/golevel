# golevel

推箱子关卡的解析、求解与死锁检测。

- `api/` 对外入口，`Options` 是参数声明处
- `internal/model/` 关卡与状态定义
- `internal/grid/` 文本解析与还原，四邻域
- `internal/deadlock/` 角落判据、互顶箱强判据与死格判据
- `internal/search/` 按推动次数的最少解搜索，带死锁剪枝与计数
- `cmd/golevel/` 命令行，`solve` 与 `report` 子命令
- `api/experiment.go` 四组对照关卡与剪枝率统计

```
make test
go run ./cmd/golevel solve [--deadlock corner|pair|strong|naive|...]
go run ./cmd/golevel report          # 四组关卡剪枝率对照、按箱数分档、误剪取证
go run ./cmd/golevel report --perms  # 另跑 24 种方向顺序给出剪枝率极差
```
