#!/usr/bin/env bash
# 起点敏感性实验一键复现：枚举起点 → 双实现交叉验证 → 统计 → 出图。
# 所有 Python 均以 -I 隔离模式运行，避免工作目录被植入模块劫持。
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
RES="$ROOT/artifacts/results"
FIG="$ROOT/artifacts/figures"

echo "==> [1/5] Go 测试（fastsolve 与生产 search 可解性等价性）"
( cd "$ROOT" && go vet ./... && go test ./... )

echo "==> [2/5] 枚举全部可行起点并求解（Go fastsolve）"
( cd "$ROOT" && go run ./analysis/cmd/experiment "$RES" )

echo "==> [3/5] 独立 Python 双 BFS 逐格交叉验证"
python3 -I "$ROOT/analysis/pyverify/verify.py" "$RES"

echo "==> [4/5] 占比与 Wilson 95% 区间（按起点数口径）"
python3 -I "$ROOT/analysis/pyverify/summary.py" "$RES"
python3 -I "$ROOT/analysis/pyverify/proof_chain.py" "$RES"
python3 -I "$ROOT/analysis/pyverify/export_csv.py" "$RES" "$RES"

echo "==> [5/5] 渲染逐格分布图与汇总图（PNG + SVG）"
python3 -I "$ROOT/analysis/viz/render_maps.py" "$RES" "$FIG"
python3 -I "$ROOT/analysis/viz/render_summary.py" "$RES" "$FIG"

echo "全部完成。结果在 $RES，图在 $FIG"
