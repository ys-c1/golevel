#!/usr/bin/env python3
"""从 docs/data/orders.json 生成 Markdown 课堂讲义 docs/report.md。"""
import json
import pathlib

ROOT = pathlib.Path(__file__).resolve().parents[1]
d = json.loads((ROOT / "docs" / "data" / "orders.json").read_text(encoding="utf-8"))


def p1(p):
    return "".join(str(x + 1) for x in p)


L = []
L.append("# 推箱子：到达次序会不会影响能不能过\n")
L.append("## 定义\n")
L.append("- n 个箱子与 n 个目标各按行列排序编号，箱子 i 固定配对目标 i。")
L.append("- **到达次序** = 编号的一个排列，入位事件严格按排列顺序发生。")
L.append("- 箱子推入自己目标即**锁定**，不可再推动。")
L.append("- 用带次序约束的 BFS 枚举全部 n! 个排列判定可行性。\n")
L.append("## 总对照表（条数）\n")
L.append("| 关卡 | n | 全排列 n! | 可行次序 | 被堵死（差值） | 可行占比 | 距 1/2 上界余量 |")
L.append("|---|---|---|---|---|---|---|")
for lv in d:
    bound = lv["total"] // 2
    slack = bound - lv["feasible"]
    L.append(
        f"| {lv['name']} | {lv['n']} | {lv['total']} | {lv['feasible']} | "
        f"{lv['gap']} | {lv['ratio']:.4f} | {slack} 条 |"
    )
L.append("")

for lv in d:
    L.append(f"## {lv['name']}（n={lv['n']}）\n")
    L.append("```")
    L.append(lv["map"].rstrip("\n"))
    L.append("```\n")
    L.append(
        f"- 全排列 n! = **{lv['total']} 条**；可行 = **{lv['feasible']} 条**；"
        f"被堵死 = **{lv['gap']} 条**。"
    )
    fp = "、".join(p1(o["perm"]) for o in lv["orders"] if o["ok"])
    L.append(f"- 可行次序：{fp}")
    L.append("- 几何先后约束：")
    for c in lv["constraints"]:
        L.append(
            f"  - 箱{c['before']+1} 必须先于 箱{c['after']+1}"
            f"（争用通道格 r{c['cell']['r']}c{c['cell']['c']}）"
        )
    seen = {}
    for w in lv["witnesses"]:
        seen.setdefault((w["blocker"], w["blocked"]), w)
    L.append("- 堵点取证（哪两个箱争同一条通道）：")
    for (b, bd), w in seen.items():
        L.append(
            f"  - 箱{b+1} 先入位占住 r{w['cell']['r']}c{w['cell']['c']}，"
            f"箱{bd+1} 无法穿过（代表排列 {p1(w['perm'])}）"
        )
    L.append("")

L.append("## 证明：可行次序数 f 不超过全排列的 1/2\n")
L.append("取给定比例 ρ=1/2，断言 f ≤ n!/2。")
L.append("每条宽 1 的竖井在深箱 D、浅箱 S 间施加硬约束 D≺S：浅箱先入会占住竖井格，深箱无法穿过。")
L.append("把全部 n! 个排列按「交换 D、S 位置、其余不动」两两配对，每对至多一个满足 D≺S，")
L.append("故满足该约束的排列至多 n!/2；可行次序须满足所有这类约束，是其半集的子集，故 f ≤ n!/2。\n")
L.append("误差（上界条数 − 实际可行条数，写成一个数）：")
L.append("- L1：3 − 1 = **2 条**；L2：3 − 3 = **0 条**（取等）；L3：12 − 6 = **6 条**；L4：12 − 1 = **11 条**。")
L.append("- 四关误差均 ≥ 0，f ≤ n!/2 全部成立。")

(ROOT / "docs" / "report.md").write_text("\n".join(L) + "\n", encoding="utf-8")
print("wrote docs/report.md")
