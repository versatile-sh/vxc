import { existsSync, readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";

const root = join(import.meta.dir, "..");
const pkg = JSON.parse(readFileSync(join(root, "package.json"), "utf8")) as { patchedDependencies?: Record<string, string> };
const lock = readFileSync(join(root, "bun.lock"), "utf8");
const declared = pkg.patchedDependencies ?? {};
const problems: string[] = [];

function lockedPatches(): Record<string, string> {
  const block = /"patchedDependencies": \{([^}]*)\}/.exec(lock)?.[1] ?? "";
  return Object.fromEntries([...block.matchAll(/"([^"]+)": "([^"]+)"/g)].map((m) => [m[1]!, m[2]!]));
}

function lockedVersions(name: string): string[] {
  const entries = [...lock.matchAll(/"[^"]*": \["([^"]+)@([^"@]+)"/g)];
  return entries.filter((m) => m[1] === name).map((m) => m[2]!);
}

const locked = lockedPatches();
for (const [key, file] of Object.entries(declared)) {
  const at = key.lastIndexOf("@");
  const name = key.slice(0, at);
  const version = key.slice(at + 1);
  if (!existsSync(join(root, file))) problems.push(`${key}: patch file ${file} does not exist`);
  if (!file.endsWith(`@${version}.patch`)) problems.push(`${key}: patch file ${file} is not named for ${version}`);
  const resolved = lockedVersions(name);
  if (!resolved.includes(version)) problems.push(`${key}: bun.lock resolves ${name} to ${resolved.join(", ") || "nothing"}, so the patch no longer applies; rebuild it with 'bun patch ${name}@<version>'`);
  if (locked[key] !== file) problems.push(`${key}: bun.lock does not record this patch; run 'bun install'`);
}
for (const key of Object.keys(locked)) if (!(key in declared)) problems.push(`${key}: bun.lock records a patch package.json does not declare`);

const named = new Set(Object.values(declared).map((f) => f.replace(/^patches\//, "")));
const dir = join(root, "patches");
if (existsSync(dir)) for (const f of readdirSync(dir)) if (!named.has(f)) problems.push(`patches/${f}: no patchedDependencies entry names it`);

for (const p of problems) console.error(p);
console.log(`${Object.keys(declared).length} patched dependencies checked, ${problems.length} problems`);
process.exit(problems.length ? 1 : 0);
