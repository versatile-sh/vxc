import { Glob } from "bun";
import { readFileSync } from "node:fs";
import { join } from "node:path";

const root = join(import.meta.dir, "../build/client");
const internal = /\b(vlint|go-lint)\b/i;
const hits: string[] = [];
let files = 0;
for (const file of new Glob("**/*.{html,md,txt,xml}").scanSync(root)) {
  if (file.startsWith("benchmarks/")) continue;
  files++;
  const text = readFileSync(join(root, file), "utf8");
  const m = internal.exec(text);
  if (m) hits.push(`${file}: "${text.slice(Math.max(0, m.index - 40), m.index + 30).replace(/\s+/g, " ")}"`);
}
for (const h of hits) console.error(h);
console.log(`${files} public files checked, ${hits.length} name an internal linter`);
process.exit(hits.length ? 1 : 0);
