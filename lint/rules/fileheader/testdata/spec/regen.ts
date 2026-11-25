if (!(await Bun.$`golangci-lint --version`.text()).includes("version 2.15.0 ")) throw new Error("golangci-lint 2.15.0 required");
import { existsSync, mkdtempSync, mkdirSync, readdirSync, readFileSync, rmSync, statSync, utimesSync, writeFileSync } from "node:fs";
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
      if (["NOTE", "mtime", "year", "expected.txt", "expected.json", "expected.stderr", "exit"].includes(rel)) continue;
      let dest = rel;
      if (rel === "go.mod.txt") dest = "go.mod";
      else if (rel.endsWith(".go.txt")) dest = rel.slice(0, -4);
      const out = join(into, dest);
      mkdirSync(dirname(out), { recursive: true });
      writeFileSync(out, expand(readFileSync(p, "latin1")), "latin1");
    }
  };
  walk(caseDir);
  const mt = join(caseDir, "mtime");
  if (existsSync(mt)) {
    for (const l of readFileSync(mt, "utf8").split("\n").filter(Boolean)) {
      const [file, day] = l.split(" ");
      const t = new Date(`${day}T12:00:00Z`);
      utimesSync(join(into, file), t, t);
    }
  }
}

async function run(cmd: string[], cwd: string) {
  for (let attempt = 0; ; attempt++) {
    const p = Bun.spawn(cmd, { cwd, stdout: "pipe", stderr: "pipe", env: { ...process.env, NO_COLOR: "1", GOLANGCI_LINT_CACHE: `${cwd}-cache`, GOCACHE: `${cwd}-cache/go` } });
    const [o, e] = await Promise.all([new Response(p.stdout).text(), new Response(p.stderr).text()]);
    const code = await p.exited;
    if (!e.includes("parallel golangci-lint is running") || attempt >= 60) return { out: o, err: e, code };
    await Bun.sleep(2000);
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

function cutFatal(s: string): string {
  const lines = s.split("\n").filter((l) => !l.startsWith("runtime: sp="));
  const i = lines.findIndex((l) => l.startsWith("fatal error:"));
  return i < 0 ? lines.join("\n") : [...lines.slice(0, i + 1), "<stack trace omitted>"].join("\n");
}

const base = ["run", "--output.text.path", "stdout", "--output.text.print-issued-lines=false", "--show-stats=false", "--path-mode=abs", "./..."];

let cases = readdirSync(root).filter((n) => statSync(join(root, n)).isDirectory()).sort();
if (only.length) cases = cases.filter((c) => only.some((o) => c.startsWith(o)));

const summary: string[] = [];
for (const c of cases) {
  const cdir = join(root, c);
  const yf = join(cdir, "year");
  if (existsSync(yf) && readFileSync(yf, "utf8").trim() !== String(new Date().getFullYear())) {
    console.error(`${c}: golden pinned to ${readFileSync(yf, "utf8").trim()}, the peer reads the clock; refusing to regenerate in ${new Date().getFullYear()} (update the golden and the year file together on purpose)`);
    process.exit(1);
  }
  const tmp = mkdtempSync(join(tmpdir(), `goheader-${c}-`));
  try {
    materialise(cdir, tmp);
    const r = await run(["golangci-lint", ...base], tmp);
    writeFileSync(join(cdir, "expected.txt"), norm(r.out, tmp));
    writeFileSync(join(cdir, "exit"), String(r.code) + "\n");
    const errText = cutFatal(norm(r.err, tmp)).trim();
    if (errText) writeFileSync(join(cdir, "expected.stderr"), errText + "\n"); else rmSync(join(cdir, "expected.stderr"), { force: true });
    const j = await run(["golangci-lint", "run", "--output.json.path", "stdout", "--output.text.path=", "--show-stats=false", "--path-mode=abs", "./..."], tmp);
    try {
      const issues = (JSON.parse(j.out).Issues ?? []).map((i: any) => ({ linter: i.FromLinter, text: i.Text, file: norm(i.Pos.Filename, tmp), line: i.Pos.Line, column: i.Pos.Column, offset: i.Pos.Offset, fixes: (i.SuggestedFixes ?? []).flatMap((f: any) => f.TextEdits.map((e: any) => ({ pos: e.Pos, end: e.End, new: Buffer.from(e.NewText ?? "", "base64").toString("latin1") }))) }));
      writeFileSync(join(cdir, "expected.json"), JSON.stringify(issues, null, 1) + "\n");
    } catch {
      rmSync(join(cdir, "expected.json"), { force: true });
    }
    if (vxlint) {
      const nat = await run([vxlint, "-delegate=false", "-format", "text", "."], tmp);
      const del = await run([vxlint, "-format", "text", "."], tmp);
      const pick = (s: string) => norm(s, tmp).split("\n").filter((l) => /^\S+:\d+/.test(l));
      const gold = pick(r.out).filter((l) => l.endsWith("(goheader)"));
      const strip = (l: string) => l.replace(/ \(goheader\)$/, "");
      const same = JSON.stringify(gold.map(strip)) === JSON.stringify(pick(del.out).map(strip));
      summary.push([c, `golden-exit=${r.code}`, `golden-goheader=${gold.length}`, `native-exit=${nat.code}`, `native-findings=${pick(nat.out).length}`, `delegated-exit=${del.code}`, `delegated-findings=${pick(del.out).length}`, `delegated-same-modulo-suffix=${same}`].join("\t"));
    }
  } finally {
    rmSync(tmp, { recursive: true, force: true });
    rmSync(`${tmp}-cache`, { recursive: true, force: true });
  }
}
if (vxlint) console.log(summary.join("\n"));
