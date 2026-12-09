#!/usr/bin/env bash
set -euo pipefail

corpus=$1
mode=${2:-changed}
runs=${3:-5}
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

python3 - "$work" "$corpus" "$mode" "$runs" <<'PY'
import collections, json, os, re, shutil, statistics, subprocess, sys, threading, time
from datetime import datetime

work, corpus, mode, runs = sys.argv[1], sys.argv[2], sys.argv[3], int(sys.argv[4])
cwd = os.path.join(work, "corpus", corpus)
vxtest = os.path.join(work, "vxtest")
edit_dir = {"x-mod": "module", "go-cmp": "cmp/internal/flags", "echo": "."}[corpus]
vx_cache = os.path.join(work, "vxcache")
base_cache = os.path.join(work, "gocache")
out = os.path.join(work, "out")
counter = [0]
cold = mode == "cold"


def say(s=""):
    print(s, flush=True)


def edit():
    counter[0] += 1
    d = os.path.join(cwd, edit_dir)
    src = next(f for f in sorted(os.listdir(d)) if f.endswith(".go") and not f.endswith("_test.go") and f != "zz_gap.go")
    pkg = next(l.split()[1] for l in open(os.path.join(d, src)) if l.startswith("package "))
    with open(os.path.join(d, "zz_gap.go"), "w") as f:
        f.write(f"package {pkg}\n\nvar gapEdit int\n\nfunc init() {{ gapEdit = {counter[0]} }}\n")


def fresh_cache():
    counter[0] += 1
    shutil.rmtree(vx_cache, ignore_errors=True)
    c = os.path.join(work, f"gocache-cold-{counter[0]}")
    shutil.rmtree(c, ignore_errors=True)
    os.makedirs(c)
    return c


def prepare():
    if cold:
        return {"GOCACHE": fresh_cache()}
    edit()
    return {"GOCACHE": base_cache}


pre = subprocess.run(["go", "test", "-short", "-count=1", "./..."], cwd=cwd, capture_output=True, text=True)
failing = set(re.findall(r"^FAIL\s+(\S+)", pre.stdout + pre.stderr, re.M))
listed = subprocess.run(["go", "list", "./..."], cwd=cwd, capture_output=True, text=True).stdout.split()
patterns = [p for p in listed if p not in failing]


def cmd(side, extra=()):
    if side == "go test":
        return ["go", "test", "-short", *patterns]
    return [vxtest, "-cache", vx_cache, "-all", "-no-config", *extra, *patterns, "--", "-short"]


def clean(env):
    if cold:
        shutil.rmtree(env["GOCACHE"], ignore_errors=True)


def timed(argv, env):
    start = time.monotonic()
    p = subprocess.Popen(argv, cwd=cwd, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, env=dict(os.environ, **env))
    _, status, usage = os.wait4(p.pid, 0)
    return time.monotonic() - start, usage.ru_utime + usage.ru_stime


if not cold:
    for side in ("vxtest", "go test"):
        for _ in range(2):
            env = prepare()
            timed(cmd(side), env)


def union(iv):
    total, cur = 0.0, None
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


def label(argv):
    if not argv:
        return "?"
    exe = os.path.basename(argv[0])

    def after(flag):
        return argv[argv.index(flag) + 1] if flag in argv[:-1] else ""

    if exe == "go":
        return "go " + (argv[1] if len(argv) > 1 else "")
    if exe == "compile":
        return "compile " + after("-p")
    if exe == "link":
        return "link " + os.path.basename(after("-o"))
    if exe.endswith(".test"):
        return "test " + exe
    if exe in ("vxtest", "vxtest-g") or exe.startswith("vxtest"):
        return "vxtest " + (argv[1] if len(argv) > 1 and not argv[1].startswith("-") else "")
    return exe


def kind(lab):
    k = lab.split(" ")[0]
    return k


side_tag = [""]


def sample(argv, env):
    procs = {}
    stop = threading.Event()
    root = {}
    t_ref = time.monotonic()

    def parent(pid):
        try:
            with open(f"/proc/{pid}/stat") as f:
                s = f.read()
            return int(s[s.rindex(")") + 2:].split()[1])
        except (OSError, ValueError):
            return None

    def cmdline(pid):
        try:
            with open(f"/proc/{pid}/cmdline", "rb") as f:
                return [x.decode("utf-8", "replace") for x in f.read().split(b"\0") if x]
        except OSError:
            return []

    def loop():
        while not stop.is_set():
            now = time.monotonic() - t_ref
            pid_root = root.get("pid")
            if pid_root:
                parents = {}
                for n in os.listdir("/proc"):
                    if n.isdigit():
                        pp = parent(n)
                        if pp is not None:
                            parents[int(n)] = pp
                alive = {pid_root}
                grew = True
                while grew:
                    grew = False
                    for pid, pp in parents.items():
                        if pid not in alive and pp in alive:
                            alive.add(pid)
                            grew = True
                for pid in alive:
                    if pid == pid_root:
                        continue
                    c = cmdline(pid)
                    e = procs.setdefault(pid, {"first": now, "last": now, "cmd": c, "ppid": parents[pid]})
                    e["last"] = now
                    if c:
                        e["cmd"] = c
            time.sleep(0.0005)

    th = threading.Thread(target=loop, daemon=True)
    th.start()
    start = time.monotonic()
    p = subprocess.Popen(argv, cwd=cwd, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, env=dict(os.environ, **env))
    root["pid"] = p.pid
    _, status, usage = os.wait4(p.pid, 0)
    wall = time.monotonic() - start
    stop.set()
    th.join()
    off = start - t_ref
    rows = []
    for pid, e in procs.items():
        if pid == p.pid:
            continue
        rows.append((max(e["first"] - off, 0.0), max(e["last"] - off, 0.0), label(e["cmd"]), pid, e["ppid"], " ".join(e["cmd"])[:230]))
    return wall, usage.ru_utime + usage.ru_stime, sorted(rows)


def analyse(rows, wall):
    iv = [(r[0], r[1] + 0.001) for r in rows]
    busy = union(iv)
    first = min((r[0] for r in rows), default=0.0)
    last = max((r[1] for r in rows), default=0.0)
    by = collections.defaultdict(list)
    for s, e, lab, *_ in rows:
        by[kind(lab)].append((s, e + 0.001))
    return {"wall": wall, "first": first, "tail": wall - last, "idle": wall - busy, "busy": busy, "by": by}


def table(tag, a):
    say(f"{tag}: wall {a['wall']:.3f} s, start to first child {a['first']:.3f} s, last child to end {a['tail']:.3f} s, no child alive {a['idle']:.3f} s")
    say("| child kind | n | sum s | union s | first start s | last end s |")
    say("| --- | --- | --- | --- | --- | --- |")
    for k, iv in sorted(a["by"].items(), key=lambda kv: min(s for s, _ in kv[1])):
        say(f"| {k} | {len(iv)} | {sum(e - s for s, e in iv):.3f} | {union(iv):.3f} | {min(s for s, _ in iv):.3f} | {max(e for _, e in iv):.3f} |")
    say()


def chrono(rows, limit=260):
    say("```")
    say(" start    end   dur  child")
    shown = 0
    for s, e, lab, *_ in rows:
        if e - s < 0.004 and not lab.startswith(("compile", "link", "test", "vxtest", "go ")):
            continue
        say(f"{s:6.3f} {e:6.3f} {e - s:5.3f}  {lab}")
        shown += 1
        if shown >= limit:
            say("... truncated")
            break
    say("```")
    say()


def detail(side, rows):
    byp = {r[3]: r for r in rows}
    say(f"#### {side}: compile and link children by parent process, median-wall run")
    say("| parent | kind | n | sum s |")
    say("| --- | --- | --- | --- |")
    agg = collections.defaultdict(lambda: [0, 0.0])
    for s, e, lab, pid, ppid, cl in rows:
        k = kind(lab)
        if k in ("compile", "link", "asm", "cgo", "gcc", "vet", "test"):
            par = byp[ppid][2] if ppid in byp else "tool"
            agg[(par.split(" ")[0] + (" " + par.split(" ")[1] if par.startswith("go ") else ""), k)][0] += 1
            agg[(par.split(" ")[0] + (" " + par.split(" ")[1] if par.startswith("go ") else ""), k)][1] += e - s
    for (par, k), (n, t) in sorted(agg.items()):
        say(f"| {par} | {k} | {n} | {t:.3f} |")
    say()
    say(f"#### {side}: go and vxtest children, full command line")
    say("```")
    for s, e, lab, pid, ppid, cl in rows:
        if lab.startswith(("go ", "vxtest")):
            say(f"{s:6.3f} {e:6.3f} {cl}")
    say("```")
    dup = collections.defaultdict(list)
    for s, e, lab, pid, ppid, cl in rows:
        if lab.startswith("compile "):
            dup[lab].append((s, e, byp[ppid][2] if ppid in byp else "tool"))
    say(f"#### {side}: packages compiled more than once")
    say("```")
    n = 0
    for lab, v in sorted(dup.items(), key=lambda kv: -len(kv[1])):
        if len(v) > 1 and n < 40:
            say(f"{lab} x{len(v)}: " + "; ".join(f"{s:.2f}-{e:.2f} by {p}" for s, e, p in v[:4]))
            n += 1
    say("```")
    say()


say(f"## {corpus}: {mode} attribution, {len(patterns)} packages, {runs} runs per tool")
say("### process timelines, sampled from /proc every 1 ms (no ptrace); children shorter than a few ms can be missed")
summary = {}
counts = {}
for side in ("vxtest", "go test"):
    results = []
    for i in range(runs):
        env = prepare()
        side_tag[0] = side
        wall, cpu, rows = sample(cmd(side), env)
        a = analyse(rows, wall)
        results.append((wall, cpu, rows, a))
        say(f"{side} run {i + 1}: wall {wall:.3f} s, CPU {cpu:.3f} s, children seen {len(rows)}")
        clean(env)
    results.sort(key=lambda r: r[0])
    mid = results[len(results) // 2]
    table(f"{corpus} {side} {mode}, the median-wall run", mid[3])
    chrono(mid[2])
    summary[side] = {k: statistics.median(r[3][k] for r in results) for k in ("wall", "first", "tail", "idle", "busy")}
    summary[side]["cpu"] = statistics.median(r[1] for r in results)
    c = collections.Counter(kind(r[2]) for r in mid[2])
    detail(side, mid[2])
    counts[side] = c
say("### median of the timelines")
say("| tool | wall s | CPU s | start to first child s | no child alive s | last child to end s |")
say("| --- | --- | --- | --- | --- | --- |")
for side, m in summary.items():
    say(f"| {side} | {m['wall']:.3f} | {m['cpu']:.2f} | {m['first']:.3f} | {m['idle']:.3f} | {m['tail']:.3f} |")
say()
say("### children by kind, median-wall run")
say("| kind | vxtest | go test |")
say("| --- | --- | --- |")
for k in sorted(set(counts["vxtest"]) | set(counts["go test"])):
    say(f"| {k} | {counts['vxtest'].get(k, 0)} | {counts['go test'].get(k, 0)} |")
say()

say("### vxtest phase trace, -trace")
for i in range(min(runs, 3)):
    env = prepare()
    tf = os.path.join(out, f"trace-{i}.json")
    wall, cpu = timed(cmd("vxtest", ["-trace", tf]), env)
    t = json.load(open(tf))
    say(f"run {i + 1}: process wall {wall:.3f} s, CPU {cpu:.3f} s, trace wall {t['wall_s']:.3f} s, trace CPU {t['cpu_s']:.3f} s")
    say("| phase | wall s (summed) | CPU s | actions | cached |")
    say("| --- | --- | --- | --- | --- |")
    for ph in ("select", "compile", "link", "vet", "test", "go"):
        p = t["phases"].get(ph)
        if p:
            say(f"| {ph} | {p['wall_s']:.3f} | {p['cpu_s']:.3f} | {p['actions']} | {p['cached']} |")
    sp = t.get("spans") or []
    if sp:
        def ts(x):
            x = x.rstrip("Z")
            if "." in x:
                head, frac = x.split(".", 1)
                frac = re.sub(r"[+-]\d\d:\d\d$", "", frac)[:6]
                x = head + "." + frac
            return datetime.fromisoformat(x).timestamp()
        begin = min(ts(s["start"]) for s in sp)
        end = max(ts(s["end"]) for s in sp)
        say(f"spans cover {end - begin:.3f} s of the {t['wall_s']:.3f} s run; the {t['wall_s'] - (end - begin):.3f} s outside the spans is not traced")
        by = collections.defaultdict(list)
        for s in sp:
            by[s["phase"]].append((ts(s["start"]), ts(s["end"])))
        say("union per phase: " + ", ".join(f"{k} {union(v):.3f}" for k, v in by.items()))
    say()
    clean(env)

say("### vxtest CPU profile (VXC_DEBUG=cpu), merged over the runs")
dirs = []
total_wall = 0.0
for i in range(runs):
    env = prepare()
    d = os.path.join(out, f"debug-{i}")
    shutil.rmtree(d, ignore_errors=True)
    wall, cpu = timed(cmd("vxtest"), dict(env, VXC_DEBUG="cpu", VXC_DEBUG_DIR=d))
    total_wall += wall
    dirs.append(os.path.join(d, "cpu.pprof"))
    say(f"run {i + 1}: wall {wall:.3f} s, CPU of the whole run {cpu:.3f} s")
    clean(env)
profs = [p for p in dirs if os.path.exists(p)]
if profs:
    for flag in ("-top", "-top -cum"):
        r = subprocess.run(["go", "tool", "pprof", *flag.split(), "-nodecount=40", vxtest, *profs], capture_output=True, text=True)
        say(f"```\n{flag}\n{r.stdout[:5200]}{r.stderr[-300:]}\n```")
else:
    say("no cpu.pprof written")
say()

say("### strace -f -c, syscall summary of one run (ptrace slows the run; compare counts, not wall)")
for side in ("vxtest", "go test"):
    env = prepare()
    f = os.path.join(out, side.replace(" ", "") + ".sum")
    subprocess.run(["strace", "-f", "-c", "-S", "time", "-q", "-o", f] + cmd(side), cwd=cwd, capture_output=True, text=True, env=dict(os.environ, **env))
    lines = open(f).read().splitlines()
    say(f"```\n{side}\n" + "\n".join(lines[:22] + lines[-3:]) + "\n```")
    say()
    clean(env)

say("### strace -f -c --seccomp-bpf, the process and file calls only")
for side in ("vxtest", "go test"):
    env = prepare()
    f = os.path.join(out, side.replace(" ", "") + ".sel")
    subprocess.run(["strace", "-f", "-c", "--seccomp-bpf", "-q", "-e", "trace=execve,openat,newfstatat,statx,stat,lstat,clone,clone3,wait4,pipe2,read,write", "-o", f] + cmd(side), cwd=cwd, capture_output=True, text=True, env=dict(os.environ, **env))
    say(f"```\n{side}\n" + open(f).read()[:2200] + "\n```")
    say()
    clean(env)

if cold:
    say("### counterfactual: go tool -n test2json built into the same fresh GOCACHE before the timed run")
    say("| tool | go tool -n test2json s | timed run s | CPU of the timed run s |")
    say("| --- | --- | --- | --- |")
    agg = {"vxtest": [], "go test": []}
    for i in range(3):
        for side in (("vxtest", "go test") if i % 2 == 0 else ("go test", "vxtest")):
            env = {"GOCACHE": fresh_cache()}
            t_tool, _ = timed(["go", "tool", "-n", "test2json"], env)
            wall, cpu = timed(cmd(side), env)
            agg[side].append((t_tool, wall, cpu))
            shutil.rmtree(env["GOCACHE"], ignore_errors=True)
    for side, v in agg.items():
        say(f"| {side} | {statistics.median(x[0] for x in v):.2f} | {statistics.median(x[1] for x in v):.2f} | {statistics.median(x[2] for x in v):.2f} |")
    say()
PY
