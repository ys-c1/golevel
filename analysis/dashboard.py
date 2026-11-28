#!/usr/bin/env python3
"""把 artifacts/stats.json 渲染成自包含 HTML/SVG 仪表盘。

图表:
  1) 分档频数柱 + 正态拟合曲线（按箱子数分面，展示右偏与右尾残差）
  2) 四分位区间条（合并样本，展示随箱子数整体右移）
  3) 各批四分位区间条（展示小批次位移）
并附完整数据表。数据内嵌，无外部依赖。
"""
import json
import math
import os

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
STATS = os.path.join(ROOT, "artifacts", "stats.json")
OUT = os.path.join(ROOT, "artifacts", "dashboard.html")

# 已通过 validate_palette 校验的分类色板（蓝=箱子2，橙=箱子3）
BLUE_L, ORANGE_L = "#2a78d6", "#eb6834"
BLUE_D, ORANGE_D = "#3987e5", "#d95926"


def esc(s):
    return (str(s).replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;"))


def fmt(x, nd=2):
    if x is None:
        return "—"
    if isinstance(x, int) or float(x).is_integer():
        return str(int(round(x)))
    return f"{x:.{nd}f}"


def norm_pdf(x, mu, sd):
    return math.exp(-0.5 * ((x - mu) / sd) ** 2) / (sd * math.sqrt(2 * math.pi))


def histogram_svg(s, color_l, color_d, vid):
    """分档柱 + 正态曲线。返回 SVG 字符串。"""
    edges, fit = s["edges"], s["fit"]
    obs, exp = fit["observed"], fit["expected"]
    mu, sd, n = fit["mu"], fit["sigma"], s["n"]
    W, H = 560, 300
    ml, mr, mt, mb = 52, 16, 18, 42
    iw, ih = W - ml - mr, H - mt - mb
    nb = len(obs)
    bw = iw / nb
    # 正态曲线按"期望频数"尺度，峰值映射到同一坐标系
    emax = max(max(obs), max(exp)) * 1.12
    y = lambda v: mt + ih * (1 - v / emax)
    # 曲线采样点：取每档中点，高度=该档中点处密度*n*档宽（与期望频数同尺度）
    pts = []
    for i in range(nb):
        mid = (edges[i] + edges[i + 1]) / 2
        dens = norm_pdf(mid, mu, sd) * n * (edges[i + 1] - edges[i])
        cx = ml + bw * (i + 0.5)
        pts.append((cx, y(dens)))
    path = "M " + " L ".join(f"{cx:.1f} {cy:.1f}" for cx, cy in pts)
    bars = []
    for i, v in enumerate(obs):
        x0 = ml + bw * i + 2  # 2px 表面间隙
        w = bw - 4
        y0 = y(v)
        h = mt + ih - y0
        label = f"(-∞,{edges[i+1]})" if i == 0 else (
            f"[{edges[i]},+∞)" if i == nb - 1 else f"[{edges[i]},{edges[i+1]})")
        bars.append(
            f'<g class="bar" tabindex="0"><title>{esc(label)}: 实测 {v}，'
            f'正态期望 {fmt(exp[i])}，残差 {fmt(obs[i]-exp[i])}</title>'
            f'<rect x="{x0:.1f}" y="{y0:.1f}" width="{w:.1f}" height="{h:.1f}" '
            f'rx="4" class="fill-{vid}"/></g>')
    # y 轴刻度
    ticks = []
    steps = 4
    for t in range(steps + 1):
        val = emax * t / steps
        yy = y(val)
        ticks.append(f'<line x1="{ml}" y1="{yy:.1f}" x2="{W-mr}" y2="{yy:.1f}" class="grid"/>')
        ticks.append(f'<text x="{ml-8}" y="{yy+4:.1f}" class="tick" text-anchor="end">{int(val)}</text>')
    # x 轴档标签
    xticks = []
    for i in range(nb):
        cx = ml + bw * (i + 0.5)
        lab = f"(-∞,{edges[i+1]})" if i == 0 else (
            f"{edges[i]}+" if i == nb - 1 else f"{edges[i]}")
        xticks.append(f'<text x="{cx:.1f}" y="{H-mb+18}" class="tick" text-anchor="middle">{lab}</text>')
    return (
        f'<svg viewBox="0 0 {W} {H}" role="img" aria-label="推动次数分布直方图">'
        f'{"".join(ticks)}<line x1="{ml}" y1="{mt+ih}" x2="{W-mr}" y2="{mt+ih}" class="axis"/>'
        f'{"".join(bars)}<path d="{path}" class="normline norm-{vid}"/>'
        f'{"".join(xticks)}'
        f'<text x="{ml}" y="{H-6}" class="axis-label">推动次数（档）</text>'
        f'<text x="14" y="{mt+ih/2}" class="axis-label" transform="rotate(-90 14 {mt+ih/2})" '
        f'text-anchor="middle">关卡数</text></svg>')


def range_bar_svg(rows, colors, title_h):
    """四分位区间条。rows: [(label, n, q1, med, q3, color_id), ...]"""
    W, H = 560, 40 + 46 * len(rows)
    ml, mr, mt = 150, 30, 16
    iw = W - ml - mr
    qmin = min(r[2] for r in rows)
    qmax = max(r[4] for r in rows)
    lo = max(0, math.floor(qmin) - 1)
    hi = math.ceil(qmax) + 1
    x = lambda v: ml + iw * (v - lo) / (hi - lo)
    out = [f'<svg viewBox="0 0 {W} {H}" role="img" aria-label="{esc(title_h)}">']
    # 网格 + x 刻度
    for t in range(lo, hi + 1):
        xx = x(t)
        out.append(f'<line x1="{xx:.1f}" y1="{mt-6}" x2="{xx:.1f}" y2="{H-18}" class="grid"/>')
        out.append(f'<text x="{xx:.1f}" y="{H-4}" class="tick" text-anchor="middle">{t}</text>')
    for i, (label, n, q1, med, q3, cid) in enumerate(rows):
        cy = mt + 14 + i * 46
        out.append(f'<text x="{ml-10}" y="{cy+4}" class="tick" text-anchor="end">{esc(label)}'
                   f' <tspan class="muted">n={n}</tspan></text>')
        # 四分位区间条
        x1, x3 = x(q1), x(q3)
        out.append(f'<g class="bar" tabindex="0"><title>{esc(label)}: Q1={fmt(q1)} '
                   f'中位数={fmt(med)} Q3={fmt(q3)}（n={n}）</title>'
                   f'<rect x="{x1:.1f}" y="{cy-9}" width="{x3-x1:.1f}" height="18" rx="4" '
                   f'class="fill-{cid} range"/></g>')
        # 中位数标记
        out.append(f'<line x1="{x(med):.1f}" y1="{cy-11}" x2="{x(med):.1f}" y2="{cy+11}" '
                   f'class="median"/>')
        out.append(f'<text x="{x1-6:.1f}" y="{cy+4}" class="tick val" text-anchor="end">{fmt(q1)}</text>')
        out.append(f'<text x="{x3+6:.1f}" y="{cy+4}" class="tick val" text-anchor="start">{fmt(q3)}</text>')
    out.append('</svg>')
    return "".join(out)


def main():
    res = json.load(open(STATS, encoding="utf-8"))
    pooled = res["pooled"]
    groups = res["groups"]

    # 图1：两个分面
    faceted = "".join(
        f'<figure><figcaption>箱子数 = {k}（n={pooled[str(k)]["n"]}，'
        f'偏态 g1={fmt(pooled[str(k)]["skew_g1"])}）</figcaption>'
        f'{histogram_svg(pooled[str(k)], BLUE_L, ORANGE_L, "b" if k == 2 else "o")}</figure>'
        for k in (2, 3))

    # 图2：合并四分位右移
    shift_rows = [
        (f"箱子数 {k}", pooled[str(k)]["n"], pooled[str(k)]["q1"],
         pooled[str(k)]["median"], pooled[str(k)]["q3"], "b" if k == 2 else "o")
        for k in (2, 3)]
    shift_svg = range_bar_svg(shift_rows, None, "四分位区间随箱子数右移")

    # 图3：各批 × 箱子数
    batch_rows = []
    for b in res["meta"]["batches"]:
        for k in (2, 3):
            g = groups[b][str(k)]
            batch_rows.append((f"{b} · 箱子{k}", g["n"], g["q1"], g["median"], g["q3"],
                               "b" if k == 2 else "o"))
    batch_svg = range_bar_svg(batch_rows, None, "各批四分位区间")

    # 数据表
    def table_rows():
        head = ("<thead><tr><th>批次</th><th>箱子数</th><th>样本量</th><th>Q1</th><th>中位数</th>"
                "<th>Q3</th><th>均值</th><th>标准差</th><th>偏态 g1</th><th>正态 μ</th>"
                "<th>正态 σ</th><th>卡方</th><th>df</th></tr></thead><tbody>")
        r = [head]
        for b in res["meta"]["batches"] + ["合并"]:
            src = pooled if b == "合并" else groups[b]
            for k in (2, 3):
                g = src[str(k)]
                f = g["fit"]
                r.append("<tr>" + "".join(f"<td>{esc(v)}</td>" for v in (
                    b, k, g["n"], fmt(g["q1"]), fmt(g["median"]), fmt(g["q3"]),
                    fmt(g["mean"]), fmt(g["sd"]), fmt(g["skew_g1"]),
                    fmt(f["mu"]), fmt(f["sigma"]),
                    "不适用" if f["chi2"] is None else fmt(f["chi2"]),
                    "不适用" if f["df"] == 0 else f["df"])) + "</tr>")
        r.append("</tbody>")
        return "".join(r)

    disp_rows = "".join(
        "<tr" + (' class="flag"' if d["flagged"] else "") + ">" + "".join(f"<td>{esc(v)}</td>" for v in (
            d["batch"], d["boxes"], d["n"], fmt(d["q1"]), fmt(d["ref_q1"]),
            f'{d["disp_q1"]*100:.1f}%', fmt(d["q3"]), fmt(d["ref_q3"]),
            f'{d["disp_q3"]*100:.1f}%', "是" if d["flagged"] else "否")) + "</tr>"
        for d in res["displacement"])

    html = f"""<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>最短解长度（推动次数）分布仪表盘</title>
<style>
.viz-root {{
  color-scheme: light;
  --surface-1: #fcfcfb; --page: #f9f9f7;
  --text-primary: #0b0b0b; --text-secondary: #52514e; --muted: #898781;
  --grid: #e1e0d9; --axis: #c3c2b7; --border: rgba(11,11,11,0.10);
  --blue: {BLUE_L}; --orange: {ORANGE_L};
}}
@media (prefers-color-scheme: dark) {{
  :root:where(:not([data-theme="light"])) .viz-root {{
    color-scheme: dark;
    --surface-1: #1a1a19; --page: #0d0d0d;
    --text-primary: #f0efec; --text-secondary: #c3c2b7; --muted: #898781;
    --grid: #2c2c2a; --axis: #383835; --border: rgba(255,255,255,0.10);
    --blue: {BLUE_D}; --orange: {ORANGE_D};
  }}
}}
:root[data-theme="dark"] .viz-root {{
  color-scheme: dark;
  --surface-1: #1a1a19; --page: #0d0d0d;
  --text-primary: #f0efec; --text-secondary: #c3c2b7; --muted: #898781;
  --grid: #2c2c2a; --axis: #383835; --border: rgba(255,255,255,0.10);
  --blue: {BLUE_D}; --orange: {ORANGE_D};
}}
* {{ box-sizing: border-box; }}
body {{ margin:0; background:var(--page); color:var(--text-primary);
  font: 14px/1.55 system-ui,-apple-system,"Segoe UI",sans-serif; }}
.viz-root {{ max-width:1180px; margin:0 auto; padding:32px 28px 56px; }}
h1 {{ font-size:22px; margin:0 0 4px; }}
.sub {{ color:var(--text-secondary); margin:0 0 28px; font-size:13px; }}
h2 {{ font-size:16px; margin:34px 0 12px; }}
.grid2 {{ display:grid; grid-template-columns:1fr 1fr; gap:20px; }}
@media (max-width:900px) {{ .grid2 {{ grid-template-columns:1fr; }} }}
figure {{ margin:0; background:var(--surface-1); border:1px solid var(--border);
  border-radius:12px; padding:16px 16px 8px; }}
figcaption {{ font-weight:600; margin-bottom:6px; }}
svg {{ width:100%; height:auto; display:block; }}
.grid {{ stroke:var(--grid); stroke-width:1; }}
.axis {{ stroke:var(--axis); stroke-width:1; }}
.tick {{ fill:var(--muted); font-size:11px; font-variant-numeric:tabular-nums; }}
.axis-label {{ fill:var(--text-secondary); font-size:12px; }}
.muted {{ fill:var(--muted); }}
.val {{ fill:var(--text-secondary); font-weight:600; }}
.fill-b {{ fill:var(--blue); }} .fill-o {{ fill:var(--orange); }}
.bar rect {{ transition:opacity .12s; }}
.bar:hover rect, .bar:focus rect {{ opacity:.82; }}
.normline {{ fill:none; stroke-width:2; stroke-linejoin:round; stroke-linecap:round; }}
.norm-b {{ stroke:var(--blue); }} .norm-o {{ stroke:var(--orange); }}
.range {{ opacity:.9; }}
.median {{ stroke:var(--surface-1); stroke-width:2.5; }}
.legend {{ display:flex; gap:18px; align-items:center; margin:6px 0 0; font-size:12px;
  color:var(--text-secondary); flex-wrap:wrap; }}
.key {{ display:inline-flex; align-items:center; gap:6px; }}
.sw {{ width:12px; height:12px; border-radius:3px; display:inline-block; }}
table {{ border-collapse:collapse; width:100%; font-size:12.5px; background:var(--surface-1);
  border:1px solid var(--border); border-radius:12px; overflow:hidden;
  font-variant-numeric:tabular-nums; }}
th,td {{ padding:7px 10px; text-align:right; border-bottom:1px solid var(--grid); }}
th:first-child,td:first-child, th:nth-child(2),td:nth-child(2) {{ text-align:left; }}
thead th {{ background:var(--page); color:var(--text-secondary); font-weight:600; }}
tr.flag td {{ color:var(--text-primary); font-weight:600; }}
tr.flag td:last-child {{ color:var(--orange); }}
.note {{ color:var(--text-secondary); font-size:12.5px; margin:8px 0 0; }}
</style>
</head>
<body>
<div class="viz-root">
  <h1>最短解长度分布（长度按推动次数计）</h1>
  <p class="sub">同一生成器、三套种子（B1/B2/B3），箱子数取 2 与 3；共 620 个可解去重关卡，
  推动次数均经独立求解器复核。四分位为线性插值（R type 7），上下端各报一数。</p>

  <h2>1. 分档频数与正态拟合（右偏与右尾）</h2>
  <div class="grid2">{faceted}</div>
  <div class="legend">
    <span class="key"><span class="sw" style="background:var(--blue)"></span>箱子数 2</span>
    <span class="key"><span class="sw" style="background:var(--orange)"></span>箱子数 3</span>
    <span class="key">曲线为各组正态拟合 N(μ,σ)；悬停柱体看实测/期望/残差</span>
  </div>

  <h2>2. 四分位区间随箱子数整体右移（三批合并）</h2>
  <figure>{shift_svg}</figure>
  <p class="note">条体为 Q1–Q3，白线为中位数；两端数字即四分位上下端。</p>

  <h2>3. 各批四分位区间与位移（阈值 20%）</h2>
  <figure>{batch_svg}</figure>

  <h2>4. 完整统计数据</h2>
  <table>{table_rows()}</table>

  <h2>5. 批次四分位相对合并参考的位移</h2>
  <table><thead><tr><th>批次</th><th>箱子数</th><th>样本量</th><th>Q1</th><th>参考Q1</th>
    <th>Q1位移</th><th>Q3</th><th>参考Q3</th><th>Q3位移</th><th>超20%</th></tr></thead>
  <tbody>{disp_rows}</tbody></table>
</div>
</body>
</html>"""
    open(OUT, "w", encoding="utf-8").write(html)
    print("wrote", OUT)


if __name__ == "__main__":
    main()
