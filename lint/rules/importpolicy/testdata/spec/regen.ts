if (!(await Bun.$`golangci-lint --version`.text()).includes("version 2.15.0 ")) throw new Error("golangci-lint 2.15.0 required");
import { existsSync, mkdtempSync, mkdirSync, readdirSync, readFileSync, rmSync, statSync, symlinkSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, relative } from "node:path";

const root = import.meta.dir;
const only = process.argv.slice(2);
const vxlint = process.env.VXLINT;

function expand(src: string): string {
  return src
    .replace(/\{\{rep (\S+?) (\d+)\}\}/g, (_, s: string, n: string) => s.repeat(Number(n)))
    .replace(/\{\{byte ([0-9a-f]{2})\}\}/g, (_, h: string) => String.fromCharCode(parseInt(h, 16)));
}

function materialise(caseDir: string, into: string) {
  const walk = (d: string) => {
    for (const e of readdirSync(d, { withFileTypes: true })) {
      const p = join(d, e.name);
      if (e.isDirectory()) { walk(p); continue; }
      const rel = relative(caseDir, p);
      if (["NOTE", "expected.txt", "expected.json", "expected.stderr", "exit", "args", "cwd", "GITINIT", "extra-goroot-dirs"].includes(rel)) continue;
      let dest = rel;
      if (rel === "go.mod.txt" || rel.endsWith("/go.mod.txt")) dest = rel.slice(0, -4);
      else if (rel.endsWith(".go.txt")) dest = rel.slice(0, -4);
      const out = join(into, dest);
      mkdirSync(dirname(out), { recursive: true });
      writeFileSync(out, expand(readFileSync(p, "latin1")), "latin1");
    }
  };
  walk(caseDir);
}

let extraEnv: Record<string, string> = {};

function fakeGoroot(into: string, extraDirs: string[]) {
  const real = Bun.spawnSync(["go", "env", "GOROOT"]).stdout.toString().trim();
  const root = join(into, "goroot");
  mkdirSync(join(root, "src"), { recursive: true });
  for (const e of readdirSync(real)) if (e !== "src") symlinkSync(join(real, e), join(root, e));
  for (const e of readdirSync(join(real, "src"), { withFileTypes: true })) {
    const from = join(real, "src", e.name);
    const to = join(root, "src", e.name);
    if (!e.isDirectory()) { symlinkSync(from, to); continue; }
    mkdirSync(to);
    for (const c of readdirSync(from)) symlinkSync(join(from, c), join(to, c));
  }
  for (const d of extraDirs) mkdirSync(join(root, "src", d), { recursive: true });
  return root;
}

async function run(cmd: string[], cwd: string) {
  const cache = mkdtempSync(join(tmpdir(), "glc-cache-"));
  const p = Bun.spawn(cmd, { cwd, stdout: "pipe", stderr: "pipe", env: { ...process.env, NO_COLOR: "1", GOLANGCI_LINT_CACHE: cache, ...extraEnv } });
  const [o, e] = await Promise.all([new Response(p.stdout).text(), new Response(p.stderr).text()]);
  const code = await p.exited;
  rmSync(cache, { recursive: true, force: true });
  return { out: o, err: e, code };
}

function norm(s: string, dir: string): string {
  return s
    .split(dir + "/").join("")
    .split(dir).join("<dir>")
    .split("\n")
    .map((l) => l.replace(/: goroutine \d+ \[running\]:.*$/, ": <stack trace omitted>"))
    .map((l) => l.replace(/\\ngoroutine \d+ \[running\]:.*$/, "\\n<stack trace omitted>"))
    .join("\n");
}

function canonText(s: string): string {
  const lines = s.split("\n");
  const key = (l: string) => (l.match(/^(.+?:\d+(?::\d+)?:) /) ?? [])[1] ?? "";
  const out: string[] = [];
  for (let i = 0; i < lines.length; ) {
    let j = i + 1;
    const k = key(lines[i]);
    while (k && j < lines.length && key(lines[j]) === k) j++;
    out.push(...lines.slice(i, j).sort());
    i = j;
  }
  return out.join("\n");
}

function canonJSON(all: any[]): any[] {
  const same = (a: any, b: any) => a.Pos.Filename === b.Pos.Filename && a.Pos.Line === b.Pos.Line && a.Pos.Column === b.Pos.Column;
  const out: any[] = [];
  for (let i = 0; i < all.length; ) {
    let j = i + 1;
    while (j < all.length && same(all[i], all[j])) j++;
    out.push(...all.slice(i, j).sort((a, b) => (a.Text < b.Text ? -1 : a.Text > b.Text ? 1 : 0)));
    i = j;
  }
  return out;
}

const base = ["run", "--allow-parallel-runners", "--output.text.path", "stdout", "--output.text.print-issued-lines=false", "--show-stats=false", "--path-mode=abs"];

let cases = readdirSync(root).filter((n) => statSync(join(root, n)).isDirectory()).sort();
if (only.length) cases = cases.filter((c) => only.some((o) => c.startsWith(o)));

const summary: string[] = [];
for (const c of cases) {
  const cdir = join(root, c);
  const tmp = mkdtempSync(join(tmpdir(), `depguard-${c}-`));
  try {
    materialise(cdir, tmp);
    extraEnv = {};
    if (existsSync(join(cdir, "GITINIT"))) Bun.spawnSync(["git", "init", "-q"], { cwd: tmp });
    const gr = join(cdir, "extra-goroot-dirs");
    if (existsSync(gr)) {
      const holder = mkdtempSync(join(tmpdir(), "goroot-"));
      extraEnv = { GOROOT: fakeGoroot(holder, readFileSync(gr, "utf8").split("\n").filter(Boolean)) };
    }
    const extra = existsSync(join(cdir, "args")) ? readFileSync(join(cdir, "args"), "utf8").trim().split(/\s+/).filter(Boolean) : [];
    const sub = existsSync(join(cdir, "cwd")) ? readFileSync(join(cdir, "cwd"), "utf8").trim() : "";
    const wd = sub ? join(tmp, sub) : tmp;
    let r = await run(["golangci-lint", ...base, ...extra, "./..."], wd);
    const sig = (x: { out: string; err: string; code: number }) => `${x.code}\n${canonText(norm(x.out, tmp))}\n${norm(x.err, tmp)}`;
    let stable = false;
    for (let attempt = 0; attempt < 5 && !stable; attempt++) {
      const again = await run(["golangci-lint", ...base, ...extra, "./..."], wd);
      stable = sig(again) === sig(r);
      r = again;
    }
    if (!stable) console.error(`UNSTABLE ${c}: the golden changes between runs of the same input`);
    writeFileSync(join(cdir, "expected.txt"), canonText(norm(r.out, tmp)));
    writeFileSync(join(cdir, "exit"), String(r.code) + "\n");
    const errText = norm(r.err, tmp).trim();
    if (errText) writeFileSync(join(cdir, "expected.stderr"), errText + "\n"); else rmSync(join(cdir, "expected.stderr"), { force: true });
    const j = await run(["golangci-lint", "run", "--allow-parallel-runners", "--output.json.path", "stdout", "--output.text.path=", "--show-stats=false", "--path-mode=abs", ...extra, "./..."], wd);
    try {
      const issues = canonJSON(JSON.parse(j.out).Issues ?? []).map((i: any) => ({ linter: i.FromLinter, text: i.Text, file: norm(i.Pos.Filename, tmp), line: i.Pos.Line, column: i.Pos.Column, offset: i.Pos.Offset }));
      writeFileSync(join(cdir, "expected.json"), JSON.stringify(issues, null, 1) + "\n");
    } catch {
      rmSync(join(cdir, "expected.json"), { force: true });
    }
    if (vxlint) {
      const nat = await run([vxlint, "-delegate=false", "-format", "text", "."], wd);
      const del = await run([vxlint, "-format", "text", "."], wd);
      const pick = (s: string) => norm(s, tmp).split("\n").filter((l) => /^\S+:\d+/.test(l));
      const strip = (l: string) => l.replace(/ \(depguard\)$/, "");
      const gold = pick(r.out).filter((l) => l.endsWith("(depguard)")).map(strip);
      const same = (o: string) => JSON.stringify(gold) === JSON.stringify(pick(o).map(strip));
      summary.push([c, `golden-exit=${r.code}`, `golden=${gold.length}`, `native-exit=${nat.code}`, `native=${pick(nat.out).length}`, `native-same=${same(nat.out)}`, `delegated-exit=${del.code}`, `delegated=${pick(del.out).length}`, `delegated-same=${same(del.out)}`].join("\t"));
    }
  } finally {
    rmSync(tmp, { recursive: true, force: true });
  }
}
if (vxlint) console.log(summary.join("\n"));

const specPath = join(root, "..", "..", "SPEC.md");
if (existsSync(specPath) && (!only.length || only[0] === "--index")) {
  const all = readdirSync(root).filter((n) => statSync(join(root, n)).isDirectory()).sort((a, b) => parseInt(a) - parseInt(b));
  const rows = all.map((c) => `| \`${c}\` | ${readFileSync(join(root, c, "exit"), "utf8").trim()} | ${readFileSync(join(root, c, "NOTE"), "utf8").trim().replace(/\|/g, "\\|")} |`);
  const table = ["| Case | Exit | Pins |", "| --- | --- | --- |", ...rows].join("\n");
  const spec = readFileSync(specPath, "utf8");
  const next = spec.replace(/<!-- index:begin -->[\s\S]*<!-- index:end -->/, `<!-- index:begin -->\n${table}\n<!-- index:end -->`);
  writeFileSync(specPath, next);
}
