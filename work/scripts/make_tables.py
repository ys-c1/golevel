#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""汇总 summary.json 与冲突文件，生成报告所需表格与误差数字。"""
import json
import os
import sys
from collections import Counter

out_dir = sys.argv[1]
summary = json.load(open(os.path.join(out_dir, "summary.json"), encoding="utf-8"))

rows = []
for d in summary:
    C, s, F = d["combinations_C"], d["stabilizer_s"], d["mirrorFixedCombinations_F"]
    D, Dm = d["distinctSignatures_D"], d["distinctUpToMirror_Dm"]
    stated = C / s                    # 题述上界 C/s
    burn = d["orbitBoundBurnside"]   # 精确镜像轨道数 (C+F)/2
    if s == 1:
        err_stated = D - stated          # 对称不存在，签名按原始口径
        err_burn = None
        ratio = D / C
    else:
        err_stated = Dm - stated         # 镜像归一签名对照题述上界
        err_burn = Dm - burn
        ratio = Dm / burn
    rows.append({
        "group": d["group"], "k": d["k"], "C": C, "s": s, "F": F,
        "orbits": burn, "D": D, "Dm": Dm,
        "stated_bound": stated, "err_vs_stated": err_stated,
        "err_vs_burnside": err_burn, "fill_ratio": ratio,
        "pairs": d["clashPairs"], "classes": d["clashClasses"],
        "in_clash": d["levelsInClashes"],
        "rate_pairs": d["conflictRatePairs"],
        "rate_levels": d["conflictRateLevels"],
        "equiv": d["mirrorEquivariant"],
        "given_sig": d["givenLevelSignatureSize"],
    })

print("== 主表（签名数 vs 上界）==")
hdr = ("group", "k", "C", "s", "F", "orbits", "D", "Dm", "stated_bound",
       "err_vs_stated", "err_vs_burnside", "fill_ratio")
print("\t".join(hdr))
for r in rows:
    print("\t".join(str(r[h]) for h in hdr))

print("\n== 冲突表 ==")
hdr2 = ("group", "classes", "pairs", "in_clash", "rate_pairs", "rate_levels")
print("\t".join(hdr2))
for r in rows:
    print("\t".join(str(r[h]) for h in hdr2))

print("\n== 冲突类规模分布 ==")
for d in summary:
    p = os.path.join(out_dir, d["conflictsJson"])
    cls = json.load(open(p, encoding="utf-8"))
    dist = Counter(c["size"] for c in cls)
    print(d["group"], dict(sorted(dist.items(), reverse=True)),
          "csv_pairs_file:", d["pairsCsv"])

with open(os.path.join(out_dir, "report_tables.json"), "w", encoding="utf-8") as fh:
    json.dump(rows, fh, ensure_ascii=False, indent=2)
