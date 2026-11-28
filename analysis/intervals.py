#!/usr/bin/env python3
"""从 cornerprobe 的输出计算误报率与区间估计。

用法：python3 analysis/intervals.py artifacts/corner-stats

默认输出 Wilson 95% 区间；若装有 scipy，另给 Clopper-Pearson 精确区间。
所有比率以百分数表示。
"""
import json
import math
import sys
from pathlib import Path

Z = 1.959963984540054


def wilson(k, n):
    if n == 0:
        return float("nan"), float("nan"), float("nan")
    p = k / n
    d = 1 + Z * Z / n
    c = (p + Z * Z / (2 * n)) / d
    h = Z * math.sqrt(p * (1 - p) / n + Z * Z / (4 * n * n)) / d
    return p, c - h, c + h


def clopper_pearson(k, n):
    try:
        from scipy.stats import beta
    except ImportError:
        return None
    lo = 0.0 if k == 0 else float(beta.ppf(0.025, k, n - k + 1))
    hi = 1.0 if k == n else float(beta.ppf(0.975, k + 1, n - k))
    return k / n, lo, hi


def fmt(k, n):
    p, lo, hi = wilson(k, n)
    if n == 0:
        return "n/a"
    s = f"{100*p:.2f}% [{100*lo:.2f}, {100*hi:.2f}]"
    cp = clopper_pearson(k, n)
    if cp is not None:
        s += f"  CP [{100*cp[1]:.2f}, {100*cp[2]:.2f}]"
    return s


def main():
    root = Path(sys.argv[1] if len(sys.argv) > 1 else "artifacts/corner-stats")
    groups = json.loads((root / "summary.json").read_text())
    details = json.loads((root / "details.json").read_text())

    print("## 状态口径：误报 / 判据触发的状态")
    for g in groups:
        print(
            f"- {g['group']}: {g['wallonly_fp_states']}/{g['wallonly_hit_states']} = "
            f"{fmt(g['wallonly_fp_states'], g['wallonly_hit_states'])}"
        )

    print("\n## 状态口径：误报 / 全部可达状态")
    for g in groups:
        print(
            f"- {g['group']}: {g['wallonly_fp_states']}/{g['states_all_levels']} = "
            f"{fmt(g['wallonly_fp_states'], g['states_all_levels'])}"
        )

    print("\n## 状态口径：误报 / 可解可达状态")
    for g in groups:
        print(
            f"- {g['group']}: {g['wallonly_fp_states']}/{g['states_on_solvable_levels']} = "
            f"{fmt(g['wallonly_fp_states'], g['states_on_solvable_levels'])}"
        )

    print("\n## 关卡口径：可解关卡中被剪枝求解器判为无解的关卡")
    for g in groups:
        print(
            f"- {g['group']}: {g['wallonly_level_fp']}/{g['levels_solvable']} = "
            f"{fmt(g['wallonly_level_fp'], g['levels_solvable'])}"
        )

    print("\n## 漏报（状态口径，两判据均未触发且不可解）")
    for g in groups:
        print(
            f"- {g['group']}: {g['missed_states']}/{g['states_all_levels']} = "
            f"{fmt(g['missed_states'], g['states_all_levels'])}"
        )

    print("\n## 按关卡分列（状态误报/触发）")
    for st in details:
        if st["wallonly_hit_states"] == 0:
            print(f"- {st['group']} / {st['name']}: 判据未触发（{st['reachable_states']} 状态），漏报 {st['missed_states_both']}")
        else:
            print(
                f"- {st['group']} / {st['name']}: {st['wallonly_fp_states']}/{st['wallonly_hit_states']}, "
                f"漏报 {st['missed_states_both']}, 角格误报坐标 {st['wallonly_fp_boxes']}"
            )

    print("\n## 单点误差（十六组，状态口径主指标）")
    k = next(g["wallonly_fp_states"] for g in groups if g["group"] == "十六组")
    n = next(g["wallonly_hit_states"] for g in groups if g["group"] == "十六组")
    _, lo, hi = wilson(k, n)
    cp = clopper_pearson(k, n)
    print(f"- Wilson 95% 半宽 = ±{100*(hi-lo)/2:.2f} 个百分点")
    if cp:
        print(f"- Clopper-Pearson 95% 半宽 = ±{100*(cp[2]-cp[1])/2:.2f} 个百分点")


if __name__ == "__main__":
    main()
