import { Glob } from "bun";
import { readFileSync } from "node:fs";
import { join } from "node:path";

const root = join(import.meta.dir, "../build/client/assets");
const nodeOnly = /(?<![\w$.])process\.[A-Za-z]/g;
const found: string[] = [];
const emptySource: string[] = [];

for (const file of new Glob("**/*.js").scanSync(root)) {
  const code = readFileSync(join(root, file), "utf8");
  if (/\.toFumadocsSource\(/.test(code)) emptySource.push(file);
  for (const m of code.matchAll(nodeOnly)) {
    if (/typeof process\b/.test(code.slice(Math.max(0, m.index! - 120), m.index!))) continue;
    found.push(`${file}: ${code.slice(Math.max(0, m.index! - 60), m.index! + 40).replace(/\s+/g, " ")}`);
  }
}

for (const f of found) console.error(`node-only global in the browser bundle: ${f}`);
console.log(`client bundle: ${found.length} reference(s) to process`);
for (const f of emptySource) console.error(`docs.toFumadocsSource() is empty in the browser, every docs page would be "not found": ${f}`);
process.exit(found.length || emptySource.length ? 1 : 0);
