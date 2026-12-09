import { Glob } from "bun";
import { readFileSync } from "node:fs";
import { join } from "node:path";

const root = join(import.meta.dir, "../content/docs/guide");
const ratio = /\b\d[\d.,]*\s?(?:x|×)(?![\w-])/;
const bad: string[] = [];

for (const file of new Glob("index*.mdx").scanSync(root)) {
  readFileSync(join(root, file), "utf8")
    .split("\n")
    .forEach((line, i) => {
      if (ratio.test(line)) bad.push(`${file}:${i + 1}: hard-coded speed ratio, link the benchmarks page instead`);
    });
}

for (const line of bad) console.error(line);
console.log(`guide index claims checked, ${bad.length} hard-coded ratios`);
process.exit(bad.length ? 1 : 0);
