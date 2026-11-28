#!/usr/bin/env python3
# 从 memprobe layers 输出解析前向/后向累积节点表，
# 按固定每节点字节成本估算各 (df, db) 深度对的峰值，
# 给出 32/128 MiB 预算下的整数层分配区间、最优分配与偏差。
import re
import sys

MIB = 1024 * 1024
BASE_HEAP = 324.5 * 1024          # 运行时常驻基线（实测，KB->B）
COST = 60.0                       # 每节点边际字节（实测中心值，区间 52-71）
COST_LO, COST_HI = 52.0, 71.0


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


def peak(df, db, fwd, bwd, cost):
    return BASE_HEAP + (fwd[df] + bwd[db]) * cost


def main(path):
    fwd, bwd = parse(path)
    dmax = min(max(fwd), max(bwd))

    print(f"{'df':>3} {'db':>3} {'Nf':>8} {'Nb':>8} {'sumN':>9} "
          f"{'peak@60B MiB':>13} {'@52B':>8} {'@71B':>8}")
    # 代表性深度对：覆盖 32MiB 边界两侧、128MiB 边界两侧、最优区、偏重两侧
    pairs = [(16, 12), (17, 12), (18, 12), (19, 12), (18, 11), (18, 13),
             (20, 14), (21, 15), (22, 16), (20, 16), (16, 16),
             (14, 18), (12, 18), (22, 14), (22, 18), (18, 18)]
    for df, db in pairs:
        if df > dmax or db > dmax:
            continue
        nf, nb = fwd[df], bwd[db]
        p60 = peak(df, db, fwd, bwd, COST) / MIB
        p52 = peak(df, db, fwd, bwd, COST_LO) / MIB
        p71 = peak(df, db, fwd, bwd, COST_HI) / MIB
        print(f"{df:>3} {db:>3} {nf:>8} {nb:>8} {nf+nb:>9} "
              f"{p60:>13.2f} {p52:>8.2f} {p71:>8.2f}")

    print("\n== 固定总深度 D 下的最优整数分配（峰值最小化）==")
    for D in (30, 32, 34, 36, 38, 40):
        best = None
        rows = []
        for df in range(0, D + 1):
            db = D - df
            if db > dmax or df > dmax:
                continue
            p = peak(df, db, fwd, bwd, COST)
            rows.append((df, db, p))
            if best is None or p < best[2]:
                best = (df, db, p)
        # 连续最优：找边际交叉的整数点
        print(f"\nD={D}: 最优 (df,db)=({best[0]},{best[1]}) "
              f"峰值={best[2]/MIB:.2f} MiB  Nf+Nb={fwd[best[0]]+bwd[best[1]]}")
        # 打印最优点附近，展示离散平台
        near = [r for r in rows if abs(r[0] - best[0]) <= 2]
        for df, db, p in near:
            tag = " <- min" if (df, db) == (best[0], best[1]) else ""
            print(f"   df={df:>2} db={db:>2} peak={p/MIB:7.2f} MiB{tag}")

    print("\n== 预算可行深度区间（按 60B/节点，峰值 <= 预算）==")
    for budget_mib in (32, 128):
        budget = budget_mib * MIB
        print(f"\n预算 {budget_mib} MiB:")
        # 对每个 df，求最大可行 db；再汇总 df 的可取范围
        feasible = []
        for df in range(0, dmax + 1):
            dbs = [db for db in range(0, dmax + 1)
                   if peak(df, db, fwd, bwd, COST) <= budget]
            if dbs:
                feasible.append((df, min(dbs), max(dbs)))
        if feasible:
            df_lo = min(r[0] for r in feasible)
            df_hi = max(r[0] for r in feasible)
            print(f"  前向深度 df 可取 {df_lo}..{df_hi}（每个 df 对应一个后向上界）")
            for df, dblo, dbhi in feasible:
                print(f"    df={df:>2}: db<= {dbhi:>2}  "
                      f"(该 df 下峰值 {peak(df, dbhi, fwd, bwd, COST)/MIB:6.2f} MiB)")


if __name__ == "__main__":
    main(sys.argv[1] if len(sys.argv) > 1 else "/tmp/open3_layers.txt")
