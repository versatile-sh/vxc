#!/usr/bin/env bash
set -euo pipefail

new=$2
work=${RUNNER_TEMP:-$(mktemp -d)}/stop-profile
rm -rf "$work"
mkdir -p "$work/corpus"
git worktree add -q --detach "$work/src" "$new"
(cd "$work/src" && go build -o "$work/vxtest" ./test/cmd/vxtest)
git worktree remove --force "$work/src"
git clone -q --depth 1 --branch v0.25.0 https://github.com/golang/mod "$work/corpus/x-mod"
export GOFLAGS=
python3 - "$work" <<'PY'
import os, statistics, subprocess, sys, time

work = sys.argv[1]
cwd = os.path.join(work, "corpus", "x-mod")
d = os.path.join(cwd, "module")
src = next(f for f in sorted(os.listdir(d)) if f.endswith(".go") and not f.endswith("_test.go"))
pkg = next(l.split()[1] for l in open(os.path.join(d, src)) if l.startswith("package "))
prof = os.path.join(work, "stops.txt")
n = 0
rows = {"observed": [], "off": []}
stats = []
for i in range(7):
    for variant in rows:
        n += 1
        with open(os.path.join(d, "zz_vxbench.go"), "w") as f:
            f.write(f"package {pkg}\n\nvar vxBenchEdit int\n\nfunc init() {{ vxBenchEdit = {n} }}\n")
        env = dict(os.environ)
        if variant == "off":
            env["VXTEST_SPAWNTRACE"] = "off"
        else:
            env["VXTEST_STOPPROF"] = prof
            if os.path.exists(prof):
                os.remove(prof)
        start = time.monotonic()
        subprocess.run([os.path.join(work, "vxtest"), "-cache", os.path.join(work, "c-" + variant), "-all", "-no-config", "--", "-short"], cwd=cwd, env=env, capture_output=True)
        wall = time.monotonic() - start
        if i == 0:
            continue
        rows[variant].append(wall)
        if variant == "observed" and os.path.exists(prof):
            agg = {}
            for line in open(prof):
                for kv in line.split():
                    k, v = kv.split("=")
                    agg[k] = max(agg.get(k, 0), int(v))
            stats.append(agg)
out = ["### Stop profile, x/mod changed-warm, median of 6", ""]
for v, w in rows.items():
    out.append(f"- wall {v}: {statistics.median(w):.3f} s")
keys = stats[0].keys() if stats else []
out += ["", "| field | median | per seccomp stop |", "| --- | --- | --- |"]
for k in keys:
    m = statistics.median(s[k] for s in stats)
    per = m / max(1, statistics.median(s["seccomp"] for s in stats))
    unit = f"{per / 1000:.2f} us" if k.endswith("Ns") else f"{per:.3f}"
    shown = f"{m / 1e6:.1f} ms" if k.endswith("Ns") else f"{m:.0f}"
    out.append(f"| {k} | {shown} | {unit} |")
print("\n".join(out))
summary = os.environ.get("GITHUB_STEP_SUMMARY")
if summary:
    with open(summary, "a") as f:
        f.write("\n".join(out) + "\n")
PY
