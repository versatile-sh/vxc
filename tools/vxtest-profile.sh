#!/usr/bin/env bash
set -euo pipefail

ref=$1
work=${RUNNER_TEMP:-$(mktemp -d)}/vxtest-profile
rm -rf "$work"
mkdir -p "$work/corpus" "$work/out"

command -v strace >/dev/null || sudo apt-get install -y -qq strace >/dev/null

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
line = re.compile(r"^(\d+) +(\d+\.\d+) (.*)$")
out = []


def say(s=""):
    print(s, flush=True)
    out.append(s)


def strace(tag, argv, cwd):
    log = os.path.join(work, "out", tag + ".strace")
    trace = os.path.join(work, "out", tag + ".trace.json")
    full = ["strace", "-f", "--seccomp-bpf", "-q", "-ttt", "-e", "trace=execve,exit_group", "-o", log] + argv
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
    for raw in open(log):
        m = line.match(raw)
        if not m:
            continue
        pid, t, rest = int(m.group(1)), float(m.group(2)), m.group(3)
        if rest.startswith("execve(") and rest.rstrip().endswith("= 0"):
            exe = os.path.basename(rest.split('"')[1])
            args = re.findall(r'"([^"]*)"', rest.split("[", 1)[1].split("]", 1)[0])[1:4]
            if exe == "go":
                exe = "go " + " ".join(args)[:48]
            procs[pid] = [exe, t, None]
        elif rest.startswith("+++ exited") or rest.startswith("+++ killed"):
            if pid in procs:
                procs[pid][2] = t
    by = collections.defaultdict(lambda: [0, 0.0, 1e18, 0.0])
    rows = []
    for pid, (exe, s, e) in procs.items():
        e = e or s
        key = "*.test" if exe.endswith(".test") else exe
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
    for s, e, exe in sorted(rows)[:80]:
        say(f"{s:7.3f} {e:7.3f} {e - s:6.3f} {exe}")
    say("```")
    tr = log.replace(".strace", ".trace.json")
    if os.path.exists(tr):
        say("```")
        say(open(tr).read()[:1500])
        say("```")


def edit(corpus, n):
    d = os.path.join(work, "corpus", corpus, edits[corpus])
    with open(os.path.join(d, "zz_vxbench.go"), "w") as f:
        pkg = subprocess.run(["go", "list", "-f", "{{.Name}}", "."], cwd=d, capture_output=True, text=True).stdout.strip()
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
        edit(corpus, 10 + i)
        log, wall, t0 = strace(f"{corpus}-gotest-changed-{i}", ["go", "test", "-short", "./..."], cwd)
    report(f"{corpus} changed-warm (go test)", log, wall, t0)
    os.remove(os.path.join(cwd, edits[corpus], "zz_vxbench.go"))

summary = os.environ.get("GITHUB_STEP_SUMMARY")
if summary:
    with open(summary, "a") as f:
        f.write("\n".join(out) + "\n")
PY
