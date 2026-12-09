#!/usr/bin/env bash
set -euo pipefail

work=${RUNNER_TEMP:-$(mktemp -d)}/phase-gap
rm -rf "$work"
mkdir -p "$work/corpus"
go build -o "$work/vxtest" ./test/cmd/vxtest
git clone -q --depth 1 --branch v0.25.0 https://github.com/golang/mod "$work/corpus/x-mod"
git clone -q --depth 1 --branch v0.7.0 https://github.com/google/go-cmp "$work/corpus/go-cmp"
export GOFLAGS=
python3 - "$work" <<'PY'
import json, os, statistics, subprocess, sys, time

work = sys.argv[1]
edits = {"x-mod": "module", "go-cmp": "cmp/internal/flags"}
runs = 6
out = []


def edit(corpus, n):
    d = os.path.join(work, "corpus", corpus, edits[corpus])
    src = next(f for f in sorted(os.listdir(d)) if f.endswith(".go") and not f.endswith("_test.go") and f != "zz_vxbench.go")
    pkg = next(l.split()[1] for l in open(os.path.join(d, src)) if l.startswith("package "))
    with open(os.path.join(d, "zz_vxbench.go"), "w") as f:
        f.write(f"package {pkg}\n\nvar vxBenchEdit int\n\nfunc init() {{ vxBenchEdit = {n} }}\n")


def timed(cmd, cwd):
    start = time.monotonic()
    p = subprocess.Popen(cmd, cwd=cwd, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    _, status, usage = os.wait4(p.pid, 0)
    return time.monotonic() - start, usage.ru_utime + usage.ru_stime, os.waitstatus_to_exitcode(status)


def gotrace(path):
    buckets, first, last, names, open_ = {}, None, None, set(), {}
    try:
        data = json.load(open(path))
    except Exception:
        return None
    ev = data["traceEvents"] if isinstance(data, dict) else data
    for e in ev:
        ts = e.get("ts")
        if ts is None:
            continue
        end = ts + e.get("dur", 0)
        first = ts if first is None else min(first, ts)
        last = end if last is None else max(last, end)
        name = e.get("name", "")
        kind = (name.rsplit("(", 1)[-1].rstrip(")").split() or ["?"])[0] if name else "?"
        names.add(name)
        if e.get("ph") == "X":
            buckets[kind] = buckets.get(kind, 0) + e.get("dur", 0) / 1e6
        elif e.get("ph") == "B":
            open_[(e.get("tid"), name)] = ts
        elif e.get("ph") == "E" and (e.get("tid"), name) in open_:
            buckets[kind] = buckets.get(kind, 0) + (ts - open_.pop((e.get("tid"), name))) / 1e6
    return buckets, ((last - first) / 1e6 if first is not None else 0), sorted(names)[:15]


def classify(path):
    b = os.path.basename(path)
    if b.endswith(".test"):
        return "test binary"
    known = ("compile", "link", "vet", "asm", "cgo", "cover", "buildid", "go", "git", "test2json", "gcc", "cc", "ld")
    return b if b in known else "other exec"


def union(iv):
    iv.sort()
    tot, cur = 0.0, None
    for a, b in iv:
        if cur is None or a > cur[1]:
            if cur:
                tot += cur[1] - cur[0]
            cur = [a, b]
        else:
            cur[1] = max(cur[1], b)
    return tot + (cur[1] - cur[0] if cur else 0.0)


def straced(cmd, cwd, tf):
    wall, cpu, code = timed(["strace", "-f", "-ttt", "-e", "trace=execve", "-o", tf] + cmd, cwd)
    starts, ends, kind, top = {}, {}, {}, None
    for line in open(tf, errors="replace"):
        f = line.split(None, 2)
        if len(f) < 3 or not f[0].isdigit():
            continue
        pid, ts, rest = int(f[0]), float(f[1]), f[2]
        if top is None:
            top = pid
        if rest.startswith("execve(") and rest.rstrip().endswith("= 0"):
            q = rest.split(chr(34))
            starts[pid] = ts
            kind[pid] = classify(q[1]) if len(q) > 1 else "other exec"
        elif rest.startswith("+++ exited") or rest.startswith("+++ killed"):
            ends[pid] = ts
    spans, allv = {}, []
    for pid, s in starts.items():
        if pid == top or pid not in ends:
            continue
        spans.setdefault(kind[pid], []).append((s, ends[pid]))
        allv.append((s, ends[pid]))
    res = {k: (len(v), sum(b - a for a, b in v), union(v)) for k, v in spans.items()}
    res["ANY CHILD"] = (len(allv), sum(b - a for a, b in allv), union(allv))
    return wall, res


n = 100
for corpus in ["x-mod", "go-cmp"]:
    cwd = os.path.join(work, "corpus", corpus)
    cache = os.path.join(work, "cache-" + corpus)
    vx, gt = [], []
    for i in range(runs):
        for who in ("vxtest", "go test"):
            n += 1
            edit(corpus, n)
            tf = os.path.join(work, f"{corpus}-{who.replace(' ', '')}-{i}.json")
            if who == "vxtest":
                cmd = [os.path.join(work, "vxtest"), "-cache", cache, "-all", "-no-config", "-trace", tf, "--", "-short"]
            else:
                cmd = ["go", "test", "-short", "-debug-trace=" + tf, "./..."]
            wall, cpu, code = timed(cmd, cwd)
            if i > 0:
                (vx if who == "vxtest" else gt).append((wall, cpu, code, tf))
    out += ["", f"### {corpus}: median of {runs - 1}, alternated", ""]
    out.append(f"vxtest wall {statistics.median(r[0] for r in vx):.3f} CPU {statistics.median(r[1] for r in vx):.3f} codes {sorted({r[2] for r in vx})}")
    out.append(f"go test wall {statistics.median(r[0] for r in gt):.3f} CPU {statistics.median(r[1] for r in gt):.3f} codes {sorted({r[2] for r in gt})}")
    phases = {}
    for r in vx:
        try:
            t = json.load(open(r[3]))
        except Exception:
            continue
        for ph, v in t["phases"].items():
            phases.setdefault(ph, []).append((v["wall_s"], v["cpu_s"], v["actions"], v["cached"]))
        phases.setdefault("run total", []).append((t["wall_s"], t["cpu_s"], 0, 0))
    out.append("vxtest phases (median busy wall s / CPU s / actions / cached):")
    for ph, rows in phases.items():
        m = [statistics.median(c) for c in zip(*rows)]
        out.append(f"  {ph}: {m[0]:.3f} / {m[1]:.3f} / {m[2]:.0f} / {m[3]:.0f}")
    st = {"vxtest": [], "go test": []}
    for i in range(3):
        for who in ("vxtest", "go test"):
            n += 1
            edit(corpus, n)
            tf = os.path.join(work, f"strace-{corpus}-{who.replace(' ', '')}-{i}.txt")
            if who == "vxtest":
                cmd = [os.path.join(work, "vxtest"), "-cache", cache, "-all", "-no-config", "--", "-short"]
            else:
                cmd = ["go", "test", "-short", "./..."]
            st[who].append(straced(cmd, cwd, tf))
    for who, rows in st.items():
        out.append(f"{who} child processes under strace (median of 3: count / summed busy s / union wall s):")
        wall = statistics.median(r[0] for r in rows)
        out.append(f"  run wall {wall:.3f}")
        kinds = {k for _, d in rows for k in d}
        for k in sorted(kinds, key=lambda k: -statistics.median(d.get(k, (0, 0, 0))[2] for _, d in rows)):
            m = [statistics.median(d.get(k, (0, 0, 0))[j] for _, d in rows) for j in range(3)]
            out.append(f"  {k}: {m[0]:.0f} / {m[1]:.3f} / {m[2]:.3f}")
        out.append(f"  no child running: {wall - statistics.median(d['ANY CHILD'][2] for _, d in rows):.3f}")
    g = [x for x in (gotrace(r[3]) for r in gt) if x]
    out.append("go test debug-trace (median busy s per action kind, span s):")
    if not g:
        out.append("  no trace written")
    else:
        kinds = {k for b, _, _ in g for k in b}
        for k in sorted(kinds, key=lambda k: -statistics.median(b.get(k, 0) for b, _, _ in g)):
            out.append(f"  {k}: {statistics.median(b.get(k, 0) for b, _, _ in g):.3f}")
        out.append(f"  span: {statistics.median(s for _, s, _ in g):.3f}")
        out.append("  sample names: " + "; ".join(g[0][2]))
print("\n".join(out))
summary = os.environ.get("GITHUB_STEP_SUMMARY")
if summary:
    with open(summary, "a") as f:
        f.write("```\n" + "\n".join(out) + "\n```\n")
PY
