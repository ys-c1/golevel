# golevel

推箱子关卡的解析、求解、可逆性判定与死锁检测。

- `api/` 对外入口，`Options` 是参数声明处
- `internal/model/` 关卡与状态定义
- `internal/grid/` 文本解析与还原，四邻域
- `internal/deadlock/` 角落死锁与冻结箱判定
- `internal/search/` 按推动次数的最少解搜索、可逆推动判定
- `internal/gen/` 逆推法随机关卡生成（先摆好再拉箱打乱，保证可解）
- `cmd/golevel/` 命令行

```
make test
go run ./cmd/golevel solve                      # 求最少推动解
go run ./cmd/golevel check --file level.txt     # 逐关核对：可解性、推动序列、可逆性、卡死坐标
go run ./cmd/golevel experiment --n 400         # 四组（2 尺寸 × 2/3 箱）可逆比例统计
```

## 可逆性

一步推动**可逆**，当且仅当推完之后玩家只凭走动仍能绕到箱子背后
（箱子新位置沿推动方向的下一格），从而能把箱子推回去。
关卡**可逆**，当且仅当存在一条每推都可逆的解（`SolveReversible`）。
可逆比可解强：存在可解却不可逆的关卡，`check` 会给出
第一次不可逆推动后箱子所在的行列坐标（卡死位置）。

统计可逆比例时，先剔除被死锁判据（角落死锁、冻结箱对）拦下的关卡，
再按 可逆关数 / 计入关数 计算；角落格上的目标会让最后一推必然不可逆，
属于平凡情形，生成关卡时不放目标。
