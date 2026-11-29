#!/usr/bin/env python3
"""把每个关卡的逐格结果导出为 CSV，便于按 (行,列) 坐标人工核对。

用法: python3 -I export_csv.py <results-dir> <out-dir>
"""
import csv
import json
import os
import sys


def main(results_dir, out_dir):
    os.makedirs(out_dir, exist_ok=True)
    names = ["proof", "groupA_8x8", "groupB_8x8", "groupC_10x10", "groupD_10x10"]
    for n in names:
        with open(os.path.join(results_dir, n + ".json"), encoding="utf-8") as f:
            lv = json.load(f)
        path = os.path.join(out_dir, n + "_cells.csv")
        with open(path, "w", newline="", encoding="utf-8") as f:
            w = csv.writer(f)
            w.writerow(["level", "row", "col", "component", "solvable",
                        "minPushes", "firstPushable"])
            for c in sorted(lv["cells"], key=lambda x: (x["r"], x["c"])):
                pushes = ";".join(f"({p['row']},{p['col']}){p['dir']}" for p in c["pushable"])
                w.writerow([n, c["r"], c["c"], c["component"],
                            1 if c["solvable"] else 0, c["pushCount"], pushes])
        print("wrote", path)


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2])
