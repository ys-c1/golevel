import json
d=json.load(open('artifacts/solvability/summary.json'))
gs=d['seedGroups']
K=sum(g['solvable'] for g in gs);N=sum(g['total'] for g in gs);pool=100*K/N
W,H=980,430
ml,mr,mt,mb=90,40,56,64
pw,ph=W-ml-mr,H-mt-mb
lo=min(g['loPct'] for g in gs); hi=max(g['hiPct'] for g in gs)
lo-=0.5; hi+=0.5
def y(v): return mt+ph*(hi-v)/(hi-lo)
def x(i): return ml+pw*(i+0.5)/len(gs)
out=[]
out.append(f'<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{H}" viewBox="0 0 {W} {H}" font-family="ui-sans-serif,system-ui,sans-serif">')
out.append(f'<rect width="{W}" height="{H}" fill="#ffffff"/>')
out.append(f'<text x="{ml}" y="28" font-size="15" fill="#1a202c" font-weight="600">四组种子的可解率与 95% Wilson 区间（每组含两种尺寸，共 2400 关）</text>')
# y grid
import math
t0=math.ceil(lo*2)/2
for k in range(int((hi-t0)/0.5)+1):
    t=t0+0.5*k
    yy=y(t)
    out.append(f'<line x1="{ml}" y1="{yy:.1f}" x2="{ml+pw}" y2="{yy:.1f}" stroke="#e2e8f0" stroke-width="1"/>')
    out.append(f'<text x="{ml-10}" y="{yy+4:.1f}" font-size="11" fill="#4a5568" text-anchor="end">{t:.1f}</text>')
out.append(f'<text x="20" y="{mt+ph/2}" font-size="12" fill="#4a5568" transform="rotate(-90 20 {mt+ph/2})" text-anchor="middle">可解率 (%)</text>')
# pooled line
out.append(f'<line x1="{ml}" y1="{y(pool):.1f}" x2="{ml+pw}" y2="{y(pool):.1f}" stroke="#c53030" stroke-dasharray="5 4" stroke-width="1.2"/>')
out.append(f'<text x="{ml+pw}" y="{y(pool)-6:.1f}" font-size="11" fill="#c53030" text-anchor="end">合并 {pool:.2f}%</text>')
for i,g in enumerate(gs):
    cx=x(i); y0=y(g['loPct']); y1=y(g['hiPct']); ym=y(g['ratePct'])
    out.append(f'<line x1="{cx:.1f}" y1="{y0:.1f}" x2="{cx:.1f}" y2="{y1:.1f}" stroke="#2b6cb0" stroke-width="14" stroke-linecap="butt"/>')
    out.append(f'<line x1="{cx-9:.1f}" y1="{y0:.1f}" x2="{cx+9:.1f}" y2="{y0:.1f}" stroke="#2b6cb0" stroke-width="2"/>')
    out.append(f'<line x1="{cx-9:.1f}" y1="{y1:.1f}" x2="{cx+9:.1f}" y2="{y1:.1f}" stroke="#2b6cb0" stroke-width="2"/>')
    out.append(f'<circle cx="{cx:.1f}" cy="{ym:.1f}" r="5" fill="#1a365d"/>')
    out.append(f'<text x="{cx+14:.1f}" y="{ym+4:.1f}" font-size="11" fill="#1a365d">{g["ratePct"]:.2f}%</text>')
    out.append(f'<text x="{cx:.1f}" y="{mt+ph+22:.1f}" font-size="12" fill="#2d3748" text-anchor="middle">{g["block"]}</text>')
    out.append(f'<text x="{cx:.1f}" y="{mt+ph+40:.1f}" font-size="10" fill="#718096" text-anchor="middle">{", ".join(map(str,g["seeds"]))}</text>')
if any(g['outside'] for g in gs):
    i=[j for j,g in enumerate(gs) if g['outside']][0]; cx=x(i)
    out.append(f'<text x="{cx:.1f}" y="{y(gs[i]["ratePct"])+22:.1f}" font-size="10" fill="#c53030" text-anchor="middle">点估计落在留一区间外</text>')
out.append('</svg>')
open('artifacts/solvability/four-seeds.svg','w').write("\n".join(out))
print("saved")
