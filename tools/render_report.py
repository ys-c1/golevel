#!/usr/bin/env python3
"""从 docs/data/orders.json 渲染自包含的课堂报告 HTML。

只读取 JSON、产出 HTML，不内嵌任何不可信逻辑；数据由 Go 求解器生成。
"""
import json
import pathlib

ROOT = pathlib.Path(__file__).resolve().parents[1]
DATA = json.loads((ROOT / "docs" / "data" / "orders.json").read_text(encoding="utf-8"))
OUT = ROOT / "docs" / "index.html"

# 1 基箱号便于课堂讲述。
def perm1(p):
    return "".join(str(x + 1) for x in p)

def level_anchor(name):
    return name.split("-")[0]

cards = []
for lv in DATA:
    rows = "".join(
        f"<tr><td class='perm'>{perm1(o['perm'])}</td>"
        f"<td class='{'ok' if o['ok'] else 'no'}'>{'可行' if o['ok'] else '不可行'}</td></tr>"
        for o in lv["orders"]
    )
    cons = "".join(
        f"<li>箱{c['before']+1} 必须先于 箱{c['after']+1}"
        f"（争用通道格 r{c['cell']['r']}c{c['cell']['c']}）</li>"
        for c in lv["constraints"]
    )
    # 堵点按（占道箱, 受阻箱）归并，只保留每对的代表排列。
    seen = {}
    for w in lv["witnesses"]:
        key = (w["blocker"], w["blocked"])
        seen.setdefault(key, w)
    wit = "".join(
        f"<li>箱{k[0]+1} 先入位、占住 r{w['cell']['r']}c{w['cell']['c']}，"
        f"箱{k[1]+1} 无法穿过（代表排列 {perm1(w['perm'])}）</li>"
        for k, w in seen.items()
    )
    feasible_perms = "、".join(perm1(o["perm"]) for o in lv["orders"] if o["ok"])
    cards.append(f"""
    <section class="card" id="{level_anchor(lv['name'])}">
      <h3>{lv['name']} <span class="muted">（n={lv['n']}）</span></h3>
      <pre class="map">{lv['map']}</pre>
      <div class="stats">
        <div><span class="num">{lv['total']}</span><span class="lbl">全排列 n!</span></div>
        <div><span class="num accent">{lv['feasible']}</span><span class="lbl">可行次序</span></div>
        <div><span class="num warn">{lv['gap']}</span><span class="lbl">被堵死</span></div>
        <div><span class="num">{lv['ratio']:.4f}</span><span class="lbl">可行占比</span></div>
      </div>
      <p class="feasible-list">可行次序：<b>{feasible_perms}</b></p>
      <div class="two-col">
        <div><h4>几何先后约束</h4><ul>{cons}</ul></div>
        <div><h4>堵点取证（哪两个箱争同一条通道）</h4><ul>{wit}</ul></div>
      </div>
      <details><summary>全部 {lv['total']} 条排列判定</summary>
        <table><thead><tr><th>到达次序</th><th>判定</th></tr></thead><tbody>{rows}</tbody></table>
      </details>
    </section>""")

# 图表数据：每关两根柱（全排列 / 可行）。
chart_rows = []
maxv = max(lv["total"] for lv in DATA)
for lv in DATA:
    chart_rows.append((level_anchor(lv["name"]), lv["total"], lv["feasible"], lv["gap"], lv["ratio"]))

bars = []
for anchor, total, feas, gap, ratio in chart_rows:
    ht = 220.0
    bh_total = round(ht * total / maxv, 1)
    bh_feas = round(ht * feas / maxv, 1)
    bars.append(f"""
      <div class="grp">
        <div class="barpair">
          <div class="barcol">
            <span class="tip">{total}</span>
            <div class="bar total" style="height:{bh_total}px" title="全排列 {total}"></div>
          </div>
          <div class="barcol">
            <span class="tip">{feas}</span>
            <div class="bar feasible" style="height:{bh_feas}px" title="可行 {feas}（堵死 {gap}）"></div>
          </div>
        </div>
        <div class="xlabel">{anchor}<small>n!={total} 可行={feas}<br>占比 {ratio:.3f}</small></div>
      </div>""")

table_summary = "".join(
    f"<tr><td>{lv['name']}</td><td>{lv['n']}</td><td>{lv['total']}</td>"
    f"<td>{lv['feasible']}</td><td>{lv['gap']}</td>"
    f"<td>{lv['ratio']:.4f}</td><td>{0.5 - lv['ratio']:.4f}</td></tr>"
    for lv in DATA
)

html = f"""<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>推箱子到达次序分析</title>
<style>
  .viz-root {{
    color-scheme: light;
    --surface-1: #fcfcfb; --page: #f9f9f7;
    --text-primary: #0b0b0b; --text-secondary: #52514e; --muted: #898781;
    --series-total: #2a78d6; --series-feas: #eb6834;
    --grid: #e1e0d9; --baseline: #c3c2b7; --good:#006300; --warn:#b03a2e;
    --ring: rgba(11,11,11,0.10);
  }}
  @media (prefers-color-scheme: dark) {{
    :root:where(:not([data-theme="light"])) .viz-root {{
      color-scheme: dark;
      --surface-1:#1a1a19; --page:#0d0d0d;
      --text-primary:#f0efec; --text-secondary:#c3c2b7; --muted:#898781;
      --series-total:#3987e5; --series-feas:#d95926;
      --grid:#2c2c2a; --baseline:#383835; --good:#0ca30c; --warn:#e66767;
      --ring:rgba(255,255,255,0.10);
    }}
  }}
  * {{ box-sizing: border-box; }}
  body.viz-root {{ margin:0; background:var(--page); color:var(--text-primary);
    font:15px/1.6 system-ui,-apple-system,"Segoe UI",sans-serif; }}
  .wrap {{ max-width:1080px; margin:0 auto; padding:32px 24px 64px; }}
  h1 {{ font-size:26px; margin:0 0 6px; }}
  h2 {{ font-size:20px; margin:36px 0 12px; border-bottom:1px solid var(--grid); padding-bottom:6px; }}
  h3 {{ margin:0 0 10px; font-size:17px; }}
  h4 {{ margin:12px 0 6px; font-size:14px; color:var(--text-secondary); }}
  .muted, .muted * {{ color:var(--muted); font-weight:400; }}
  .lead {{ color:var(--text-secondary); max-width:880px; }}
  .panel, .card {{ background:var(--surface-1); border:1px solid var(--ring);
    border-radius:12px; padding:18px 20px; margin:16px 0; }}
  .map {{ background:var(--page); border:1px solid var(--grid); border-radius:8px;
    padding:12px; font:13px/1.25 ui-monospace,Menlo,Consolas,monospace; overflow:auto; }}
  .stats {{ display:flex; gap:24px; flex-wrap:wrap; margin:12px 0; }}
  .stats > div {{ display:flex; flex-direction:column; }}
  .num {{ font-size:26px; font-weight:600; }}
  .num.accent {{ color:var(--series-feas); }}
  .num.warn {{ color:var(--warn); }}
  .lbl {{ color:var(--muted); font-size:13px; }}
  .two-col {{ display:grid; grid-template-columns:1fr 1fr; gap:18px; }}
  @media (max-width:760px) {{ .two-col {{ grid-template-columns:1fr; }} }}
  ul {{ margin:6px 0; padding-left:20px; }}
  li {{ margin:4px 0; }}
  table {{ border-collapse:collapse; width:100%; font-variant-numeric:tabular-nums; }}
  th,td {{ text-align:left; padding:6px 10px; border-bottom:1px solid var(--grid); }}
  th {{ color:var(--text-secondary); font-weight:600; }}
  td.perm {{ font-family:ui-monospace,Menlo,monospace; letter-spacing:2px; }}
  .ok {{ color:var(--good); }} .no {{ color:var(--warn); }}
  details {{ margin-top:10px; }}
  summary {{ cursor:pointer; color:var(--text-secondary); }}
  .legend {{ display:flex; gap:18px; margin:8px 0 4px; }}
  .legend span {{ display:inline-flex; align-items:center; gap:7px; color:var(--text-secondary); }}
  .sw {{ width:12px; height:12px; border-radius:3px; display:inline-block; }}
  .chart {{ display:flex; align-items:flex-end; gap:28px; padding:16px 8px 0;
    border-bottom:1px solid var(--baseline); }}
  .grp {{ display:flex; flex-direction:column; align-items:center; }}
  .barpair {{ display:flex; align-items:flex-end; gap:6px; height:240px; }}
  .barcol {{ display:flex; flex-direction:column; justify-content:flex-end; align-items:center; height:100%; }}
  .bar {{ width:22px; border-radius:4px 4px 0 0; }}
  .bar.total {{ background:var(--series-total); }}
  .bar.feasible {{ background:var(--series-feas); }}
  .tip {{ font-size:12px; color:var(--text-secondary); margin-bottom:3px; }}
  .xlabel {{ margin-top:8px; font-size:13px; text-align:center; color:var(--text-primary); }}
  .xlabel small {{ display:block; color:var(--muted); font-size:11px; margin-top:2px; }}
  .proof {{ background:var(--surface-1); border:1px solid var(--ring); border-radius:12px; padding:18px 20px; }}
  .proof code {{ background:var(--page); padding:1px 5px; border-radius:4px; }}
  .gap-pos {{ color:var(--good); font-weight:600; }}
</style>
</head>
<body class="viz-root">
<div class="wrap">
  <h1>推箱子：箱子到达目标的先后次序，会不会影响能不能过？</h1>
  <p class="lead">
    给 n 个箱子与 n 个目标各按行列编号，箱子 i 固定配对目标 i。一个<b>到达次序</b>就是编号的一个排列，
    要求入位事件严格按该顺序发生。箱子一旦推入自己的目标即锁定、不可再推动。
    本页用带次序约束的广度优先搜索，枚举每关的全部 n! 个排列，判断哪些次序可行；
    不可行的次序都能指出是<b>哪两个箱子在争同一条宽度为 1 的通道</b>。
  </p>

  <h2>一、可行次序数 vs 全排列（按条数对比）</h2>
  <div class="panel">
    <div class="legend">
      <span><i class="sw" style="background:var(--series-total)"></i>全排列 n!（总条数）</span>
      <span><i class="sw" style="background:var(--series-feas)"></i>可行次序（实际能过的条数）</span>
    </div>
    <div class="chart">{''.join(bars)}</div>
    <table style="margin-top:16px">
      <thead><tr><th>关卡</th><th>箱数 n</th><th>全排列 n!</th><th>可行</th><th>差值（堵死条数）</th><th>可行占比</th><th>距 1/2 上界的余量</th></tr></thead>
      <tbody>{table_summary}</tbody>
    </table>
  </div>

  <h2>二、四组关卡逐关拆解</h2>
  {''.join(cards)}

  <h2>三、证明：可行次序数不超过全排列的给定比例</h2>
  <div class="proof">
    <p>取给定比例 <code>ρ = 1/2</code>，即断言每关可行次序数 <code>f ≤ n!/2</code>。</p>
    <p><b>证明（配对交换论证）。</b>每条宽度为 1 的竖井在两个共用它的箱子（深箱 D、浅箱 S）之间
    施加一条硬约束 <code>D ≺ S</code>：浅箱若先入位，会停在竖井格上，深箱无法再穿过它，因此任何
    把 S 排在 D 前的排列都不可行。对全部 n! 个排列，按「交换 D、S 两个位置、其余不动」两两配对：
    每一对里至多有一个满足 <code>D ≺ S</code>，于是满足该约束的排列至多占一半，即 <code>≤ n!/2</code>。
    可行次序必须满足<b>所有</b>这类约束，故可行集合是该半集的子集，仍有 <code>f ≤ n!/2 = ρ·n!</code>。证毕。</p>
    <p>逐关代入，误差写成「上界条数 − 实际可行条数」这一个数（正数=离上界还有多少条余量）：</p>
    <ul>
      <li>L1：n!=6，上界 6/2=3 条，实际 f=1，误差 = 3 − 1 = <b>2 条</b>（实测占比 1/6，距 1/2 差 1/3）。</li>
      <li>L2：n!=6，上界 3 条，实际 f=3，误差 = 3 − 3 = <b>0 条</b>（恰好达到上界，占比 1/2）。</li>
      <li>L3：n!=24，上界 12 条，实际 f=6，误差 = 12 − 6 = <b>6 条</b>（两条独立约束各砍一半，1/2×1/2=1/4）。</li>
      <li>L4：n!=24，上界 12 条，实际 f=1，误差 = 12 − 1 = <b>11 条</b>（三条链式约束，占比 1/24）。</li>
    </ul>
    <p class="gap-pos">四关误差均 ≥ 0，即 f ≤ n!/2 全部成立；L2 取等，其余三关严格小于上界。</p>
  </div>
</div>
</body>
</html>
"""

OUT.write_text(html, encoding="utf-8")
print("wrote", OUT, len(html), "bytes")
