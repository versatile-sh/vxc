#!/usr/bin/env bash
set -euo pipefail

old=$1
new=$2
runs=${3:-5}
work=${RUNNER_TEMP:-$(mktemp -d)}/first-run-bench
rm -rf "$work"
mkdir -p "$work/corpus"

for side in old new; do
  ref=${!side}
  git worktree add -q --detach "$work/src-$side" "$ref"
  (cd "$work/src-$side" && go build -o "$work/vxtest-$side" ./test/cmd/vxtest)
  git worktree remove --force "$work/src-$side"
done

git clone -q --depth 1 --branch v0.25.0 https://github.com/golang/mod "$work/corpus/x-mod"
git clone -q --depth 1 --branch v0.7.0 https://github.com/google/go-cmp "$work/corpus/go-cmp"

export GOFLAGS=
python3 - "$work" "$runs" "$old" "$new" <<'PY'
import os, re, shutil, statistics, subprocess, sys, time

work, runs, old_ref, new_ref = sys.argv[1], int(sys.argv[2]), sys.argv[3], sys.argv[4]
sides = ["old", "new"]
edited = {"x-mod": "module", "go-cmp": "cmp/internal/flags"}
rows = []
same = {}


def build_flags(side):
    usage = subprocess.run([os.path.join(work, "vxtest-" + side), "-h"], capture_output=True, text=True)
    return ["-build", "native"] if "-build" in usage.stdout + usage.stderr else []


flags = {side: build_flags(side) for side in sides}


def argv(side, corpus):
    if side == "go test":
        return ["go", "test", "-short", "./..."]
    return [os.path.join(work, "vxtest-" + side), "-cache", os.path.join(work, "cache-" + side + "-" + corpus), *flags[side], "-all", "-no-config", "--", "-short"]


def normal(text):
    lines = [l for l in text.splitlines() if not l.startswith("vxtest: ")]
    return "\n".join(re.sub(r"\t[0-9.]+s$|\t\(cached\)$", "", l) for l in lines)


def run(corpus, side, cold):
    if cold:
        shutil.rmtree(os.path.join(work, "cache-" + side + "-" + corpus), ignore_errors=True)
    cmd = argv(side, corpus)
    log = os.path.join(work, "last.log")
    start = time.monotonic()
    with open(log, "w") as out:
        proc = subprocess.Popen(cmd, cwd=os.path.join(work, "corpus", corpus), stdout=out, stderr=subprocess.STDOUT)
        _, status, usage = os.wait4(proc.pid, 0)
    wall = time.monotonic() - start
    code = os.waitstatus_to_exitcode(status)
    with open(log) as f:
        text = f.read()
    if code != 0:
        sys.exit(f"{side} ({' '.join(cmd)}) exited {code} on {corpus}:\n{text[-4000:]}")
    return (wall, usage.ru_utime + usage.ru_stime, usage.ru_maxrss / 1024, code), normal(text)


def edit(corpus, n):
    d = os.path.join(work, "corpus", corpus, edited[corpus])
    src = next(f for f in sorted(os.listdir(d)) if f.endswith(".go") and not f.endswith("_test.go") and f != "zz_bench.go")
    pkg = next(l.split()[1] for l in open(os.path.join(d, src)) if l.startswith("package "))
    with open(os.path.join(d, "zz_bench.go"), "w") as f:
        f.write(f"package {pkg}\n\nvar benchEdit int\n\nfunc init() {{ benchEdit = {n} }}\n")


def measure(corpus, scenario, members, cold):
    got = {side: [] for side in members}
    outs = {side: set() for side in members}
    n = 0
    for i in range(runs):
        for side in members if i % 2 == 0 else list(reversed(members)):
            if not cold:
                n += 1
                edit(corpus, n)
            row, text = run(corpus, side, cold)
            got[side].append(row)
            outs[side].add(text)
    for side in members:
        wall, cpu, rss, code = zip(*got[side])
        rows.append((corpus, scenario, side, statistics.median(wall), statistics.median(cpu), statistics.median(rss), sorted(set(code))))
    same[(corpus, scenario)] = outs["old"] == outs["new"]


for corpus in ["x-mod", "go-cmp"]:
    for side in sides:
        run(corpus, side, True)
    measure(corpus, "first run", sides, True)
    for side in sides + ["go test"]:
        edit(corpus, 0)
        run(corpus, side, False)
    measure(corpus, "changed-warm", sides + ["go test"], False)
    os.remove(os.path.join(work, "corpus", corpus, edited[corpus], "zz_bench.go"))

lines = [
    f"Median of {runs}, refs alternated. old = `{old_ref}`, new = `{new_ref}`.",
    "First run: empty vxtest cache, warm GOCACHE. Changed-warm: one file added with a new init in a package others import, every cache warm.",
    f"Build flags: old `{' '.join(flags['old']) or 'default'}`, new `{' '.join(flags['new']) or 'default'}`. Every run exited 0.",
    "",
    "| corpus | scenario | ref | wall s | CPU s | peak RSS MB | exit codes | old and new output identical |",
    "| --- | --- | --- | --- | --- | --- | --- | --- |",
]
for corpus, scenario, side, wall, cpu, rss, codes in rows:
    lines.append(f"| {corpus} | {scenario} | {side} | {wall:.2f} | {cpu:.2f} | {rss:.0f} | {','.join(map(str, codes))} | {'yes' if same[(corpus, scenario)] else 'NO'} |")
text = "\n".join(lines) + "\n"
print(text)
summary = os.environ.get("GITHUB_STEP_SUMMARY")
if summary:
    with open(summary, "a") as f:
        f.write(text)
if not all(same.values()):
    sys.exit("old and new printed different results")
PY
