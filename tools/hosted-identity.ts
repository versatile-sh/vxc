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
  const linter = file.replace(/\.txtar$/, "");
  if (only.length && !only.includes(linter)) continue;
  const parts = readFileSync(join(dir, file), "utf8").split(new RegExp(marker.source, "gm")).slice(1);
  const files: [string, string][] = [];
  for (let i = 0; i < parts.length; i += 2) if (parts[i] !== "expected") files.push([parts[i], parts[i + 1]]);

  const work = mkdtempSync(join(process.env.TMPDIR ?? tmpdir(), "identity-"));
  try {
    for (const [name, body] of files) {
      mkdirSync(dirname(join(work, name)), { recursive: true });
      writeFileSync(join(work, name), body);
    }
    writeFileSync(
      join(work, ".golangci.yml"),
      `version: "2"\nlinters:\n  default: none\n  enable: [${linter}]\n  exclusions:\n    generated: disable\nissues:\n  max-issues-per-linter: 0\n  max-same-issues: 0\n  uniq-by-line: false\n`,
    );
    const p = Bun.spawnSync(["golangci-lint", "run", "--output.json.path=stdout", "--output.text.path=/dev/null", "--show-stats=false", "./..."], {
      cwd: work,
      env: { ...process.env, GOFLAGS: "", GOPROXY: "off", GOTOOLCHAIN: "local", GOWORK: "off", GOLANGCI_LINT_CACHE: join(work, ".cache") },
    });
    if (p.exitCode !== 0 && p.exitCode !== 1) throw new Error(`${linter}: golangci-lint exit ${p.exitCode}: ${p.stderr.toString()}`);
    const issues: any[] = JSON.parse(p.stdout.toString()).Issues ?? [];
    const lines = issues
      .map((i) => `${i.Pos.Filename}:${i.Pos.Line}:${i.Pos.Column}: ${i.Text} (${i.FromLinter})`)
      .sort((a, b) => Buffer.compare(Buffer.from(a), Buffer.from(b)));
    const body = files.map(([n, b]) => `-- ${n} --\n${b}`).join("");
    writeFileSync(join(dir, file), `${body}-- expected --\n${lines.map((l) => l + "\n").join("")}`);
    console.log(`${linter}: ${files.length - 1} files, ${lines.length} findings`);
  } finally {
    rmSync(work, { recursive: true, force: true });
  }
}
