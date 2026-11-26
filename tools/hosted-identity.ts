#!/usr/bin/env bun
import { mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";

const root = new URL("..", import.meta.url).pathname;
const dir = join(root, "lint/app/testdata/identity");
const pin = /^golangci-lint\s*=\s*"([^"]+)"/m.exec(readFileSync(join(root, "kit/peers/peers.toml"), "utf8"))?.[1];
if (!pin) throw new Error("kit/peers/peers.toml has no golangci-lint pin");
const version = Bun.spawnSync(["golangci-lint", "--version"]).stdout.toString();
if (!new RegExp(`version ${pin.replace(/\./g, "\\.")}\\b`).test(version)) {
  console.error(`refusing: ${version.trim() || "no golangci-lint on PATH"}, peers.toml pins golangci-lint ${pin}`);
  process.exit(1);
}

const marker = /^-- (.+) --\n/m;
const only = process.argv.slice(2);
for (const file of readdirSync(dir).filter((f) => f.endsWith(".txtar")).sort()) {
  const name = file.replace(/\.txtar$/, "");
  const linter = name.split(".")[0];
  if (only.length && !only.includes(name) && !only.includes(linter)) continue;
  const parts = readFileSync(join(dir, file), "utf8").split(new RegExp(marker.source, "gm")).slice(1);
  const files: [string, string][] = [];
  for (let i = 0; i < parts.length; i += 2) if (parts[i] !== "expected" && parts[i] !== "exit") files.push([parts[i], parts[i + 1]]);
  const settings = files.find(([n]) => n === "settings")?.[1] ?? "";
  const sources = files.filter(([n]) => n !== "settings");

  const work = mkdtempSync(join(process.env.TMPDIR ?? tmpdir(), "identity-"));
  try {
    for (const [name, body] of sources) {
      mkdirSync(dirname(join(work, name)), { recursive: true });
      writeFileSync(join(work, name), body);
    }
    writeFileSync(
      join(work, ".golangci.yml"),
      `version: "2"\nlinters:\n  default: none\n  enable: [${linter}]\n${settings ? `  settings:\n    ${linter}:\n${settings}` : ""}  exclusions:\n    generated: disable\nissues:\n  max-issues-per-linter: 0\n  max-same-issues: 0\n  uniq-by-line: false\n`,
    );
    const p = Bun.spawnSync(["golangci-lint", "run", "--allow-parallel-runners", "--output.json.path=stdout", "--output.text.path=/dev/null", "--show-stats=false", "./..."], {
      cwd: work,
      env: { ...process.env, GOFLAGS: "", GOPROXY: "off", GOTOOLCHAIN: "local", GOWORK: "off", GOLANGCI_LINT_CACHE: join(work, ".cache") },
    });
    const refused = p.exitCode !== 0 && p.exitCode !== 1;
    if (refused && !settings) throw new Error(`${name}: golangci-lint exit ${p.exitCode}: ${p.stderr.toString()}`);
    const issues: any[] = refused ? [] : (JSON.parse(p.stdout.toString()).Issues ?? []);
    const lines = issues
      .map((i) => `${i.Pos.Filename}:${i.Pos.Line}:${i.Pos.Column ? i.Pos.Column + ":" : ""} ${i.Text} (${i.FromLinter})`)
      .sort((a, b) => Buffer.compare(Buffer.from(a), Buffer.from(b)));
    const body = files.map(([n, b]) => `-- ${n} --\n${b}`).join("");
    const exit = refused ? `-- exit --\n${p.exitCode}\n` : "";
    writeFileSync(join(dir, file), `${body}-- expected --\n${lines.map((l) => l + "\n").join("")}${exit}`);
    console.log(`${name}: ${sources.length - 1} files, ${lines.length} findings, exit ${p.exitCode}`);
  } finally {
    rmSync(work, { recursive: true, force: true });
  }
}
