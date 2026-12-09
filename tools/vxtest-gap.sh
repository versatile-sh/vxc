#!/usr/bin/env bash
set -euo pipefail

corpus=$1
runs=${2:-5}
root=$(git rev-parse --show-toplevel)
work=${RUNNER_TEMP:-$(mktemp -d)}/vxtest-gap
rm -rf "$work"
mkdir -p "$work/corpus"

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
import json, os, re, shutil, statistics, subprocess, sys, time

work, corpus, runs = sys.argv[1], sys.argv[2], int(sys.argv[3])
cwd = os.path.join(work, "corpus", corpus)
vxtest = os.path.join(work, "vxtest")
edit_dir = {"x-mod": "module", "go-cmp": "cmp/internal/flags", "echo": "."}[corpus]
base_cache = os.path.join(work, "gocache")
vx_cache = os.path.join(work, "vxcache")


def sh(cmd, env=None):
    return subprocess.run(cmd, cwd=cwd, capture_output=True, text=True, env=env)


pre = sh(["go", "test", "-short", "-count=1", "./..."])
failing = set(re.findall(r"^(?:FAIL|---\s+FAIL)\s+(\S+)", pre.stdout + pre.stderr, re.M))
listed = sh(["go", "list", "./..."]).stdout.split()
patterns = [p for p in listed if p not in failing]
print(f"{corpus}: {len(listed)} packages, {len(listed) - len(patterns)} excluded as failing: {sorted(failing)}", flush=True)


cgo = sh(["go", "list", "-e", "-deps", "-test", "-f", "{{if or .CgoFiles .EmbedFiles}}{{.ImportPath}}{{end}}", *patterns]).stdout.split()
print(f"{corpus}: closure with cgo or embed: {sorted(set(cgo)) or 'none'}", flush=True)


def argv(side, mode):
    if side == "go test":
        extra = ["-count=1"] if mode == "rerun" else []
        return ["go", "test", "-short", *extra, *patterns]
    flags = ["-no-cache"] if mode == "rerun" else []
    if os.environ.get("VXTEST_BUILD"):
        flags += ["-build", os.environ["VXTEST_BUILD"]]
    return [vxtest, "-cache", vx_cache, "-all", "-no-config", *flags, *patterns, "--", "-short"]


def run(side, mode, cache):
    env = dict(os.environ, GOCACHE=cache)
    cmd = argv(side, mode)
    log = os.path.join(work, "last.log")
    start = time.monotonic()
    with open(log, "w") as out:
        proc = subprocess.Popen(cmd, cwd=cwd, stdout=out, stderr=subprocess.STDOUT, env=env)
        _, status, usage = os.wait4(proc.pid, 0)
    wall = time.monotonic() - start
    code = os.waitstatus_to_exitcode(status)
    if code != 0:
        print(f"{side} {mode} exit {code}: {open(log).read()[-1500:]}", flush=True)
    return {"wall": wall, "cpu": usage.ru_utime + usage.ru_stime, "rss": usage.ru_maxrss / 1024, "code": code}


def edit(n):
    d = os.path.join(cwd, edit_dir)
    src = next(f for f in sorted(os.listdir(d)) if f.endswith(".go") and not f.endswith("_test.go") and f != "zz_gap.go")
    pkg = next(l.split()[1] for l in open(os.path.join(d, src)) if l.startswith("package "))
    with open(os.path.join(d, "zz_gap.go"), "w") as f:
        f.write(f"package {pkg}\n\nvar gapEdit int\n\nfunc init() {{ gapEdit = {n} }}\n")


sides = ["vxtest", "go test"]
rows = []
counter = 0


def scenario(name, prep):
    global counter
    got = {s: [] for s in sides}
    for i in range(runs):
        for side in sides if i % 2 == 0 else sides[::-1]:
            counter += 1
            cache = prep(side, counter)
            got[side].append(run(side, name, cache))
    for side in sides:
        rows.append({"corpus": corpus, "scenario": name, "tool": side, "runs": got[side]})


def cold(side, n):
    shutil.rmtree(vx_cache, ignore_errors=True)
    c = os.path.join(work, f"gocache-cold-{n}")
    shutil.rmtree(c, ignore_errors=True)
    os.makedirs(c)
    return c


def warm_prep(side, n):
    return base_cache


def changed(side, n):
    edit(n)
    return base_cache


def warm_all():
    for side in sides:
        run(side, "warm", base_cache)


scenario("cold", cold)
for d in os.listdir(work):
    if d.startswith("gocache-cold-"):
        shutil.rmtree(os.path.join(work, d), ignore_errors=True)
warm_all()
scenario("warm-hit", warm_prep)
scenario("rerun-all-warm-build", warm_prep)
edit(0)
warm_all()
scenario("changed-warm", changed)

snap_go = os.path.join(work, "snap-gocache")
snap_vx = os.path.join(work, "snap-vxcache")
edit(0)
warm_all()
shutil.rmtree(snap_go, ignore_errors=True)
shutil.rmtree(snap_vx, ignore_errors=True)
shutil.copytree(base_cache, snap_go, symlinks=True)
shutil.copytree(vx_cache, snap_vx, symlinks=True)


def restored(side, n):
    shutil.rmtree(vx_cache, ignore_errors=True)
    shutil.copytree(snap_vx, vx_cache, symlinks=True)
    c = os.path.join(work, f"gocache-restored-{n}")
    shutil.rmtree(c, ignore_errors=True)
    shutil.copytree(snap_go, c, symlinks=True)
    edit(n)
    return c


scenario("ci-restored", restored)

lines = [
    f"### vxtest against go test, {corpus}, n={runs}, packages {len(patterns)}",
    "",
    "| scenario | tool | median wall s | min | max | median CPU s | median peak RSS MB | exit codes |",
    "| --- | --- | --- | --- | --- | --- | --- | --- |",
]
for r in rows:
    w = [x["wall"] for x in r["runs"]]
    lines.append(
        f"| {r['scenario']} | {r['tool']} | {statistics.median(w):.3f} | {min(w):.3f} | {max(w):.3f} | "
        f"{statistics.median(x['cpu'] for x in r['runs']):.2f} | {statistics.median(x['rss'] for x in r['runs']):.0f} | "
        f"{','.join(map(str, sorted({x['code'] for x in r['runs']})))} |"
    )
text = "\n".join(lines) + "\n"
print(text)
print("GAP-JSON " + json.dumps(rows))
summary = os.environ.get("GITHUB_STEP_SUMMARY")
if summary:
    with open(summary, "a") as f:
        f.write(text)
PY
