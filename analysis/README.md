# analysis/

对称关卡解数整除性的反例构造与实验验证，独立于仓库原有代码。

- `analyzer/main.go`：D4 对称群检测、推动图构建、全部解的 DFS 枚举、
  稳定子/轨道计算、反射轴交点统计，以及小关卡的移动级交叉验证。
- `levels/`：实验关卡（`.txt`，标准推箱子字符）。
  - `g0_counterexample`：竖直轴穿过唯一解路径的反例（解数 1）。
  - `g1_pair` / `g2_six` / `g3_four`：2/6/4 个独立目标口袋，解数 n!，零轴交点。
  - `g4_unique`：水平轴盲端走廊，唯一解穿轴，判错组。
  - `g7_d4arms`：完整 D4 八阶对称的四臂关卡。
- `results.txt`：一次完整运行的输出存档。
- `SYMMETRY.md`：反例、轨道-稳定子证明、判定条件与四组对照。

运行：

```bash
go run ./analyzer levels
```
