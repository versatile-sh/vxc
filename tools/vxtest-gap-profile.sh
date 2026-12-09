#!/usr/bin/env bash
set -euo pipefail

corpus=$1
runs=${2:-5}
root=$(git rev-parse --show-toplevel)
work=${RUNNER_TEMP:-$(mktemp -d)}/vxtest-gap-profile
rm -rf "$work"
mkdir -p "$work/corpus" "$work/out"

command -v strace >/dev/null || { sudo apt-get update -qq && sudo apt-get install -y -qq strace; } >/dev/null

(cd "$root" && go build -o "$work/vxtest" ./test/cmd/vxtest)

case $corpus in
  x-mod) git clone -q --depth 1 --branch v0.25.0 https://github.com/golang/mod "$work/corpus/$corpus" ;;
  go-cmp) git clone -q --depth 1 --branch v0.7.0 https://github.com/google/go-cmp "$work/corpus/$corpus" ;;
  echo) git clone -q --depth 1 --branch v5.4.7 https://github.com/labstack/echo "$work/corpus/$corpus" ;;
  *) echo "unknown corpus $corpus" >&2; exit 2 ;;
esac

export GOFLAGS=
export GOCACHE="$work/gocache"
mkdir -p "$GOCACHE"
(cd "$work/corpus/$corpus" && go mod download >/dev/null 2>&1 || true)

python3 - "$work" "$corpus" "$runs" <<'PY'
import collections, glob, json, os, re, shutil, statistics, subprocess, sys, time

work, corpus, runs = sys.argv[1], sys.argv[2], int(sys.argv[3])
cwd = os.path.join(work, "corpus", corpus)
vxtest = os.path.join(work, "vxtest")
edit_dir = {"x-mod": "module", "go-cmp": "cmp/internal/flags", "echo": "."}[corpus]
vx_cache = os.path.join(work, "vxcache")
out = os.path.join(work, "out")
stamp = re.compile(r"^(\d+\.\d+) (.*)$")
counter = [0]


def say(s=""):
    print(s, flush=True)


def edit():
    counter[0] += 1
    d = os.path.join(cwd, edit_dir)
    src = next(f for f in sorted(os.listdir(d)) if f.endswith(".go") and not f.endswith("_test.go") and f != "zz_gap.go")
    pkg = next(l.split()[1] for l in open(os.path.join(d, src)) if l.startswith("package "))
    with open(os.path.join(d, "zz_gap.go"), "w") as f:
        f.write(f"package {pkg}\n\nvar gapEdit int\n\nfunc init() {{ gapEdit = {counter[0]} }}\n")


pre = subprocess.run(["go", "test", "-short", "-count=1", "./..."], cwd=cwd, capture_output=True, text=True)
failing = set(re.findall(r"^FAIL\s+(\S+)", pre.stdout + pre.stderr, re.M))
listed = subprocess.run(["go", "list", "./..."], cwd=cwd, capture_output=True, text=True).stdout.split()
patterns = [p for p in listed if p not in failing]


def cmd(side, extra=()):
    if side == "go test":
        return ["go", "test", "-short", *patterns]
    return [vxtest, "-cache", vx_cache, "-all", "-no-config", *extra, *patterns, "--", "-short"]


def timed(argv, env=None):
    start = time.monotonic()
    p = subprocess.Popen(argv, cwd=cwd, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, env=dict(os.environ, **(env or {})))
    _, status, usage = os.wait4(p.pid, 0)
    return time.monotonic() - start, usage.ru_utime + usage.ru_stime


for side in ("vxtest", "go test"):
    edit()
    timed(cmd(side))
    edit()
    timed(cmd(side))

say(f"## {corpus}: changed-warm attribution, {len(patterns)} packages")


def union(iv):
    total, end = 0.0, None
    cur = None
    for s, e in sorted(iv):
        if cur is None or s > cur[1]:
            if cur:
                total += cur[1] - cur[0]
            cur = [s, e]
        else:
            cur[1] = max(cur[1], e)
    if cur:
        total += cur[1] - cur[0]
    return total


def kind(argv):
    exe = os.path.basename(argv[0]) if argv else "?"
    if exe == "go":
        return "go " + (argv[1] if len(argv) > 1 else "")
    if exe.endswith(".test"):
        return "test binary"
    return exe


def timeline(tag, argv, env=None):
    log = os.path.join(out, tag + ".strace")
    shutil.rmtree(log, ignore_errors=True)
    os.makedirs(log)
    full = ["strace", "-ff", "--seccomp-bpf", "-q", "-ttt", "-e", "trace=execve,exit_group", "-o", os.path.join(log, "p")] + argv
    t0 = time.time()
    p = subprocess.run(full, cwd=cwd, capture_output=True, text=True, env=dict(os.environ, **(env or {})))
    t1 = time.time()
    procs = {}
    for name in os.listdir(log):
        pid = int(name.split(".")[1])
        for raw in open(os.path.join(log, name)):
            m = stamp.match(raw)
            if not m:
                continue
            t, rest = float(m.group(1)), m.group(2)
            if rest.startswith("execve(") and rest.rstrip().endswith("= 0"):
                a = re.findall(r'"([^"]*)"', rest.split("[", 1)[1].split("]", 1)[0]) if "[" in rest else []
                procs[pid] = [kind(a) if a else "?", t, None, a]
            elif rest.startswith("+++ exited") or rest.startswith("+++ killed"):
                if pid in procs:
                    procs[pid][2] = t
    return procs, t0, t1


def report(tag, procs, t0, t1):
    top = min(procs.values(), key=lambda x: x[1])
    children = [v for v in procs.values() if v is not top and v[2]]
    by = collections.defaultdict(list)
    for k, s, e, _ in children:
        by[k if not k.startswith("go ") else k].append((s, e))
    wall = t1 - t0
    first = min(s for _, s, _, _ in children) - t0 if children else 0
    last = max(e for _, _, e, _ in children) if children else t1
    all_iv = [(s, e) for _, s, e, _ in children]
    busy = union(all_iv)
    say(f"### {tag}: wall {wall:.3f} s, children {len(children)}, first child exec at +{first:.3f} s, last child exit to end {t1 - last:.3f} s, union of children {busy:.3f} s, no child running {wall - busy:.3f} s")
    say("| child | n | sum s | union s | first start s | last end s |")
    say("| --- | --- | --- | --- | --- | --- |")
    for k, iv in sorted(by.items(), key=lambda kv: min(s for s, _ in kv[1])):
        say(f"| {k} | {len(iv)} | {sum(e - s for s, e in iv):.3f} | {union(iv):.3f} | {min(s for s, _ in iv) - t0:.3f} | {max(e for _, e in iv) - t0:.3f} |")
    say()
    return {"wall": wall, "first": first, "tail": t1 - last, "busy": busy, "idle": wall - busy}


say("### process timelines, strace on execve and exit only")
summary = {}
for side in ("vxtest", "go test"):
    rows = []
    for i in range(runs):
        edit()
        procs, t0, t1 = timeline(f"{side.replace(' ', '')}-{i}", cmd(side))
        say(f"run {i + 1}")
        rows.append(report(f"{corpus} {side} changed-warm #{i + 1}", procs, t0, t1))
    summary[side] = {k: statistics.median(r[k] for r in rows) for k in rows[0]}
say("### median of the process timelines")
say("| tool | wall s | start to first child s | no child running s | last child to end s |")
say("| --- | --- | --- | --- | --- |")
for side, m in summary.items():
    say(f"| {side} | {m['wall']:.3f} | {m['first']:.3f} | {m['idle']:.3f} | {m['tail']:.3f} |")
say()

say("### vxtest phase trace, -trace, no strace")
traces = []
for i in range(runs):
    edit()
    tf = os.path.join(out, f"trace-{i}.json")
    wall, cpu = timed(cmd("vxtest", ["-trace", tf]))
    t = json.load(open(tf))
    traces.append((wall, cpu, t))
    sp = sorted(t.get("spans") or [], key=lambda s: s["start"])
    say(f"run {i + 1}: process wall {wall:.3f} s, CPU {cpu:.3f} s, trace wall {t['wall_s']:.3f} s, trace CPU {t['cpu_s']:.3f} s")
    say("| phase | wall s (busy, summed) | CPU s | actions | cached |")
    say("| --- | --- | --- | --- | --- |")
    for ph in ("select", "compile", "link", "vet", "test", "go"):
        p = t["phases"].get(ph)
        if p:
            say(f"| {ph} | {p['wall_s']:.3f} | {p['cpu_s']:.3f} | {p['actions']} | {p['cached']} |")
    if sp:
        from datetime import datetime

        def ts(x):
            x = x.rstrip("Z")
            if "." in x:
                head, frac = x.split(".", 1)
                frac = re.sub(r"[+-]\d\d:\d\d$", "", frac)[:6]
                x = head + "." + frac
            return datetime.fromisoformat(x).timestamp()

        begin = min(ts(s["start"]) for s in sp)
        ends = max(ts(s["end"]) for s in sp)
        by = collections.defaultdict(list)
        for s in sp:
            by[s["phase"]].append((ts(s["start"]), ts(s["end"])))
        say(f"spans: first starts {begin - (ends - t['wall_s']) :.3f} s after the run start, last ends at {ends - begin:.3f} s after the first, union per phase " + ", ".join(f"{k} {union(v):.3f}" for k, v in by.items()))
    say()
walls = [w for w, _, _ in traces]
say(f"vxtest -trace median process wall {statistics.median(walls):.3f} s, trace-reported wall {statistics.median(t['wall_s'] for _, _, t in traces):.3f} s")
say()

say("### vxtest CPU profile (VXC_DEBUG=cpu), merged over the runs")
dirs = []
for i in range(runs):
    edit()
    d = os.path.join(out, f"debug-{i}")
    shutil.rmtree(d, ignore_errors=True)
    wall, cpu = timed(cmd("vxtest"), {"VXC_DEBUG": "cpu", "VXC_DEBUG_DIR": d})
    dirs.append(os.path.join(d, "cpu.pprof"))
    say(f"run {i + 1}: wall {wall:.3f} s, CPU {cpu:.3f} s")
profs = [p for p in dirs if os.path.exists(p)]
if profs:
    for flag in ("-top", "-top -cum"):
        r = subprocess.run(["go", "tool", "pprof", *flag.split(), "-nodecount=45", vxtest, *profs], capture_output=True, text=True)
        say(f"```\n{flag}\n{r.stdout[:6000]}{r.stderr[-500:]}\n```")
else:
    say("no cpu.pprof written")
say()

say("### strace -f -c, syscall summary of one changed-warm run (ptrace slows the run; compare counts, not wall)")
for side in ("vxtest", "go test"):
    edit()
    f = os.path.join(out, side.replace(" ", "") + ".sum")
    subprocess.run(["strace", "-f", "-c", "-S", "time", "-q", "-o", f] + cmd(side), cwd=cwd, capture_output=True, text=True)
    lines = open(f).read().splitlines()
    say(f"```\n{side}\n" + "\n".join(lines[:22] + lines[-3:]) + "\n```")
    say()

say("### vxtest syscall summary with --seccomp-bpf over process-control and file-open calls only")
for side in ("vxtest", "go test"):
    edit()
    f = os.path.join(out, side.replace(" ", "") + ".sel")
    subprocess.run(["strace", "-f", "-c", "--seccomp-bpf", "-q", "-e", "trace=execve,openat,newfstatat,statx,stat,lstat,clone,clone3,wait4,pipe2,read,write", "-o", f] + cmd(side), cwd=cwd, capture_output=True, text=True)
    say(f"```\n{side}\n" + open(f).read()[:2500] + "\n```")
    say()
PY
