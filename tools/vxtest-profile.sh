#!/usr/bin/env bash
set -euo pipefail

old=$1
new=$2
work=${RUNNER_TEMP:-$(mktemp -d)}/vxtest-ablation
rm -rf "$work"
mkdir -p "$work/corpus"

{
  echo "### spawntrace tests on the runner (uname $(uname -r))"
  echo '```'
  (cd test && go test -count=1 -v -run 'TestNotification|TestFilter|TestRun|TestTrace|TestATracer' ./spawntrace/ 2>&1 | grep -vE '^=== (RUN|PAUSE|CONT)' | head -150 || true)
  echo '```'
} | tee -a "${GITHUB_STEP_SUMMARY:-/dev/null}"

for ref in old new; do
  sha=${!ref}
  git worktree add -q --detach "$work/src-$ref" "$sha"
  (cd "$work/src-$ref" && go build -o "$work/vxtest-$ref" ./test/cmd/vxtest)
  git worktree remove --force "$work/src-$ref"
done

git clone -q --depth 1 --branch v0.25.0 https://github.com/golang/mod "$work/corpus/x-mod"
git clone -q --depth 1 --branch v0.7.0 https://github.com/google/go-cmp "$work/corpus/go-cmp"

export GOFLAGS=
python3 - "$work" <<'PY'
import os, statistics, subprocess, sys, time

work = sys.argv[1]
edits = {"x-mod": "module", "go-cmp": "cmp/internal/flags"}
variants = {
    "old": ("old", {}),
    "new": ("new", {}),
    "new, spawn observation off": ("new", {"VXTEST_SPAWNTRACE": "off"}),
    "go test": (None, {}),
}
runs = 7
out = ["", f"### Changed-warm ablation, no strace, median of {runs - 1} (first round discarded), variants alternated", "",
       "| corpus | variant | wall s | CPU s | peak RSS MB | exit codes |", "| --- | --- | --- | --- | --- | --- |"]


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
    for i in range(runs):
        for v, (ref, env) in variants.items():
            n += 1
            edit(corpus, n)
            if ref is None:
                cmd = ["go", "test", "-short", "./..."]
            else:
                cmd = [os.path.join(work, "vxtest-" + ref), "-cache", os.path.join(work, "abl-" + corpus + "-" + v.replace(" ", "-").replace(",", "")), "-all", "-no-config", "--", "-short"]
            start = time.monotonic()
            p = subprocess.Popen(cmd, cwd=cwd, env={**os.environ, **env}, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
            _, status, usage = os.wait4(p.pid, 0)
            if i > 0:
                got[v].append((time.monotonic() - start, usage.ru_utime + usage.ru_stime, usage.ru_maxrss / 1024, os.waitstatus_to_exitcode(status)))
    for v, rows in got.items():
        codes = ",".join(sorted({str(r[3]) for r in rows}))
        out.append(f"| {corpus} | {v} | {statistics.median(r[0] for r in rows):.2f} | {statistics.median(r[1] for r in rows):.2f} | {statistics.median(r[2] for r in rows):.0f} | {codes} |")
    os.remove(os.path.join(cwd, edits[corpus], "zz_vxbench.go"))
print("\n".join(out))
summary = os.environ.get("GITHUB_STEP_SUMMARY")
if summary:
    with open(summary, "a") as f:
        f.write("\n".join(out) + "\n")
PY
