#!/usr/bin/env python3
"""汇总四组起点的有解占比与 Wilson 95% 置信区间。

统计口径严格按“可行起点数”（每个起点是一次独立试验），不按关卡数。
读取 Go 实验导出的 JSON，输出 summary.json 与可直接进报告的表格。
"""
import json
import math
import os
import sys

Z = 1.959963984540054  # 标准正态 97.5% 分位数


def wilson(solved, n, z=Z):
    """Wilson score 区间，返回 (点估计, 下界, 上界, 半宽)。"""
    if n == 0:
        return 0.0, 0.0, 0.0, 0.0
    phat = solved / n
    denom = 1 + z * z / n
    center = (phat + z * z / (2 * n)) / denom
    half = z * math.sqrt(phat * (1 - phat) / n + z * z / (4 * n * n)) / denom
    return phat, center - half, center + half, half


def main(results_dir):
    groups = []
    with open(os.path.join(results_dir, "all_groups.json"), encoding="utf-8") as f:
        data = json.load(f)
    total_n = total_s = 0
    rows = []
    for g in data["groups"]:
        n, s = g["startCount"], g["solvedCount"]
        u = g["unsolvableCount"]
        assert n == s + u
        phat, lo, hi, half = wilson(s, n)
        rows.append({
            "name": g["name"],
            "rows": g["rows"],
            "cols": g["cols"],
            "starts": n,
            "solved": s,
            "unsolvable": u,
            "ratio": phat,
            "wilson95": {"low": lo, "high": hi, "halfWidth": half},
            "normalHalfWidth": Z * math.sqrt(phat * (1 - phat) / n) if n else 0.0,
        })
        total_n += n
        total_s += s
        groups.append(g["name"])

    # 池化区间：把全部起点合并为一个二项样本（口径仍是起点数）。
    p_phat, p_lo, p_hi, p_half = wilson(total_s, total_n)
    pooled = {
        "starts": total_n,
        "solved": total_s,
        "unsolvable": total_n - total_s,
        "ratio": p_phat,
        "wilson95": {"low": p_lo, "high": p_hi, "halfWidth": p_half},
    }

    # 组间占比的极差（“占比区间”的另一种非参数表述）。
    ratios = [r["ratio"] for r in rows]
    spread = {"minGroup": min(rows, key=lambda r: r["ratio"])["name"],
              "maxGroup": max(rows, key=lambda r: r["ratio"])["name"],
              "minRatio": min(ratios), "maxRatio": max(ratios)}

    out = {"caliber": "按可行起点数（每个起点一次独立试验），不按关卡数",
           "confidence": "Wilson score, 95%", "groups": rows,
           "pooled": pooled, "groupSpread": spread}
    with open(os.path.join(results_dir, "summary.json"), "w", encoding="utf-8") as f:
        json.dump(out, f, ensure_ascii=False, indent=2)

    hdr = f"{'group':14s} {'size':6s} {'starts':>6s} {'solved':>6s} {'unsolv':>6s} {'ratio':>7s} {'Wilson95':>17s} {'±half':>7s}"
    print(hdr)
    for r in rows:
        print(f"{r['name']:14s} {r['rows']}x{r['cols']:<3d} {r['starts']:6d} "
              f"{r['solved']:6d} {r['unsolvable']:6d} {r['ratio']:7.4f} "
              f"[{r['wilson95']['low']:.4f},{r['wilson95']['high']:.4f}] {r['wilson95']['halfWidth']:7.4f}")
    print("-" * len(hdr))
    print(f"{'POOLED':14s} {'-':6s} {pooled['starts']:6d} {pooled['solved']:6d} "
          f"{pooled['unsolvable']:6d} {pooled['ratio']:7.4f} "
          f"[{p_lo:.4f},{p_hi:.4f}] {p_half:7.4f}")
    print(f"组间占比区间: [{spread['minRatio']:.4f}, {spread['maxRatio']:.4f}] "
          f"({spread['minGroup']} → {spread['maxGroup']})")
    print("wrote", os.path.join(results_dir, "summary.json"))


if __name__ == "__main__":
    main(sys.argv[1])
