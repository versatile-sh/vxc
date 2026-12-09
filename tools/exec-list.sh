#!/usr/bin/env bash
set -euo pipefail

work=${RUNNER_TEMP:-$(mktemp -d)}/exec-list
rm -rf "$work"
mkdir -p "$work/corpus"
go build -o "$work/vxtest" ./test/cmd/vxtest
git clone -q --depth 1 --branch v0.25.0 https://github.com/golang/mod "$work/corpus/x-mod"
git clone -q --depth 1 --branch v0.7.0 https://github.com/google/go-cmp "$work/corpus/go-cmp"
export GOFLAGS=
python3 - "$work" <<'PY'
import os, re, subprocess, sys

work = sys.argv[1]
edits = {"x-mod": "module", "go-cmp": "cmp/internal/flags"}
out = []


def edit(corpus, n):
    d = os.path.join(work, "corpus", corpus, edits[corpus])
    src = next(f for f in sorted(os.listdir(d)) if f.endswith(".go") and not f.endswith("_test.go") and f != "zz_vxbench.go")
    pkg = next(l.split()[1] for l in open(os.path.join(d, src)) if l.startswith("package "))
    with open(os.path.join(d, "zz_vxbench.go"), "w") as f:
        f.write(f"package {pkg}\n\nvar vxBenchEdit int\n\nfunc init() {{ vxBenchEdit = {n} }}\n")


def command(who, corpus):
    if who == "vxtest":
        return [os.path.join(work, "vxtest"), "-cache", os.path.join(work, "cache-" + corpus), "-all", "-no-config", "--", "-short"]
    return ["go", "test", "-short", "./..."]


def run(who, corpus, trace):
    cmd = command(who, corpus)
    if trace:
        cmd = ["strace", "-f", "-ttt", "-s", "400", "-e", "trace=execve", "-o", trace] + cmd
    p = subprocess.run(cmd, cwd=os.path.join(work, "corpus", corpus), capture_output=True, text=True, env={**os.environ, "VXTEST_WHY": "1"})
    why = [l for l in p.stderr.splitlines() if l.startswith("WHY:")]
    return p.stdout + "".join("WHYLINE " + l + "\n" for l in why)


def execs(path):
    rows = []
    for line in open(path, errors="replace"):
        m = re.match(r"(\d+)\s+([0-9.]+)\s+execve\(\"([^\"]*)\", \[(.*?)\], 0x[0-9a-f]+ /\* \d+ vars \*/\) = 0", line)
        if not m:
            continue
        argv = re.findall(r'"((?:[^"\\]|\\.)*)"', m.group(4))
        base = os.path.basename(m.group(3))
        if base in ("compile", "link", "vet", "asm", "cgo", "cover", "test2json", "go", "gcc", "buildid") or base.endswith(".test"):
            rows.append((float(m.group(2)), base, argv[1:]))
    return rows


def show(row, t0):
    t, base, argv = row
    if base == "compile" or base == "vet":
        key = next((argv[i + 1] for i, a in enumerate(argv) if a in ("-p", "-V=full") and i + 1 < len(argv)), " ".join(argv[:2]))
        detail = " ".join(a for a in argv if a in ("-p",)) + " " + key + f" nfiles={sum(a.endswith('.go') for a in argv)}"
    elif base == "link":
        detail = next((argv[i + 1] for i, a in enumerate(argv) if a == "-o"), "")[-70:]
    elif base == "go":
        detail = " ".join(argv)[:160]
    elif base.endswith(".test"):
        detail = " ".join(argv)[:120]
    else:
        detail = " ".join(argv)[:100]
    return f"  +{t - t0:6.3f} {base} {detail}"


for corpus in ["go-cmp", "x-mod"]:
    for i in (1, 2):
        edit(corpus, i)
        for who in ("go test", "vxtest"):
            run(who, corpus, None)
    edit(corpus, 3)
    for who in ("go test", "vxtest"):
        tf = os.path.join(work, f"{corpus}-{who.replace(' ', '')}.strace")
        stdout = run(who, corpus, tf)
        out += ["", f"### {corpus} {who}", "results:"]
        out += ["  " + l for l in stdout.splitlines() if l.startswith(("ok", "FAIL", "---", "?", "WHYLINE"))]
        rows = execs(tf)
        t0 = rows[0][0] if rows else 0
        out.append(f"execs ({len(rows)}):")
        out += [show(r, t0) for r in rows]
print("\n".join(out))
summary = os.environ.get("GITHUB_STEP_SUMMARY")
if summary:
    with open(summary, "a") as f:
        f.write("```\n" + "\n".join(out) + "\n```\n")
PY
