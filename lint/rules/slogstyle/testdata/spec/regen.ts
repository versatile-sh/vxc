import { mkdtempSync, mkdirSync, readdirSync, readFileSync, rmSync, statSync, writeFileSync } from "node:fs";
if (!(await Bun.$`golangci-lint --version`.text()).includes("version 2.15.0 ")) throw new Error("golangci-lint 2.15.0 required");
import { tmpdir } from "node:os";
import { dirname, join, relative } from "node:path";

const root = import.meta.dir;
const only = process.argv.slice(2);
const vxlint = process.env.VXLINT;

function materialise(caseDir: string, into: string) {
  const walk = (d: string) => {
    for (const e of readdirSync(d, { withFileTypes: true })) {
      const p = join(d, e.name);
      if (e.isDirectory()) { walk(p); continue; }
      const rel = relative(caseDir, p);
      if (["NOTE", "expected.txt", "expected.json", "expected.stderr", "exit"].includes(rel)) continue;
      let dest = rel;
      if (rel === "go.mod.txt") dest = "go.mod";
      else if (rel.endsWith(".go.txt")) dest = rel.slice(0, -4);
      const out = join(into, dest);
      mkdirSync(dirname(out), { recursive: true });
      writeFileSync(out, readFileSync(p));
    }
  };
  walk(caseDir);
}

async function run(cmd: string[], cwd: string, cache: string) {
  for (let attempt = 0; ; attempt++) {
    const p = Bun.spawn(cmd, { cwd, stdout: "pipe", stderr: "pipe", env: { ...process.env, NO_COLOR: "1", GOWORK: "off", GOLANGCI_LINT_CACHE: cache } });
    const [o, e] = await Promise.all([new Response(p.stdout).text(), new Response(p.stderr).text()]);
    const code = await p.exited;
    if (attempt < 60 && code === 3 && /parallel golangci-lint is running/.test(e)) {
      await Bun.sleep(2000);
      continue;
    }
    return { out: o, err: e, code };
  }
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

const base = ["run", "--output.text.path", "stdout", "--output.text.print-issued-lines=false", "--show-stats=false", "--path-mode=abs", "./..."];

let cases = readdirSync(root).filter((n) => statSync(join(root, n)).isDirectory()).sort();
if (only.length) cases = cases.filter((c) => only.some((o) => c.startsWith(o)));

const summary: string[] = [];
for (const c of cases) {
  const cdir = join(root, c);
  const tmp = mkdtempSync(join(tmpdir(), `sloglint-${c}-`));
  const cache = mkdtempSync(join(tmpdir(), `sloglint-cache-`));
  try {
    materialise(cdir, tmp);
    const r = await run(["golangci-lint", ...base], tmp, cache);
    writeFileSync(join(cdir, "expected.txt"), norm(r.out, tmp));
    writeFileSync(join(cdir, "exit"), String(r.code) + "\n");
    const errText = norm(r.err, tmp).trim();
    if (errText) writeFileSync(join(cdir, "expected.stderr"), errText + "\n"); else rmSync(join(cdir, "expected.stderr"), { force: true });
    const j = await run(["golangci-lint", "run", "--output.json.path", "stdout", "--output.text.path=", "--show-stats=false", "--path-mode=abs", "./..."], tmp, cache);
    try {
      const issues = (JSON.parse(j.out).Issues ?? []).map((i: any) => ({ linter: i.FromLinter, text: i.Text, file: norm(i.Pos.Filename, tmp), line: i.Pos.Line, column: i.Pos.Column, offset: i.Pos.Offset }));
      writeFileSync(join(cdir, "expected.json"), JSON.stringify(issues, null, 1) + "\n");
    } catch {
      rmSync(join(cdir, "expected.json"), { force: true });
    }
    if (vxlint) {
      const nat = await run([vxlint, "-delegate=false", "-format", "text", "."], tmp, cache);
      const del = await run([vxlint, "-format", "text", "."], tmp, cache);
      const pick = (s: string) => norm(s, tmp).split("\n").filter((l) => /^\S+:\d+/.test(l));
      const gold = pick(r.out).filter((l) => l.endsWith("(sloglint)"));
      const strip = (l: string) => l.replace(/ \(sloglint\)$/, "");
      const same = JSON.stringify(gold.map(strip)) === JSON.stringify(pick(del.out).map(strip));
      summary.push([c, `golden-exit=${r.code}`, `golden-sloglint=${gold.length}`, `native-exit=${nat.code}`, `native-findings=${pick(nat.out).length}`, `delegated-exit=${del.code}`, `delegated-findings=${pick(del.out).length}`, `delegated-same-modulo-suffix=${same}`].join("\t"));
    }
  } finally {
    rmSync(tmp, { recursive: true, force: true });
    rmSync(cache, { recursive: true, force: true });
  }
}
if (vxlint) console.log(summary.join("\n"));
