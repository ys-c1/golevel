#!/usr/bin/env python3
"""绘制四组有解占比与 Wilson 95% 区间的汇总图（PNG + SVG）。

读取 summary.json，按组画点估计与误差棒，并叠加池化占比参考线。
用法: python3 -I render_summary.py <results-dir> <out-dir>
"""
import json
import os
import sys

from PIL import Image, ImageDraw, ImageFont

SURFACE = (252, 252, 251)
INK = (11, 11, 11)
MUTED = (82, 81, 78)
GRID = (225, 224, 220)
BLUE = (42, 120, 214)
RED = (208, 59, 59)
POOL = (27, 175, 122)
FONT = "/home/ys/.local/share/fonts/NotoSansCJKsc-Regular.ttf"
MONO = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"

W, H = 1180, 760
ML, MR, MT, MB = 110, 60, 180, 130


def font(size, mono=False):
    return ImageFont.truetype(MONO if mono else FONT, size)


def render(summary, png_path, svg_path):
    groups = summary["groups"]
    pooled = summary["pooled"]
    img = Image.new("RGB", (W, H), SURFACE)
    d = ImageDraw.Draw(img)
    f_title, f_sub = font(32), font(20)
    f_axis, f_lab, f_val = font(22), font(20), font(18)

    d.text((ML, 30), "四组可行起点的有解占比与 Wilson 95% 置信区间", fill=INK, font=f_title)
    d.text((ML, 78), f"统计口径：按可行起点数（非关卡数）；池化 {pooled['starts']} 起点、{pooled['solved']} 有解",
           fill=MUTED, font=f_sub)
    d.text((ML, 108), f"绿色横线＝池化有解占比 {pooled['ratio']:.4f}，95% 区间 [{pooled['wilson95']['low']:.4f}, {pooled['wilson95']['high']:.4f}]",
           fill=POOL, font=f_sub)

    # 绘图区
    x0, x1 = ML, W - MR
    y0, y1 = MT, H - MB
    # y 轴 0..0.6
    ymax = 0.6
    def Y(v):
        return y1 - (v / ymax) * (y1 - y0)

    # 网格与 y 轴刻度
    for i in range(7):
        v = i * 0.1
        yy = Y(v)
        d.line([x0, yy, x1, yy], fill=GRID, width=1)
        d.text((ML - 58, yy - 12), f"{v:.1f}", fill=MUTED, font=f_axis)
    # 轴框
    d.line([x0, y0, x0, y1], fill=MUTED, width=2)
    d.line([x0, y1, x1, y1], fill=MUTED, width=2)
    d.text((ML - 92, y0 - 30), "有解占比", fill=INK, font=f_lab)

    # 池化参考线（数值已在副标题给出，线本身不再内嵌文字，避免与柱体重叠）
    n_groups = len(groups)
    slot = (x1 - x0) / n_groups
    py = Y(pooled["ratio"])
    d.line([x0, py, x1, py], fill=POOL, width=2)

    bar_w = 64
    svg = [f'<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{H}" viewBox="0 0 {W} {H}" font-family="Noto Sans CJK SC, sans-serif">',
           f'<rect width="{W}" height="{H}" fill="rgb{SURFACE}"/>',
           f'<text x="{ML}" y="58" font-size="32" font-weight="bold" fill="rgb{INK}">四组可行起点的有解占比与 Wilson 95% 置信区间</text>',
           f'<text x="{ML}" y="100" font-size="20" fill="rgb{MUTED}">统计口径：按可行起点数（非关卡数）；池化 {pooled["starts"]} 起点、{pooled["solved"]} 有解</text>',
           f'<text x="{ML}" y="130" font-size="20" fill="rgb{POOL}">绿色横线＝池化有解占比 {pooled["ratio"]:.4f}，95% 区间 [{pooled["wilson95"]["low"]:.4f}, {pooled["wilson95"]["high"]:.4f}]</text>']
    for i in range(7):
        v = i * 0.1
        yy = Y(v)
        svg.append(f'<line x1="{x0}" y1="{yy:.1f}" x2="{x1}" y2="{yy:.1f}" stroke="rgb{GRID}" stroke-width="1"/>')
        svg.append(f'<text x="{ML-58}" y="{yy+7:.1f}" font-size="22" fill="rgb{MUTED}">{v:.1f}</text>')
    svg.append(f'<line x1="{x0}" y1="{y0}" x2="{x0}" y2="{y1}" stroke="rgb{MUTED}" stroke-width="2"/>')
    svg.append(f'<line x1="{x0}" y1="{y1}" x2="{x1}" y2="{y1}" stroke="rgb{MUTED}" stroke-width="2"/>')
    svg.append(f'<line x1="{x0}" y1="{py:.1f}" x2="{x1}" y2="{py:.1f}" stroke="rgb{POOL}" stroke-width="2"/>')

    for i, g in enumerate(groups):
        cx = x0 + slot * (i + 0.5)
        ratio, lo, hi = g["ratio"], g["wilson95"]["low"], g["wilson95"]["high"]
        cy, cylo, cyhi = Y(ratio), Y(lo), Y(hi)
        color = BLUE
        # 误差棒
        d.line([cx, cylo, cx, cyhi], fill=color, width=3)
        d.line([cx - 18, cylo, cx + 18, cylo], fill=color, width=3)
        d.line([cx - 18, cyhi, cx + 18, cyhi], fill=color, width=3)
        # 点（柱）
        d.rectangle([cx - bar_w // 2, cy, cx + bar_w // 2, y1], fill=tuple(int(0.82 * c + 0.18 * 252) for c in color), outline=color, width=3)
        d.ellipse([cx - 9, cy - 9, cx + 9, cy + 9], fill=color)
        # 数值标注
        d.text((cx - 70, cy - 42), f"{ratio:.4f}", fill=INK, font=f_val)
        d.text((cx - 78, cyhi - 42), f"[{lo:.3f},{hi:.3f}]", fill=MUTED, font=font(16, mono=True))
        # x 轴标签
        label = f"{g['name']}\n{g['rows']}×{g['cols']} n={g['starts']}"
        d.text((cx - 78, y1 + 18), f"{g['name']}", fill=INK, font=f_lab)
        d.text((cx - 64, y1 + 50), f"{g['rows']}×{g['cols']} n={g['starts']}", fill=MUTED, font=f_val)
        svg.append(f'<line x1="{cx:.1f}" y1="{cylo:.1f}" x2="{cx:.1f}" y2="{cyhi:.1f}" stroke="rgb{color}" stroke-width="3"/>')
        svg.append(f'<line x1="{cx-18:.1f}" y1="{cylo:.1f}" x2="{cx+18:.1f}" y2="{cylo:.1f}" stroke="rgb{color}" stroke-width="3"/>')
        svg.append(f'<line x1="{cx-18:.1f}" y1="{cyhi:.1f}" x2="{cx+18:.1f}" y2="{cyhi:.1f}" stroke="rgb{color}" stroke-width="3"/>')
        svg.append(f'<rect x="{cx-bar_w/2:.1f}" y="{cy:.1f}" width="{bar_w}" height="{y1-cy:.1f}" fill="rgb{color}" fill-opacity="0.18" stroke="rgb{color}" stroke-width="3"/>')
        svg.append(f'<circle cx="{cx:.1f}" cy="{cy:.1f}" r="9" fill="rgb{color}"/>')
        svg.append(f'<text x="{cx-70:.1f}" y="{cy-18:.1f}" font-size="18" fill="rgb{INK}">{ratio:.4f}</text>')
        svg.append(f'<text x="{cx-78:.1f}" y="{cyhi-18:.1f}" font-size="16" font-family="monospace" fill="rgb{MUTED}">[{lo:.3f},{hi:.3f}]</text>')
        svg.append(f'<text x="{cx-78:.1f}" y="{y1+38:.1f}" font-size="20" fill="rgb{INK}">{g["name"]}</text>')
        svg.append(f'<text x="{cx-64:.1f}" y="{y1+70:.1f}" font-size="18" fill="rgb{MUTED}">{g["rows"]}×{g["cols"]} n={g["starts"]}</text>')

    # 图例
    ly = H - 36
    d.rectangle([ML, ly - 14, ML + 26, ly + 12], fill=tuple(int(0.82 * c + 0.18 * 252) for c in BLUE), outline=BLUE, width=2)
    d.text((ML + 36, ly - 12), "点估计（按起点数）", fill=INK, font=f_val)
    d.line([ML + 250, ly, ML + 300, ly], fill=BLUE, width=3)
    d.ellipse([ML + 266, ly - 8, ML + 282, ly + 8], fill=BLUE)
    d.text((ML + 312, ly - 12), "Wilson 95% 误差棒", fill=INK, font=f_val)
    d.line([ML + 540, ly, ML + 590, ly], fill=POOL, width=2)
    d.text((ML + 602, ly - 12), "池化占比参考线", fill=INK, font=f_val)
    svg.append(f'<rect x="{ML}" y="{ly-14}" width="26" height="26" fill="rgb{BLUE}" fill-opacity="0.18" stroke="rgb{BLUE}" stroke-width="2"/>')
    svg.append(f'<text x="{ML+36}" y="{ly+8}" font-size="18" fill="rgb{INK}">点估计（按起点数）</text>')
    svg.append(f'<line x1="{ML+250}" y1="{ly}" x2="{ML+300}" y2="{ly}" stroke="rgb{BLUE}" stroke-width="3"/>')
    svg.append(f'<circle cx="{ML+274}" cy="{ly}" r="8" fill="rgb{BLUE}"/>')
    svg.append(f'<text x="{ML+312}" y="{ly+8}" font-size="18" fill="rgb{INK}">Wilson 95% 误差棒</text>')
    svg.append(f'<line x1="{ML+540}" y1="{ly}" x2="{ML+590}" y2="{ly}" stroke="rgb{POOL}" stroke-width="2"/>')
    svg.append(f'<text x="{ML+602}" y="{ly+8}" font-size="18" fill="rgb{INK}">池化占比参考线</text>')
    svg.append("</svg>")

    img.save(png_path)
    with open(svg_path, "w", encoding="utf-8") as f:
        f.write("\n".join(svg))


def main(results_dir, out_dir):
    with open(os.path.join(results_dir, "summary.json"), encoding="utf-8") as f:
        summary = json.load(f)
    png = os.path.join(out_dir, "summary_ratios.png")
    svg = os.path.join(out_dir, "summary_ratios.svg")
    render(summary, png, svg)
    print("wrote", png, "and", svg)


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2])
