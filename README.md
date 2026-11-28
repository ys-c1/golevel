# golevel

推箱子关卡的解析、求解与死锁检测。

- `api/` 对外入口，`Options` 是参数声明处
- `internal/model/` 关卡与状态定义
- `internal/grid/` 文本解析与还原，四邻域
- `internal/deadlock/` 角落死锁与冻结箱判定
- `internal/search/` 按推动次数的最少解搜索，支持镜像等价类压缩索引
- `internal/mirror/` 左右镜像变换与状态规范化
- `internal/levelgen/` 随机关卡生成（实验分组用）
- `cmd/golevel/` 命令行，`solve` 子命令
- `cmd/mirrorbench/` 压缩比与内存对照实验，结果见 `REPORT.md`

```
make test
go run ./cmd/golevel solve
go run ./cmd/mirrorbench
```
