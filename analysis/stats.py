#!/usr/bin/env python3
"""按推动次数统计三批关卡的最短解长度分布。

输入: push_data.jsonl（由 cmd/genlevels 生成，同一生成器、只换种子）
输出:
  stats.json   全部计算结果
  tables.md    可直接引用的统计表

约定:
  - 长度 = 最少推动次数（pushes）
  - 箱子数只取 2 与 3
  - 四分位用线性插值（与 numpy linear / R type 7 一致），Q1=P25、Q3=P75 各报一个数
  - 正态拟合: 对原始 pushes 拟合 N(mu, sigma)，分档残差 = 实测频数 - 期望频数
  - 位移: 批次实测四分位相对三批合并参考区间的相对变化，阈值 20%
"""
import json
import math
import os
import sys
from collections import Counter, OrderedDict

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
DATA = os.path.join(ROOT, "artifacts", "push_data.jsonl")
OUT_JSON = os.path.join(ROOT, "artifacts", "stats.json")
OUT_MD = os.path.join(ROOT, "artifacts", "tables.md")

BATCHES = ["B1", "B2", "B3"]
BOXES = [2, 3]
BIN_W = 2  # 分档宽度（推动次数），固定后各组、各批共用，保证可比
DISP_LIMIT = 0.20


def quantile(sorted_x, p):
    """线性插值分位数，p 取 [0,1]。"""
    n = len(sorted_x)
    if n == 0:
        raise ValueError("空样本")
    h = (n - 1) * p
    lo = math.floor(h)
    frac = h - lo
    if lo + 1 < n:
        return sorted_x[lo] * (1 - frac) + sorted_x[lo + 1] * frac
    return float(sorted_x[lo])


def moments(x):
    n = len(x)
    mean = sum(x) / n
    var = sum((v - mean) ** 2 for v in x) / n
    sd = math.sqrt(var)
    if sd == 0:
        skew = 0.0
        return mean, sd, skew
    # 调整 Fisher-Pearson 偏态 g1
    raw3 = sum(((v - mean) / sd) ** 3 for v in x) / n
    skew = (n * n / ((n - 1) * (n - 2))) * raw3 if n > 2 else raw3
    return mean, sd, skew


def norm_cdf(z):
    return 0.5 * (1.0 + math.erf(z / math.sqrt(2.0)))


def bin_label(edges, i):
    """第 i 档的展示标签，首尾为开放区间。"""
    if i == 0:
        return f"(-∞,{edges[i+1]})"
    if i == len(edges) - 2:
        return f"[{edges[i]},+∞)"
    return f"[{edges[i]},{edges[i+1]})"


def bin_edges(vmax):
    """固定分档边界: 0,2,4,... 覆盖到最大值之上。

    实测频数按 [edges[i], edges[i+1]) 落档；正态期望则把
    (-inf, 0] 的质量并入首档，保证概率覆盖全轴、期望之和等于样本量。
    """
    top = math.ceil((vmax + 1) / BIN_W) * BIN_W
    return list(range(0, top + 1, BIN_W))


def histogram(vals, edges):
    cnt = Counter()
    for v in vals:
        idx = min(v // BIN_W, len(edges) - 2)
        cnt[idx] += 1
    return [cnt.get(i, 0) for i in range(len(edges) - 1)]


def normal_fit(vals, edges):
    """对原始值拟合正态，按同一组固定档输出期望频数与残差。"""
    mu, sd, _ = moments(vals)
    n = len(vals)
    observed = histogram(vals, edges)
    expected = []
    last = len(edges) - 1
    for i in range(len(edges) - 1):
        # 首档下限 -inf（并入负半轴），末档上限 +inf（并入右尾），覆盖全轴
        lo_cdf = 0.0 if i == 0 else norm_cdf((edges[i] - mu) / sd)
        hi_cdf = 1.0 if i == last - 1 else norm_cdf((edges[i + 1] - mu) / sd)
        expected.append(n * (hi_cdf - lo_cdf))
    resid = [o - e for o, e in zip(observed, expected)]
    # 分档卡方：相邻并档使每档期望频数 >=5，再保证末档也 >=5
    exp_m, obs_m = [], []
    for e, o in zip(expected, observed):
        if exp_m and exp_m[-1] < 5:
            exp_m[-1] += e
            obs_m[-1] += o
        else:
            exp_m.append(e)
            obs_m.append(o)
    while len(exp_m) > 1 and exp_m[-1] < 5:
        exp_m[-2] += exp_m[-1]
        obs_m[-2] += obs_m[-1]
        exp_m.pop()
        obs_m.pop()
    df = len(exp_m) - 2 - 1  # 估计了 μ、σ 两个参数
    if df > 0:
        chi2 = sum((o - e) ** 2 / e for o, e in zip(obs_m, exp_m) if e > 0)
    else:
        chi2 = None  # 并档后组数不足 3，卡方检验不适用
    return {"mu": mu, "sigma": sd, "expected": expected,
            "observed": observed, "residual": resid, "chi2": chi2,
            "df": max(0, len(exp_m) - 2 - 1),
            "q1_fit": mu + sd * math.sqrt(2) * _inv_erf(2 * 0.25 - 1),
            "q3_fit": mu + sd * math.sqrt(2) * _inv_erf(2 * 0.75 - 1)}


def _inv_erf(x):
    """逆误差函数的 Winitzki 近似，足够用于正态分位数展示。"""
    a = 8 * (math.pi - 3) / (3 * math.pi * (4 - math.pi))
    ln = math.log(1 - x * x)
    t = 2 / (math.pi * a) + ln / 2
    return math.copysign(math.sqrt(math.sqrt(t * t - ln / a) - t), x)


def group_stats(vals):
    s = sorted(vals)
    n = len(s)
    mu, sd, g1 = moments(s)
    q1, med, q3 = quantile(s, 0.25), quantile(s, 0.5), quantile(s, 0.75)
    edges = bin_edges(max(s))
    fit = normal_fit(s, edges)
    return {
        "n": n,
        "min": s[0], "max": s[-1],
        "mean": mu, "sd": sd, "skew_g1": g1,
        "q1": q1, "median": med, "q3": q3,
        "edges": edges,
        "fit": fit,
        "freq": Counter(s),
    }


def main():
    rows = [json.loads(line) for line in open(DATA, encoding="utf-8")]
    result = {"meta": {"metric": "pushes", "bin_width": BIN_W,
                       "disp_limit": DISP_LIMIT, "batches": BATCHES,
                       "boxes": BOXES}, "groups": {}, "pooled": {}}

    # 批次 × 箱子数
    for b in BATCHES:
        for k in BOXES:
            vals = [r["pushes"] for r in rows if r["batch"] == b and r["boxes"] == k]
            result["groups"].setdefault(b, {})[str(k)] = group_stats(vals)

    # 合并参考（同一生成器的三批合并）
    for k in BOXES:
        vals = [r["pushes"] for r in rows if r["boxes"] == k]
        result["pooled"][str(k)] = group_stats(vals)

    # 批次四分位相对合并参考的位移
    disp_rows = []
    for k in BOXES:
        ref = result["pooled"][str(k)]
        for b in BATCHES:
            g = result["groups"][b][str(k)]
            d_lo = (g["q1"] - ref["q1"]) / ref["q1"]
            d_hi = (g["q3"] - ref["q3"]) / ref["q3"]
            flagged = abs(d_lo) > DISP_LIMIT or abs(d_hi) > DISP_LIMIT
            disp_rows.append({
                "batch": b, "boxes": k, "n": g["n"],
                "q1": g["q1"], "q3": g["q3"],
                "ref_q1": ref["q1"], "ref_q3": ref["q3"],
                "disp_q1": d_lo, "disp_q3": d_hi, "flagged": flagged,
            })
    result["displacement"] = disp_rows

    # 供报告使用的整数频数表（可 JSON 化）
    for st in list(result["pooled"].values()) + [
            g for b in result["groups"].values() for g in b.values()]:
        st["freq"] = dict(sorted((int(k), v) for k, v in st["freq"].items()))

    with open(OUT_JSON, "w", encoding="utf-8") as f:
        json.dump(result, f, ensure_ascii=False, indent=2)
    write_markdown(result)
    print("wrote", OUT_JSON, "and", OUT_MD)


def fmt(x, nd=2):
    if x is None:
        return "不适用"
    if isinstance(x, int) or float(x).is_integer():
        return str(int(round(x)))
    return f"{x:.{nd}f}"


def fmt_chi(fit):
    if fit["chi2"] is None:
        return "不适用（并档后组数不足）", "不适用"
    return f"{fit['chi2']:.2f}", str(fit["df"])


def write_markdown(res):
    lines = []
    lines.append("# 最短解长度（推动次数）统计\n")
    lines.append("四分位采用线性插值（R type 7），Q1/Q3 各报一个数。\n")

    # 表1 总览 + 偏态
    lines.append("## 1. 三批合并总览与右偏证据\n")
    lines.append("| 箱子数 | 样本量 | 最小 | 最大 | 均值 | 标准差 | 中位数 | 偏态 g1 |")
    lines.append("|---|--:|--:|--:|--:|--:|--:|--:|")
    for k in BOXES:
        s = res["pooled"][str(k)]
        lines.append(f"| {k} | {s['n']} | {s['min']} | {s['max']} | {fmt(s['mean'])} | "
                     f"{fmt(s['sd'])} | {fmt(s['median'])} | {fmt(s['skew_g1'])} |")
    lines.append("")

    # 表2 分档频数 + 正态拟合残差（合并样本）
    sec = 2
    for k in BOXES:
        s = res["pooled"][str(k)]
        edges, fit = s["edges"], s["fit"]
        lines.append(f"## {sec}. 箱子数={k} 的分档频数与正态拟合残差（合并 n={s['n']}）\n")
        lines.append(f"正态拟合 N(μ={fmt(fit['mu'])}, σ={fmt(fit['sigma'])})；"
                     f"残差 = 实测频数 − 期望频数。\n")
        lines.append("| 推动次数档 | 实测频数 | 正态期望 | 残差 |")
        lines.append("|---|--:|--:|--:|")
        for i in range(len(edges) - 1):
            lines.append(f"| {bin_label(edges, i)} | {fit['observed'][i]} | "
                         f"{fmt(fit['expected'][i])} | {fmt(fit['residual'][i])} |")
        chi_txt, df_txt = fmt_chi(fit)
        lines.append(f"\n分档卡方 = {chi_txt}（df={df_txt}，末端期望<5 已并档）。\n")
        sec += 1

    # 表2b 各批 × 箱子数的分档残差（每批一套固定档）
    lines.append("## 4. 各批分档正态拟合残差（实测 − 期望）\n")
    for b in BATCHES:
        for k in BOXES:
            g = res["groups"][b][str(k)]
            edges, fit = g["edges"], g["fit"]
            labels = [bin_label(edges, i) for i in range(len(edges) - 1)]
            lines.append(f"### {b} 箱子数={k}（n={g['n']}，μ={fmt(fit['mu'])}，σ={fmt(fit['sigma'])}）\n")
            lines.append("| 档 | " + " | ".join(labels) + " |")
            lines.append("|---|" + "--:|" * len(labels))
            lines.append("| 实测 | " + " | ".join(str(v) for v in fit["observed"]) + " |")
            lines.append("| 期望 | " + " | ".join(fmt(v) for v in fit["expected"]) + " |")
            lines.append("| 残差 | " + " | ".join(fmt(v) for v in fit["residual"]) + " |\n")

    # 表3 各批 × 箱子数 四分位
    lines.append("## 5. 各批四分位区间（实测，上下端各一数）\n")
    lines.append("| 批次 | 箱子数 | 样本量 | Q1（下端） | 中位数 | Q3（上端） |")
    lines.append("|---|--:|--:|--:|--:|--:|")
    for b in BATCHES:
        for k in BOXES:
            g = res["groups"][b][str(k)]
            lines.append(f"| {b} | {k} | {g['n']} | {fmt(g['q1'])} | "
                         f"{fmt(g['median'])} | {fmt(g['q3'])} |")
    lines.append("")

    # 表4 位移
    lines.append("## 6. 批次四分位相对合并参考区间的位移\n")
    lines.append("位移 = (批次值 − 合并参考值) / 合并参考值；|位移| > 20% 标记。\n")
    lines.append("| 批次 | 箱子数 | 样本量 | Q1 | 参考Q1 | Q1位移 | Q3 | 参考Q3 | Q3位移 | 超20% |")
    lines.append("|---|--:|--:|--:|--:|--:|--:|--:|--:|:--:|")
    for d in res["displacement"]:
        lines.append(
            f"| {d['batch']} | {d['boxes']} | {d['n']} | {fmt(d['q1'])} | {fmt(d['ref_q1'])} | "
            f"{d['disp_q1']*100:.1f}% | {fmt(d['q3'])} | {fmt(d['ref_q3'])} | "
            f"{d['disp_q3']*100:.1f}% | {'是' if d['flagged'] else '否'} |")
    lines.append("")

    # 表5 实测四分位 vs 正态拟合四分位
    lines.append("## 7. 实测四分位与正态拟合四分位对比\n")
    lines.append("拟合四分位由各组自身的 N(μ,σ) 取 25/75 百分位得到；"
                 "差值 = 实测 − 拟合。\n")
    lines.append("| 批次 | 箱子数 | 样本量 | 实测Q1 | 拟合Q1 | Q1差 | 实测Q3 | 拟合Q3 | Q3差 |")
    lines.append("|---|--:|--:|--:|--:|--:|--:|--:|--:|")
    for b in BATCHES:
        for k in BOXES:
            g = res["groups"][b][str(k)]
            f = g["fit"]
            lines.append(
                f"| {b} | {k} | {g['n']} | {fmt(g['q1'])} | {fmt(f['q1_fit'])} | "
                f"{fmt(g['q1']-f['q1_fit'])} | {fmt(g['q3'])} | {fmt(f['q3_fit'])} | "
                f"{fmt(g['q3']-f['q3_fit'])} |")
    lines.append("")
    # 合并样本同样对比一次
    lines.append("| 合并 | 箱子数 | 样本量 | 实测Q1 | 拟合Q1 | Q1差 | 实测Q3 | 拟合Q3 | Q3差 |")
    lines.append("|---|--:|--:|--:|--:|--:|--:|--:|--:|")
    for k in BOXES:
        s = res["pooled"][str(k)]
        f = s["fit"]
        lines.append(
            f"| 合并 | {k} | {s['n']} | {fmt(s['q1'])} | {fmt(f['q1_fit'])} | "
            f"{fmt(s['q1']-f['q1_fit'])} | {fmt(s['q3'])} | {fmt(f['q3_fit'])} | "
            f"{fmt(s['q3']-f['q3_fit'])} |")
    lines.append("")

    # 表6 各批正态拟合参数与卡方
    lines.append("## 8. 各批正态拟合参数与失配检验\n")
    lines.append("| 批次 | 箱子数 | 样本量 | μ | σ | 分档卡方 | df |")
    lines.append("|---|--:|--:|--:|--:|--:|--:|")
    for b in BATCHES:
        for k in BOXES:
            f = res["groups"][b][str(k)]["fit"]
            g = res["groups"][b][str(k)]
            chi_txt, df_txt = fmt_chi(f)
            lines.append(f"| {b} | {k} | {g['n']} | {fmt(f['mu'])} | {fmt(f['sigma'])} | "
                         f"{chi_txt} | {df_txt} |")
    lines.append("")

    with open(OUT_MD, "w", encoding="utf-8") as f:
        f.write("\n".join(lines))


if __name__ == "__main__":
    sys.exit(main())
