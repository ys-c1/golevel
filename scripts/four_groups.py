#!/usr/bin/env python3
# 针对指定的四组预算对照深度对，给出节点数、三档成本下的峰值与预算倍数。
import re
import sys

MIB = 1024 * 1024
BASE_HEAP = 324.5 * 1024
COSTS = {"c52": 52.0, "c60": 60.0, "c71": 71.0}


def parse(path):
    fwd, bwd = {}, {}
    cur = None
    with open(path) as fh:
        for line in fh:
            if line.startswith("== forward"):
                cur = fwd
            elif line.startswith("== backward"):
                cur = bwd
            m = re.match(r"^(\d+),(\d+),", line)
            if m and cur is not None:
                cur[int(m.group(1))] = int(m.group(2))
    return fwd, bwd


# (标签, df, db, 预算MiB) —— 与 docs/bidirectional-memory-plan.md 第 6 节一致
GROUPS = [
    ("A 32MiB 合规",  22, 25, 32),
    ("B 32MiB 越界",  24, 26, 32),
    ("C 128MiB 合规", 30, 32, 128),
    ("D 128MiB 越界", 32, 32, 128),
]


def main(path):
    fwd, bwd = parse(path)
    print(f"{'组':<14}{'df':>3}{'db':>3}{'Nf':>9}{'Nb':>9}{'sumN':>10}"
          f"{'@52B':>9}{'@60B':>9}{'@71B':>9}{'预算倍数@60B':>13}")
    for label, df, db, budget in GROUPS:
        nf, nb = fwd[df], bwd[db]
        tot = nf + nb
        peaks = {k: (BASE_HEAP + tot * c) / MIB for k, c in COSTS.items()}
        ratio = peaks["c60"] / budget
        print(f"{label:<14}{df:>3}{db:>3}{nf:>9}{nb:>9}{tot:>10}"
              f"{peaks['c52']:>9.1f}{peaks['c60']:>9.1f}{peaks['c71']:>9.1f}"
              f"{ratio:>12.2f}x")
    print("\n实测驻留见 docs/bidirectional-memory-plan.md 第 6 节（memprobe bidir）。")


if __name__ == "__main__":
    main(sys.argv[1])
