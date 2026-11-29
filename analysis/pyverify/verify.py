#!/usr/bin/env python3
"""独立交叉验证器：自行解析关卡、枚举起点并 BFS 求解。

与 Go 实现完全独立（不读取 Go 源码、不调用 Go 二进制），
只消费 Go 侧导出的 JSON 做逐格比对。用 `python3 -I verify.py <results-dir>` 运行。
"""
import json
import os
import sys
from collections import deque

WALL, GOAL, BOX, PLAYER, BOXON, PLAYON = '#', '.', '$', '@', '*', '+'
DIRS = ((-1, 0, 'u'), (1, 0, 'd'), (0, -1, 'l'), (0, 1, 'r'))


def parse(text):
    lines = text.rstrip('\n').split('\n')
    rows, cols = len(lines), max(map(len, lines))
    walls, goals, boxes, player = set(), set(), [], None
    players = 0
    for r, ln in enumerate(lines):
        for c in range(cols):
            ch = ln[c] if c < len(ln) else ' '
            p = (r, c)
            if ch == WALL:
                walls.add(p)
            elif ch == GOAL:
                goals.add(p)
            elif ch == BOX:
                boxes.append(p)
            elif ch == PLAYER:
                player, players = p, players + 1
            elif ch == BOXON:
                boxes.append(p)
                goals.add(p)
            elif ch == PLAYON:
                player, players = p, players + 1
                goals.add(p)
    assert players == 1 and len(boxes) == len(goals)
    boxes = tuple(sorted(boxes))
    return rows, cols, frozenset(walls), frozenset(goals), player, boxes


def is_corner(rows, cols, walls, goals, p):
    """与 Go deadlock.Corner 同语义：两邻向被墙/边界夹住且非目标。"""
    if p in goals:
        return False
    r, c = p
    up = (r - 1, c) in walls or r == 0
    down = (r + 1, c) in walls or r == rows - 1
    left = (r, c - 1) in walls or c == 0
    right = (r, c + 1) in walls or c == cols - 1
    return (up and left) or (up and right) or (down and left) or (down and right)


def component_rep(rows, cols, walls, boxes, seed):
    """玩家可达连通块及其代表格（行列最小），与 Go playerComponent/rep 同语义。"""
    boxset = frozenset(boxes)
    seen = {seed}
    q = deque([seed])
    while q:
        r, c = q.popleft()
        for dr, dc, _ in DIRS:
            nb = (r + dr, c + dc)
            if 0 <= nb[0] < rows and 0 <= nb[1] < cols and nb not in walls \
                    and nb not in boxset and nb not in seen:
                seen.add(nb)
                q.append(nb)
    return seen, min(seen)


def solve_norm(rows, cols, walls, goals, player, boxes):
    """连通块归并 BFS：BFS 层级即最少推动数，与 Go fastsolve.Solvable 同语义。"""
    boxset = frozenset(boxes)
    if any(is_corner(rows, cols, walls, goals, b) for b in boxes):
        return False, -1
    if frozen_dead(walls, goals, boxes):
        return False, -1
    _, rep0 = component_rep(rows, cols, walls, boxes, player)
    start = (rep0, boxset)
    seen = {start}
    frontier = deque([(rep0, boxset, 0)])
    while frontier:
        rep, bs, pushes = frontier.popleft()
        if all(b in goals for b in bs):
            return True, pushes
        reach, _ = component_rep(rows, cols, walls, tuple(sorted(bs)), rep)
        for r, c in reach:
            for dr, dc, _ in DIRS:
                np_ = (r + dr, c + dc)
                if np_ not in bs:
                    continue
                ahead = (r + 2 * dr, c + 2 * dc)
                if not (0 <= ahead[0] < rows and 0 <= ahead[1] < cols):
                    continue
                if ahead in walls or ahead in bs:
                    continue
                nbs = frozenset((bs - {np_}) | {ahead})
                if any(is_corner(rows, cols, walls, goals, b) for b in nbs):
                    continue
                if frozen_dead(walls, goals, nbs):
                    continue
                _, nrep = component_rep(rows, cols, walls, tuple(sorted(nbs)), np_)
                nstate = (nrep, nbs)
                if nstate in seen:
                    continue
                seen.add(nstate)
                frontier.append((nrep, nbs, pushes + 1))
    return False, -1


def frozen_dead(walls, goals, boxes):
    """冻结箱对：两箱相邻且两端被墙/边界夹住，且不都在目标上。"""
    bs = list(boxes)
    for i in range(len(bs)):
        for j in range(i + 1, len(bs)):
            a, b = bs[i], bs[j]
            if a in goals and b in goals:
                continue
            if a[0] == b[0] and abs(a[1] - b[1]) == 1:
                lo, hi = sorted((a[1], b[1]))
                left, right = (a[0], lo - 1), (a[0], hi + 1)
                if blocked(walls, left) and blocked(walls, right):
                    return True
            if a[1] == b[1] and abs(a[0] - b[0]) == 1:
                lo, hi = sorted((a[0], b[0]))
                up, down = (lo - 1, a[1]), (hi + 1, a[1])
                if blocked(walls, up) and blocked(walls, down):
                    return True
    return False


def blocked(walls, p):
    r, c = p
    if r < 0 or c < 0:
        return True
    return p in walls


def solve(rows, cols, walls, goals, player, boxes):
    """BFS（按步扩展，与 Go search.Solve 同状态空间），返回 (可解, 最少推动数)。"""
    boxset = frozenset(boxes)
    if any(is_corner(rows, cols, walls, goals, b) for b in boxes):
        return False, -1
    start = (player, boxset)
    seen = {start}
    frontier = deque([(player, boxset, 0)])
    while frontier:
        pl, bs, pushes = frontier.popleft()
        if all(b in goals for b in bs):
            return True, pushes
        for dr, dc, _ in DIRS:
            np_ = (pl[0] + dr, pl[1] + dc)
            if not (0 <= np_[0] < rows and 0 <= np_[1] < cols) or np_ in walls:
                continue
            nbs = bs
            npush = pushes
            if np_ in bs:
                ahead = (np_[0] + dr, np_[1] + dc)
                if not (0 <= ahead[0] < rows and 0 <= ahead[1] < cols):
                    continue
                if ahead in walls or ahead in bs:
                    continue
                nbs = frozenset((bs - {np_}) | {ahead})
                npush += 1
            if any(is_corner(rows, cols, walls, goals, b) for b in nbs):
                continue
            nstate = (np_, nbs)
            if nstate in seen:
                continue
            seen.add(nstate)
            frontier.append((np_, nbs, npush))
    return False, -1


def feasible_starts(rows, cols, walls, boxes):
    boxset = set(boxes)
    return [(r, c) for r in range(rows) for c in range(cols)
            if (r, c) not in walls and (r, c) not in boxset]


def reachable(rows, cols, walls, boxset, player):
    seen = {player}
    q = deque([player])
    while q:
        r, c = q.popleft()
        for dr, dc, _ in DIRS:
            nb = (r + dr, c + dc)
            if 0 <= nb[0] < rows and 0 <= nb[1] < cols and nb not in walls \
                    and nb not in boxset and nb not in seen:
                seen.add(nb)
                q.append(nb)
    return seen


def pushable(rows, cols, walls, boxes, player):
    """首次可推动 (箱子, 方向) 列表，与 Go startpoint.PushableBoxes 同语义。"""
    reach = reachable(rows, cols, walls, frozenset(boxes), player)
    boxset = frozenset(boxes)
    out = []
    for b in boxes:
        for dr, dc, ch in DIRS:
            behind = (b[0] - dr, b[1] - dc)
            ahead = (b[0] + dr, b[1] + dc)
            if behind not in reach:
                continue
            if not (0 <= ahead[0] < rows and 0 <= ahead[1] < cols):
                continue
            if ahead in walls or ahead in boxset:
                continue
            out.append({"row": b[0], "col": b[1], "dir": ch})
    out.sort(key=lambda x: (x["row"], x["col"], x["dir"]))
    return out


def verify_file(path):
    with open(path, encoding="utf-8") as f:
        go = json.load(f)
    rows, cols, walls, goals, _, boxes = parse(go["text"])
    starts = feasible_starts(rows, cols, walls, boxes)
    mismatches = []
    py_solved = 0
    py_norm_solved = 0
    count_mismatches = 0
    for p in starts:
        ok, pushes = solve(rows, cols, walls, goals, p, boxes)
        ok_norm, pushes_norm = solve_norm(rows, cols, walls, goals, p, boxes)
        py_solved += int(ok)
        py_norm_solved += int(ok_norm)
        cell = next(c for c in go["cells"] if c["r"] == p[0] and c["c"] == p[1])
        # 可解性：两种 BFS 与 Go 必须三方一致。
        if ok != cell["solvable"] or ok_norm != cell["solvable"]:
            mismatches.append({"start": p, "go": cell["solvable"],
                               "pyMoveBFS": ok, "pyNormBFS": ok_norm})
        # 最少推动数：连通块归并版应与 Go fastsolve 完全相等。
        if ok_norm and pushes_norm != cell["pushCount"]:
            count_mismatches += 1
            mismatches.append({"start": p, "kind": "push-count",
                               "go": cell["pushCount"], "pyNorm": pushes_norm})
        pj = pushable(rows, cols, walls, boxes, p)
        if pj != cell["pushable"]:
            mismatches.append({"start": p, "kind": "pushable-set",
                               "go": cell["pushable"], "py": pj})
    return {
        "name": go["name"],
        "starts": len(starts),
        "goSolved": go["solvedCount"],
        "pySolved": py_solved,
        "pyNormSolved": py_norm_solved,
        "pushCountMismatches": count_mismatches,
        "mismatches": mismatches,
    }


def main(results_dir):
    names = ["demo", "proof", "groupA_8x8", "groupB_8x8", "groupC_10x10", "groupD_10x10"]
    report = []
    for n in names:
        report.append(verify_file(os.path.join(results_dir, n + ".json")))
    out_path = os.path.join(results_dir, "python_verification.json")
    with open(out_path, "w", encoding="utf-8") as f:
        json.dump(report, f, ensure_ascii=False, indent=2)
    for r in report:
        flag = "OK " if not r["mismatches"] else "FAIL"
        print(f"{flag} {r['name']:14s} starts={r['starts']:3d} "
              f"goSolved={r['goSolved']:3d} pySolved={r['pySolved']:3d} "
              f"pyNormSolved={r['pyNormSolved']:3d} "
              f"pushCountMismatch={r['pushCountMismatches']} "
              f"mismatches={len(r['mismatches'])}")
    print("wrote", out_path)
    return 1 if any(r["mismatches"] for r in report) else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1]))
