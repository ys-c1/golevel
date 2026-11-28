#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
无解关卡特征签名分析（独立实现，仅用标准库）。

状态抽象
--------
推动后玩家的位置不可忽略：箱子可能堵住咽喉，使玩家所在的自由格连通分支
改变。因此状态取 (箱位组合 S, 玩家所在自由格连通分支 c)。
- 自由格 = 非墙格 \\ 箱位；对每个组合预计算其四邻域连通分支标号。
- 推动转移：玩家在分支 c 内可走到箱侧站位 stand=b-d，推动后箱到 ahead=b+d，
  玩家落到原箱位 b，新状态的分支为 b 在新组合自由格图中的分支。
- 对每个合法关卡 S（S ⊆ V=N\\{p0}）在状态图上 BFS，得有向可达组合集 R(S)
  （中间允许经过含 p0 的瞬态组合；只关心箱位组合，玩家分支取并集）。

签名
----
σ(S) = U \\ R(S)，U=C(V,k) 为合法关卡全集。
对任意 k 元目标集 G：S 可解 ⇔ G ∈ R(S)（取 G=S 时平凡可解，自洽）。
故 σ 相同 ⇒ 对一切目标集可解性一致（求解等价）；且 σ 只依赖墙、起点与箱位，
不含目标，可先于目标给定。
"""
import csv
import json
import os
import sys
from itertools import combinations
from collections import deque

DIRS = [(-1, 0), (1, 0), (0, -1), (0, 1)]


def parse_level(path):
    with open(path, "r", encoding="utf-8") as fh:
        text = fh.read()
    lines = text.rstrip("\n").split("\n")
    rows, cols = len(lines), max(len(ln) for ln in lines)
    walls, boxes, player = set(), [], None
    for r, ln in enumerate(lines):
        for c, ch in enumerate(ln):
            if ch == "#":
                walls.add((r, c))
            elif ch in "@+":
                player = (r, c)
            elif ch in "$*":
                boxes.append((r, c))
    floor = [
        (r, c)
        for r in range(rows)
        for c in range(cols)
        if (r, c) not in walls
    ]
    return rows, cols, frozenset(walls), player, floor, tuple(sorted(boxes))


def cell_id(cell):
    return f"r{cell[0]}c{cell[1]}"


def combo_id(combo):
    return "+".join(cell_id(x) for x in combo)


def free_components(combo, floor_index, rows, cols, walls):
    """自由格（非墙非箱）的四邻域连通分支标号。返回 {cell: label}。"""
    boxset = frozenset(combo)
    label = {}
    cur = 0
    for start in floor_index:
        if start in boxset or start in label:
            continue
        cur += 1
        label[start] = cur
        dq = deque([start])
        while dq:
            r, c = dq.popleft()
            for dr, dc in DIRS:
                q = (r + dr, c + dc)
                if (
                    0 <= q[0] < rows
                    and 0 <= q[1] < cols
                    and q not in walls
                    and q not in boxset
                    and q not in label
                ):
                    label[q] = cur
                    dq.append(q)
    return label


def build_state_graph(all_combos, floor, walls, p0, rows, cols, combo_index):
    """状态 = (组合下标, 分支标号)；返回状态邻接表、每组合分支标号、状态→组合反查。"""
    floor_set = frozenset(floor)
    comp_labels = []
    state_id = []          # state_id[i][label] = 全局状态号
    adj_states = []
    state_combo = []       # state_combo[state] = 组合下标
    sid = 0
    for i, combo in enumerate(all_combos):
        label = free_components(combo, floor_set, rows, cols, walls)
        comp_labels.append(label)
        labels = sorted(set(label.values()))
        mapping = {lab: sid + t for t, lab in enumerate(labels)}
        sid += len(labels)
        state_id.append(mapping)
        adj_states.extend([[] for _ in labels])
        state_combo.extend([i] * len(labels))

    boxset_cache = [frozenset(c) for c in all_combos]
    for i, combo in enumerate(all_combos):
        boxset = boxset_cache[i]
        label = comp_labels[i]
        for b in combo:
            for dr, dc in DIRS:
                stand = (b[0] - dr, b[1] - dc)
                ahead = (b[0] + dr, b[1] + dc)
                if stand not in label:          # 站位是墙/箱/界外，推不了
                    continue
                if not (0 <= ahead[0] < rows and 0 <= ahead[1] < cols):
                    continue
                if ahead in walls or ahead in boxset:
                    continue
                nxt = tuple(sorted((boxset - {b}) | {ahead}))
                j = combo_index[nxt]
                new_label = comp_labels[j][b]   # 玩家落在原箱位 b
                u = state_id[i][label[stand]]
                v = state_id[j][new_label]
                if v not in adj_states[u]:
                    adj_states[u].append(v)
    return state_id, comp_labels, adj_states, state_combo


def bfs(start_state, adj):
    seen = {start_state}
    dq = deque([start_state])
    while dq:
        u = dq.popleft()
        for v in adj[u]:
            if v not in seen:
                seen.add(v)
                dq.append(v)
    return seen


def analyze(path, out_dir):
    rows, cols, walls, p0, floor, given_boxes = parse_level(path)
    name = os.path.splitext(os.path.basename(path))[0]
    k = len(given_boxes)

    all_combos = [tuple(sorted(s)) for s in combinations(floor, k)]       # C(N,k)
    combo_index = {c: i for i, c in enumerate(all_combos)}
    valid_cells = [c for c in floor if c != p0]                           # V
    u_combos = [tuple(sorted(s)) for s in combinations(valid_cells, k)]   # U
    u_index = {c: j for j, c in enumerate(u_combos)}
    C = len(u_combos)

    state_id, comp_labels, adj_states, state_combo = build_state_graph(
        all_combos, floor, walls, p0, rows, cols, combo_index)

    # 每个合法关卡的有向可达组合集（限制回 U）
    reach_sets, sig_sets = {}, {}
    for combo in u_combos:
        i = combo_index[combo]
        start = state_id[i][comp_labels[i][p0]]
        states = bfs(start, adj_states)
        reached_combos = set()
        for st in states:
            j = state_combo[st]
            if all_combos[j] in u_index:
                reached_combos.add(u_index[all_combos[j]])
        reach_sets[combo] = frozenset(reached_combos)
        sig_sets[combo] = frozenset(set(range(C)) - reached_combos)

    # 签名分组
    sig_to_members = {}
    for combo, sig in sig_sets.items():
        sig_to_members.setdefault(sig, []).append(u_index[combo])
    classes = list(sig_to_members.values())
    distinct = len(classes)

    sizes = sorted(C - len(reach_sets[c]) for c in u_combos)
    given_sig_size = C - len(reach_sets[given_boxes])

    # 冲突
    clash_classes = [m for m in classes if len(m) >= 2]
    clash_pairs = sum(len(m) * (len(m) - 1) // 2 for m in clash_classes)
    levels_in_clashes = sum(len(m) for m in clash_classes)
    total_pairs = C * (C - 1) // 2

    # 水平镜像
    mirror = lambda rc: (rc[0], cols - 1 - rc[1])
    walls_sym = all(mirror(w) in walls for w in walls)
    symmetric = walls_sym and mirror(p0) == p0
    s = 2 if symmetric else 1

    fixed_combos = [c for c in u_combos
                    if frozenset(mirror(x) for x in c) == frozenset(c)]
    F = len(fixed_combos) if symmetric else 0
    orbit_bound_burnside = (C + F) // 2 if symmetric else C
    naive_bound = C / s

    equivariant = None
    if symmetric:
        m_of = lambda combo: tuple(sorted(mirror(x) for x in combo))

        def canon(sig):
            t1 = tuple(sorted(combo_id(u_combos[j]) for j in sig))
            t2 = tuple(sorted(combo_id(m_of(u_combos[j])) for j in sig))
            return min(t1, t2)

        equivariant = all(
            reach_sets[m_of(c)]
            == frozenset(u_index[m_of(u_combos[j])] for j in reach_sets[c])
            for c in u_combos
        )
        distinct_mirror = len({canon(sig) for sig in sig_to_members})
        fixed_sigs = sum(
            1 for sig in sig_to_members
            if tuple(sorted(combo_id(u_combos[j]) for j in sig))
            == tuple(sorted(combo_id(m_of(u_combos[j])) for j in sig))
        )
    else:
        distinct_mirror, fixed_sigs = -1, -1

    # 输出
    csv_path = os.path.join(out_dir, f"pairs_{name}.csv")
    with open(csv_path, "w", newline="", encoding="utf-8") as fh:
        w = csv.writer(fh)
        w.writerow(["group", "level_a", "level_b", "signature_class_size"])
        for m in sorted(clash_classes,
                        key=lambda m: (-len(m), combo_id(u_combos[m[0]]))):
            ids = sorted(combo_id(u_combos[i]) for i in m)
            for a, b in combinations(ids, 2):
                w.writerow([name, a, b, len(m)])

    classes_path = os.path.join(out_dir, f"conflicts_{name}.json")
    payload = [
        {"size": len(m),
         "levelIds": sorted(combo_id(u_combos[i]) for i in m)}
        for m in sorted(clash_classes,
                        key=lambda m: (-len(m), combo_id(u_combos[m[0]])))
    ]
    with open(classes_path, "w", encoding="utf-8") as fh:
        json.dump(payload, fh, ensure_ascii=False, indent=2)

    return {
        "group": name,
        "k": k,
        "rows": rows,
        "cols": cols,
        "nonWallCells_n": len(floor),
        "validBoxCells_f": len(valid_cells),
        "playerStart": cell_id(p0),
        "combinations_C": C,
        "mirrorSymmetric": symmetric,
        "stabilizer_s": s,
        "mirrorFixedCombinations_F": F,
        "bound_C_div_s": naive_bound,
        "bound_floor": C // s,
        "orbitBoundBurnside": orbit_bound_burnside,
        "distinctSignatures_D": distinct,
        "distinctUpToMirror_Dm": distinct_mirror,
        "mirrorFixedSignatures": fixed_sigs,
        "mirrorEquivariant": equivariant,
        "signatureSizeMin": sizes[0],
        "signatureSizeMax": sizes[-1],
        "signatureSizeMean": sum(sizes) / len(sizes),
        "givenLevelBoxes": combo_id(given_boxes),
        "givenLevelSignatureSize": given_sig_size,
        "clashClasses": len(clash_classes),
        "clashPairs": clash_pairs,
        "levelsInClashes": levels_in_clashes,
        "totalPairs": total_pairs,
        "conflictRatePairs": clash_pairs / total_pairs if total_pairs else 0.0,
        "conflictRateLevels": levels_in_clashes / C,
        "pairsCsv": os.path.basename(csv_path),
        "conflictsJson": os.path.basename(classes_path),
    }


def main():
    level_dir, out_dir = sys.argv[1], sys.argv[2]
    os.makedirs(out_dir, exist_ok=True)
    results = []
    for fname in sorted(os.listdir(level_dir)):
        if fname.endswith(".txt"):
            r = analyze(os.path.join(level_dir, fname), out_dir)
            results.append(r)
            print(json.dumps(r, ensure_ascii=False))
    with open(os.path.join(out_dir, "summary.json"), "w", encoding="utf-8") as fh:
        json.dump(results, fh, ensure_ascii=False, indent=2)


if __name__ == "__main__":
    main()
