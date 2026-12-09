#!/usr/bin/env bash
set -euo pipefail

ref=$1
work=${RUNNER_TEMP:-$(mktemp -d)}/vxtest-profile
rm -rf "$work"
mkdir -p "$work/corpus" "$work/out"

command -v strace >/dev/null || { sudo apt-get update -qq && sudo apt-get install -y -qq strace; } >/dev/null

git worktree add -q --detach "$work/src" "$ref"
(cd "$work/src" && go build -o "$work/vxtest" ./test/cmd/vxtest)
git worktree remove --force "$work/src"

git clone -q --depth 1 --branch v0.25.0 https://github.com/golang/mod "$work/corpus/x-mod"
git clone -q --depth 1 --branch v0.7.0 https://github.com/google/go-cmp "$work/corpus/go-cmp"

export GOFLAGS=
python3 - "$work" <<'PY'
import collections, os, re, shutil, subprocess, sys, time

work = sys.argv[1]
vxtest = os.path.join(work, "vxtest")
edits = {"x-mod": "module", "go-cmp": "cmp/internal/flags"}
stamp = re.compile(r"^(\d+\.\d+) (.*)$")


def label(exe, argv):
    def after(flag):
        return argv[argv.index(flag) + 1] if flag in argv[:-1] else ""
    if exe == "go":
        sub = argv[1] if len(argv) > 1 else ""
        if sub == "list":
            return "go list " + " ".join(a for a in argv[2:] if a in ("-test", "-deps", "-export"))
        return "go " + " ".join(argv[1:4])[:40]
    if exe == "compile":
        return "compile " + (after("-p") or " ".join(argv[1:2]))
    if exe == "link":
        return "link " + os.path.basename(after("-o"))
    return exe
out = []


def say(s=""):
    print(s, flush=True)
    out.append(s)


def strace(tag, argv, cwd):
    log = os.path.join(work, "out", tag + ".strace")
    trace = os.path.join(work, "out", tag + ".trace.json")
    shutil.rmtree(log, ignore_errors=True)
    os.makedirs(log)
    full = ["strace", "-ff", "--seccomp-bpf", "-q", "-ttt", "-e", "trace=execve,exit_group", "-o", os.path.join(log, "p")] + argv
    if argv[0] == vxtest:
        full = full[:-len(argv)] + [argv[0], "-trace", trace] + argv[1:]
    start = time.time()
    p = subprocess.run(full, cwd=cwd, capture_output=True, text=True)
    wall = time.time() - start
    if p.returncode != 0:
        say(f"{tag}: exit {p.returncode}\n{p.stdout[-2000:]}\n{p.stderr[-2000:]}")
    return log, wall, start


def report(tag, log, wall, t0):
    procs = {}
    for name in os.listdir(log):
        pid = int(name.split(".")[1])
        for raw in open(os.path.join(log, name)):
            m = stamp.match(raw)
            if not m:
                continue
            t, rest = float(m.group(1)), m.group(2)
            if rest.startswith("execve(") and rest.rstrip().endswith("= 0"):
                argv = re.findall(r'"([^"]*)"', rest.split("[", 1)[1].split("]", 1)[0])
                procs[pid] = [label(os.path.basename(rest.split('"')[1]), argv), t, None]
            elif rest.startswith("+++ exited") or rest.startswith("+++ killed"):
                if pid in procs:
                    procs[pid][2] = t
    by = collections.defaultdict(lambda: [0, 0.0, 1e18, 0.0])
    rows = []
    for pid, (exe, s, e) in procs.items():
        e = e or s
        key = exe.split(" ")[0] if exe.split(" ")[0] in ("compile", "link", "asm") else exe
        key = "*.test" if exe.endswith(".test") else key
        b = by[key]
        b[0] += 1
        b[1] += e - s
        b[2] = min(b[2], s - t0)
        b[3] = max(b[3], e - t0)
        rows.append((s - t0, e - t0, exe))
    say(f"### {tag}: wall {wall:.2f} s")
    say("| process | n | sum s | first start s | last end s |")
    say("| --- | --- | --- | --- | --- |")
    for k, (n, tot, first, last) in sorted(by.items(), key=lambda kv: kv[1][2]):
        say(f"| {k} | {n} | {tot:.3f} | {first:.3f} | {last:.3f} |")
    say("")
    say("```")
    for s, e, exe in sorted(rows)[:120]:
        say(f"{s:7.3f} {e:7.3f} {e - s:6.3f} {exe}")
    say("```")
    tr = log[:-len(".strace")] + ".trace.json"
    if os.path.exists(tr):
        say("```")
        say(open(tr).read()[:1500])
        say("```")


def edit(corpus, n):
    d = os.path.join(work, "corpus", corpus, edits[corpus])
    with open(os.path.join(d, "zz_vxbench.go"), "w") as f:
        src = next(n for n in sorted(os.listdir(d)) if n.endswith(".go") and not n.endswith("_test.go") and n != "zz_vxbench.go")
        pkg = next(l.split()[1] for l in open(os.path.join(d, src)) if l.startswith("package "))
        f.write(f"package {pkg}\n\nvar vxBenchEdit int\n\nfunc init() {{ vxBenchEdit = {n} }}\n")


for corpus in ["x-mod", "go-cmp"]:
    cwd = os.path.join(work, "corpus", corpus)
    cache = os.path.join(work, "cache-" + corpus)
    argv = [vxtest, "-cache", cache, "-all", "-no-config", "--", "-short"]
    subprocess.run(argv, cwd=cwd, capture_output=True)
    for i in range(2):
        shutil.rmtree(cache, ignore_errors=True)
        log, wall, t0 = strace(f"{corpus}-first-{i}", argv, cwd)
    report(f"{corpus} first run (vxtest)", log, wall, t0)
    edit(corpus, 1)
    subprocess.run(argv, cwd=cwd, capture_output=True)
    subprocess.run(["go", "test", "-short", "./..."], cwd=cwd, capture_output=True)
    for i in range(2):
        edit(corpus, 2 + i)
        log, wall, t0 = strace(f"{corpus}-changed-{i}", argv, cwd)
    report(f"{corpus} changed-warm (vxtest)", log, wall, t0)
    for i in range(2):
        edit(corpus, 20 + i)
        log, wall, t0 = strace(f"{corpus}-gotestc-changed-{i}", ["go", "test", "-c", "-o", os.path.join(work, "out", "c") + "/", "./..."], cwd)
    report(f"{corpus} changed-warm (go test -c, no run)", log, wall, t0)
    for i in range(2):
        edit(corpus, 10 + i)
        log, wall, t0 = strace(f"{corpus}-gotest-changed-{i}", ["go", "test", "-short", "./..."], cwd)
    report(f"{corpus} changed-warm (go test)", log, wall, t0)
    os.remove(os.path.join(cwd, edits[corpus], "zz_vxbench.go"))

summary = os.environ.get("GITHUB_STEP_SUMMARY")
if summary:
    with open(summary, "a") as f:
        f.write("\n".join(out) + "\n")
PY

python3 - "$work" <<'PY'
import os, statistics, subprocess, sys, time

work = sys.argv[1]
vxtest = os.path.join(work, "vxtest")
edits = {"x-mod": "module", "go-cmp": "cmp/internal/flags"}
variants = {
    "default": ([], {}),
    "spawn observation off": ([], {"VXTEST_SPAWNTRACE": "off"}),
    "vet off": (["-vet=off"], {}),
    "go test": (None, {}),
}
out = ["", "### Changed-warm ablation, no strace, median of 5", "", "| corpus | variant | wall s | CPU s |", "| --- | --- | --- | --- |"]


def edit(corpus, n):
    d = os.path.join(work, "corpus", corpus, edits[corpus])
    src = next(f for f in sorted(os.listdir(d)) if f.endswith(".go") and not f.endswith("_test.go") and f != "zz_vxbench.go")
    pkg = next(l.split()[1] for l in open(os.path.join(d, src)) if l.startswith("package "))
    with open(os.path.join(d, "zz_vxbench.go"), "w") as f:
        f.write(f"package {pkg}\n\nvar vxBenchEdit int\n\nfunc init() {{ vxBenchEdit = {n} }}\n")


n = 100
for corpus in ["x-mod", "go-cmp"]:
    cwd = os.path.join(work, "corpus", corpus)
    got = {v: [] for v in variants}
    for i in range(6):
        for v, (extra, env) in variants.items():
            n += 1
            edit(corpus, n)
            cmd = ["go", "test", "-short", "./..."] if extra is None else [vxtest, "-cache", os.path.join(work, "abl-" + corpus + "-" + v.replace(" ", "-")), "-all", "-no-config", "--", "-short", *extra]
            start = time.monotonic()
            p = subprocess.Popen(cmd, cwd=cwd, env={**os.environ, **env}, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
            _, _, usage = os.wait4(p.pid, 0)
            if i > 0:
                got[v].append((time.monotonic() - start, usage.ru_utime + usage.ru_stime))
    for v, rows in got.items():
        out.append(f"| {corpus} | {v} | {statistics.median(r[0] for r in rows):.2f} | {statistics.median(r[1] for r in rows):.2f} |")
    os.remove(os.path.join(cwd, edits[corpus], "zz_vxbench.go"))
print("\n".join(out))
summary = os.environ.get("GITHUB_STEP_SUMMARY")
if summary:
    with open(summary, "a") as f:
        f.write("\n".join(out) + "\n")
PY
