import { $ } from "bun";
import { cpSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

const here = import.meta.dir;
const [mode = "verify", vxlint] = process.argv.slice(2);
const cases: Record<string, Record<string, unknown>> = await Bun.file(join(here, "cases.json")).json();
const issues = { "max-same-issues": 0, "max-issues-per-linter": 0, "uniq-by-line": false };

const lines = (out: string) =>
  [...new Set(out.split("\n").map((l) => l.match(/^([\w.]+\.go):(\d+):\d+: (.*?)(?: \(exhaustive\))?$/)).filter((m) => m).map((m) => `${m![1]}:${m![2]}: ${m![3]}`))].sort();

async function run(settings: Record<string, unknown>, tool: "golangci" | "vxlint") {
  const dir = mkdtempSync(join(tmpdir(), "exhaustive-oracle-"));
  try {
    cpSync(join(here, "../src/exhaustivefx"), dir, { recursive: true });
    writeFileSync(join(dir, "go.mod"), "module exhaustivefx\n\ngo 1.24\n");
    const config = { version: "2", linters: { default: "none", enable: ["exhaustive"], settings: { exhaustive: settings } }, issues };
    writeFileSync(join(dir, ".golangci.yml"), JSON.stringify(config));
    const out =
      tool === "golangci"
        ? await $`cd ${dir} && golangci-lint run --uniq-by-line=false --output.text.path=stdout --output.text.print-issued-lines=false --show-stats=false ./... 2>/dev/null`.nothrow().text()
        : await $`cd ${dir} && ${vxlint} -delegate=false -uniq-by-line=false -cache-dir ${dir}/.cache . 2>/dev/null`.nothrow().text();
    return lines(out);
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
}

if (mode === "golden") {
  const golden: Record<string, string[]> = {};
  for (const [name, settings] of Object.entries(cases)) golden[name] = await run(settings, "golangci");
  await Bun.write(join(here, "golden.json"), JSON.stringify(golden, null, 1) + "\n");
  console.log(`wrote golden.json: ${Object.keys(golden).length} configurations from golangci-lint`);
} else {
  let differ = 0;
  for (const [name, settings] of Object.entries(cases)) {
    const [want, got] = [await run(settings, "golangci"), await run(settings, "vxlint")];
    const same = JSON.stringify(want) === JSON.stringify(got);
    if (!same) differ++;
    console.log(`${same ? "same" : "DIFF"} ${name} (golangci ${want.length}, vxlint ${got.length})`);
  }
  console.log(differ ? `${differ} configurations differ` : "every configuration matches golangci-lint");
  process.exit(differ ? 1 : 0);
}
