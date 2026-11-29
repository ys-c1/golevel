#!/usr/bin/env python3
"""生成机制证明表：同一关卡不同起点 → 首次可推动箱子集合 → 可解性。

输出 proof_chain.json，按连通块归并展示“起点不同如何改变
首次可推动箱子集合，进而改变可解性”的完整证据链。
用法: python3 -I proof_chain.py <results-dir>
"""
import json
import os
import sys


def main(results_dir):
    with open(os.path.join(results_dir, "proof.json"), encoding="utf-8") as f:
        lv = json.load(f)
    comps = {}
    for cell in lv["cells"]:
        cid = cell["component"]
        comps.setdefault(cid, {"cells": [], "pushable": cell["pushable"],
                               "solvable": cell["solvable"],
                               "samplePushCount": cell["pushCount"]})
        comps[cid]["cells"].append((cell["r"], cell["c"]))

    out = {
        "level": "proof",
        "text": lv["text"],
        "claim": "玩家起点决定初始可达区域，可达区域决定首次可推动箱子集合，该集合不同则可解性可能不同。",
        "components": [],
    }
    for cid in sorted(comps):
        cp = comps[cid]
        boxes = sorted({(p["row"], p["col"]) for p in cp["pushable"]})
        out["components"].append({
            "component": cid,
            "startCells": [f"({r},{c})" for r, c in cp["cells"]],
            "startCount": len(cp["cells"]),
            "firstPushableBoxes": [f"({r},{c})" for r, c in boxes],
            "firstPushableDirections": [f"box({p['row']},{p['col']})->{p['dir']}" for p in cp["pushable"]],
            "solvable": cp["solvable"],
            "minPushes": cp["samplePushCount"],
        })

    # 同时给 groupA 一份双组件对照（多箱、非空集合但仍不同）
    with open(os.path.join(results_dir, "groupA_8x8.json"), encoding="utf-8") as f:
        ga = json.load(f)
    gcomps = {}
    for cell in ga["cells"]:
        cid = cell["component"]
        gcomps.setdefault(cid, {"cells": [], "pushable": cell["pushable"],
                                "solvable": cell["solvable"]})
        gcomps[cid]["cells"].append((cell["r"], cell["c"]))
    out["groupA_components"] = []
    for cid in sorted(gcomps):
        cp = gcomps[cid]
        boxes = sorted({(p["row"], p["col"]) for p in cp["pushable"]})
        out["groupA_components"].append({
            "component": cid,
            "startCount": len(cp["cells"]),
            "firstPushableBoxes": [f"({r},{c})" for r, c in boxes],
            "firstPushableDirections": [f"box({p['row']},{p['col']})->{p['dir']}" for p in cp["pushable"]],
            "solvable": cp["solvable"],
        })

    path = os.path.join(results_dir, "proof_chain.json")
    with open(path, "w", encoding="utf-8") as f:
        json.dump(out, f, ensure_ascii=False, indent=2)

    print("=== proof 关卡：起点 → 首次可推动集合 → 可解性 ===")
    print(lv["text"])
    for cp in out["components"]:
        print(f"连通块 {cp['component']}: {cp['startCount']} 个起点 {cp['startCells']}")
        print(f"  首次可推动箱子: {cp['firstPushableBoxes'] or '∅（空集，无箱可推）'}")
        print(f"  具体推动: {cp['firstPushableDirections'] or '无'}")
        print(f"  可解性: {'可解' if cp['solvable'] else '不可解'}（最少推动 {cp['minPushes']}）")
    print("\n=== groupA 双组件对照（集合均非空但不同）===")
    for cp in out["groupA_components"]:
        print(f"连通块 {cp['component']}: {cp['startCount']} 起点, 可推箱={cp['firstPushableBoxes']}, "
              f"可解={cp['solvable']}")
        print(f"  推动: {cp['firstPushableDirections']}")
    print("wrote", path)


if __name__ == "__main__":
    main(sys.argv[1])
