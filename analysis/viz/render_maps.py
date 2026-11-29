#!/usr/bin/env python3
"""把每个关卡的不可解起点逐格画成地图（PNG + SVG 双格式）。

每个可行起点格按可解/不可解着色并标注 (行,列) 坐标，便于核对；
墙、箱子、目标分别用纹理与符号区分，颜色不单独承载含义。
用法: python3 -I render_maps.py <results-dir> <out-dir>
"""
import json
import os
import sys

from PIL import Image, ImageDraw, ImageFont

# dataviz 参考调色板（light 模式）
SURFACE = (252, 252, 251)
INK = (11, 11, 11)
MUTED = (82, 81, 78)
SOLVABLE = (42, 120, 214)      # series-1 blue
UNSOLVABLE = (208, 59, 59)     # status critical red
WALL = (60, 60, 64)
WALL_HATCH = (32, 32, 36)
BOX = (235, 161, 0)            # series-4 yellow
GOAL = (27, 175, 122)          # series-3 aqua
SOLVABLE_FILL = (214, 232, 250)
UNSOLVABLE_FILL = (250, 222, 222)

CELL = 64
MARGIN = 96
LEGEND_H = 200

FONT_PATH = "/home/ys/.local/share/fonts/NotoSansCJKsc-Regular.ttf"
FONT_BOLD = "/home/ys/.local/share/fonts/NotoSansCJKsc-Regular.ttf"  # 同文件，粗体用 stroke_width 模拟
MONO = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"


def load_font(path, size):
    return ImageFont.truetype(path, size)


def bold_text(d, xy, text, fill, font):
    """用描边模拟粗体（系统只有 Regular 字重的 CJK 字体）。"""
    d.text(xy, text, fill=fill, font=font, stroke_width=1, stroke_fill=fill)


def cell_kind(lv, r, c, cell_map):
    """优先识别实体（箱/目标），再识别墙与起点状态。"""
    lines = lv["text"].split("\n")
    ch = lines[r][c] if c < len(lines[r]) else " "
    if ch in "$*":
        return "box"
    if ch in ".+":
        return "goal"
    if ch == "#":
        return "wall"
    if (r, c) in cell_map:
        return "solvable" if cell_map[(r, c)]["solvable"] else "unsolvable"
    return "floor"


def render_png(lv, out_path):
    rows, cols = lv["rows"], lv["cols"]
    cell_map = {(c["r"], c["c"]): c for c in lv["cells"]}
    width = MARGIN * 2 + cols * CELL
    height = MARGIN * 2 + rows * CELL + LEGEND_H
    img = Image.new("RGB", (width, height), SURFACE)
    d = ImageDraw.Draw(img)
    f_title = load_font(FONT_BOLD, 30)
    f_axis = load_font(FONT_BOLD, 20)
    f_coord = load_font(MONO, 15)
    f_mark = load_font(FONT_BOLD, 30)
    f_leg = load_font(FONT_PATH, 20)
    f_leg_b = load_font(FONT_BOLD, 22)

    bold_text(d, (MARGIN, 24), f"{lv['name']}  ({rows}x{cols})  不可解起点逐格分布", INK, f_title)
    sub = f"可行起点 {lv['startCount']}  有解 {lv['solvedCount']}  不可解 {lv['unsolvableCount']}  有解占比 {lv['solvedCount']/lv['startCount']:.4f}"
    d.text((MARGIN, 60), sub, fill=MUTED, font=f_leg)

    x0, y0 = MARGIN, MARGIN + 30
    # 轴标签（列号在顶部，行号在左侧）
    for c in range(cols):
        bold_text(d, (x0 + c * CELL + CELL // 2 - 6, y0 - 34), str(c), MUTED, f_axis)
    for r in range(rows):
        bold_text(d, (x0 - 34, y0 + r * CELL + CELL // 2 - 12), str(r), MUTED, f_axis)

    for r in range(rows):
        for c in range(cols):
            x, y = x0 + c * CELL, y0 + r * CELL
            kind = cell_kind(lv, r, c, cell_map)
            if kind == "wall":
                # 在独立图层上画墙与 45 度斜纹，贴回时天然裁剪到本格，
                # 避免斜线越界覆盖相邻的箱/目标格。
                tile = Image.new("RGB", (CELL, CELL), WALL)
                td = ImageDraw.Draw(tile)
                for k in range(-CELL, CELL * 2, 14):
                    td.line([k, 0, k - CELL, CELL], fill=WALL_HATCH, width=2)
                img.paste(tile, (x, y))
                continue
            if kind == "unsolvable":
                d.rectangle([x, y, x + CELL, y + CELL], fill=UNSOLVABLE_FILL, outline=UNSOLVABLE, width=3)
                d.text((x + CELL // 2 - 12, y + 8), "✕", fill=UNSOLVABLE, font=f_mark)
            elif kind == "solvable":
                d.rectangle([x, y, x + CELL, y + CELL], fill=SOLVABLE_FILL, outline=SOLVABLE, width=3)
                d.text((x + CELL // 2 - 10, y + 8), "✓", fill=SOLVABLE, font=f_mark)
            else:
                d.rectangle([x, y, x + CELL, y + CELL], fill=SURFACE, outline=(210, 210, 208), width=1)
            if kind in ("box",):
                # 整格不透光底色，彻底盖住墙斜纹，再画箱体
                d.rectangle([x, y, x + CELL, y + CELL], fill=SURFACE, outline=(210, 210, 208), width=1)
                d.ellipse([x + 14, y + 14, x + CELL - 14, y + CELL - 14], fill=BOX, outline=INK, width=2)
                d.text((x + CELL // 2 - 11, y + CELL // 2 - 16), "$", fill=INK, font=f_mark)
            if kind == "goal":
                d.rectangle([x, y, x + CELL, y + CELL], fill=SURFACE, outline=(210, 210, 208), width=1)
                d.ellipse([x + 18, y + 18, x + CELL - 18, y + CELL - 18], outline=GOAL, width=4)
                d.text((x + CELL // 2 - 8, y + CELL // 2 - 14), ".", fill=GOAL, font=f_mark)
            if kind in ("solvable", "unsolvable"):
                d.text((x + 6, y + CELL - 24), f"{r},{c}", fill=INK, font=f_coord)

    # 图例（自动换行，避免宽关卡时最后一项被画布边缘裁切）
    legends = [
        ("✓ 可解起点", SOLVABLE_FILL, SOLVABLE),
        ("✕ 不可解起点", UNSOLVABLE_FILL, UNSOLVABLE),
        ("$ 箱子", BOX, INK),
        (". 目标", SURFACE, GOAL),
        ("# 墙(斜纹)", WALL, WALL_HATCH),
    ]
    max_x = x0 + cols * CELL
    lx, ly = x0, y0 + rows * CELL + 28
    for label, fill, outline in legends:
        step = 44 + int(d.textlength(label, font=f_leg)) + 28
        if lx + step > max_x:
            lx = x0
            ly += 48
        d.rectangle([lx, ly, lx + 34, ly + 34], fill=fill, outline=outline, width=3)
        d.text((lx + 44, ly + 4), label, fill=INK, font=f_leg)
        lx += step
    img.save(out_path)


def render_svg(lv, out_path):
    rows, cols = lv["rows"], lv["cols"]
    cell_map = {(c["r"], c["c"]): c for c in lv["cells"]}
    x0, y0 = 96, 130
    w, h = x0 * 2 + cols * CELL, y0 + rows * CELL + 220
    parts = [f'<svg xmlns="http://www.w3.org/2000/svg" width="{w}" height="{h}" viewBox="0 0 {w} {h}" font-family="Noto Sans CJK SC, DejaVu Sans, sans-serif">']
    parts.append(f'<rect width="{w}" height="{h}" fill="rgb{SURFACE}"/>')
    parts.append(f'<text x="{x0}" y="44" font-size="30" font-weight="bold" fill="rgb{INK}">{lv["name"]} ({rows}x{cols}) 不可解起点逐格分布</text>')
    ratio = lv["solvedCount"] / lv["startCount"]
    parts.append(f'<text x="{x0}" y="78" font-size="20" fill="rgb{MUTED}">可行起点 {lv["startCount"]} 有解 {lv["solvedCount"]} 不可解 {lv["unsolvableCount"]} 有解占比 {ratio:.4f}</text>')
    for c in range(cols):
        parts.append(f'<text x="{x0 + c*CELL + CELL//2}" y="{y0-14}" font-size="20" font-weight="bold" fill="rgb{MUTED}" text-anchor="middle">{c}</text>')
    for r in range(rows):
        parts.append(f'<text x="{x0-16}" y="{y0 + r*CELL + CELL//2 + 7}" font-size="20" font-weight="bold" fill="rgb{MUTED}" text-anchor="middle">{r}</text>')

    clip_defs = []
    clip_id = 0
    for r in range(rows):
        for c in range(cols):
            x, y = x0 + c * CELL, y0 + r * CELL
            kind = cell_kind(lv, r, c, cell_map)
            if kind == "wall":
                cid = f"clip{clip_id}"
                clip_id += 1
                clip_defs.append(f'<clipPath id="{cid}"><rect x="{x}" y="{y}" width="{CELL}" height="{CELL}"/></clipPath>')
                parts.append(f'<rect x="{x}" y="{y}" width="{CELL}" height="{CELL}" fill="rgb{WALL}"/>')
                parts.append(f'<g clip-path="url(#{cid})">')
                for k in range(-CELL, CELL * 2, 14):
                    parts.append(f'<line x1="{x+k}" y1="{y}" x2="{x+k-CELL}" y2="{y+CELL}" stroke="rgb{WALL_HATCH}" stroke-width="2"/>')
                parts.append('</g>')
                continue
            if kind == "unsolvable":
                parts.append(f'<rect x="{x}" y="{y}" width="{CELL}" height="{CELL}" fill="rgb{UNSOLVABLE_FILL}" stroke="rgb{UNSOLVABLE}" stroke-width="3"/>')
                parts.append(f'<text x="{x+CELL//2}" y="{y+34}" font-size="30" font-weight="bold" fill="rgb{UNSOLVABLE}" text-anchor="middle">✕</text>')
            elif kind == "solvable":
                parts.append(f'<rect x="{x}" y="{y}" width="{CELL}" height="{CELL}" fill="rgb{SOLVABLE_FILL}" stroke="rgb{SOLVABLE}" stroke-width="3"/>')
                parts.append(f'<text x="{x+CELL//2}" y="{y+34}" font-size="30" font-weight="bold" fill="rgb{SOLVABLE}" text-anchor="middle">✓</text>')
            else:
                parts.append(f'<rect x="{x}" y="{y}" width="{CELL}" height="{CELL}" fill="rgb{SURFACE}" stroke="rgb(210,210,208)" stroke-width="1"/>')
            if kind == "box":
                parts.append(f'<rect x="{x}" y="{y}" width="{CELL}" height="{CELL}" fill="rgb{SURFACE}" stroke="rgb(210,210,208)" stroke-width="1"/>')
                parts.append(f'<circle cx="{x+CELL//2}" cy="{y+CELL//2}" r="18" fill="rgb{BOX}" stroke="rgb{INK}" stroke-width="2"/>')
            if kind == "goal":
                parts.append(f'<rect x="{x}" y="{y}" width="{CELL}" height="{CELL}" fill="rgb{SURFACE}" stroke="rgb(210,210,208)" stroke-width="1"/>')
                parts.append(f'<circle cx="{x+CELL//2}" cy="{y+CELL//2}" r="14" fill="none" stroke="rgb{GOAL}" stroke-width="4"/>')
            if kind in ("solvable", "unsolvable"):
                parts.append(f'<text x="{x+8}" y="{y+CELL-8}" font-size="15" font-family="monospace" fill="rgb{INK}">{r},{c}</text>')

    if clip_defs:
        parts.insert(2, "<defs>" + "".join(clip_defs) + "</defs>")

    ly = y0 + rows * CELL + 34
    legends = [("✓ 可解起点", SOLVABLE_FILL, SOLVABLE), ("✕ 不可解起点", UNSOLVABLE_FILL, UNSOLVABLE),
               ("$ 箱子", BOX, INK), (". 目标", SURFACE, GOAL), ("# 墙(斜纹)", WALL, WALL_HATCH)]
    max_x = x0 + cols * CELL
    lx = x0
    for label, fill, outline in legends:
        step = 44 + 10 * len(label) + 28
        if lx + step > max_x:
            lx = x0
            ly += 48
        parts.append(f'<rect x="{lx}" y="{ly}" width="34" height="34" fill="rgb{fill}" stroke="rgb{outline}" stroke-width="3"/>')
        parts.append(f'<text x="{lx+44}" y="{ly+25}" font-size="20" fill="rgb{INK}">{label}</text>')
        lx += step
    parts.append("</svg>")
    with open(out_path, "w", encoding="utf-8") as f:
        f.write("\n".join(parts))


def main(results_dir, out_dir):
    os.makedirs(out_dir, exist_ok=True)
    names = ["proof", "groupA_8x8", "groupB_8x8", "groupC_10x10", "groupD_10x10"]
    for n in names:
        with open(os.path.join(results_dir, n + ".json"), encoding="utf-8") as f:
            lv = json.load(f)
        png = os.path.join(out_dir, n + ".png")
        svg = os.path.join(out_dir, n + ".svg")
        render_png(lv, png)
        render_svg(lv, svg)
        print("wrote", png, "and", svg)


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2])
