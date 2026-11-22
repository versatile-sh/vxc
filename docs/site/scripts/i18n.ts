import { Glob } from "bun";
import { join } from "node:path";
import { assemble, pending, protect, readSource, readTranslation, restore } from "../src/i18n";

const ROOT = join(import.meta.dir, "../content/docs");
const TARGET = /\.pt-br\.mdx?$/;
const [command, name, file] = process.argv.slice(2);

async function load(page: string) {
  const sourceFile = (await Bun.file(join(ROOT, `${page}.mdx`)).exists()) ? `${page}.mdx` : `${page}.md`;
  const source = readSource(await Bun.file(join(ROOT, sourceFile)).text());
  const target = join(ROOT, sourceFile.replace(/(\.mdx?)$/, ".pt-br$1"));
  const done = (await Bun.file(target).exists()) ? readTranslation(await Bun.file(target).text()) : null;
  return { source, target, done };
}

async function pages(): Promise<string[]> {
  const all = [...new Glob("**/*.{md,mdx}").scanSync(ROOT)].filter((f) => !TARGET.test(f));
  return all.map((f) => f.replace(/\.mdx?$/, "")).sort();
}

if (command === "status" || command === "check") {
  let behind = 0;
  for (const page of await pages()) {
    const { source, done } = await load(page);
    const todo = pending(source, done ?? new Map());
    const total = source.sections.length + 1;
    if (todo.length) behind++;
    console.log(`${!done ? "missing" : todo.length ? "behind " : "ok     "}  ${page}${todo.length ? `  (${todo.length} of ${total} sections)` : ""}`);
  }
  if (behind) console.log(`\n${behind} page(s) to translate. For each: bun scripts/i18n.ts extract <page>`);
  process.exit(command === "check" && behind ? 1 : 0);
} else if (command === "extract" && name) {
  const { source, done } = await load(name);
  const todo = pending(source, done ?? new Map()).map((s) => ({ hash: s.hash, en: protect(s.text).text, pt: "" }));
  console.log(JSON.stringify({ page: name, sections: todo }, null, 2));
} else if (command === "apply" && name && file) {
  const { source, target, done } = await load(name);
  const merged = new Map(done ?? []);
  const byHash = new Map([source.meta, ...source.sections].map((s) => [s.hash, s]));
  const filled = (await Bun.file(file).json()) as { sections: { hash: string; pt: string }[] };
  for (const { hash, pt } of filled.sections) {
    const original = byHash.get(hash);
    if (!original) throw new Error(`${hash}: the page has no such section any more; run extract again`);
    if (!pt.trim()) throw new Error(`${hash}: empty translation`);
    merged.set(hash, restore(pt.trim(), protect(original.text).kept));
  }
  await Bun.write(target, assemble(source, merged));
  console.log(`wrote ${target}`);
} else {
  console.error("usage: bun scripts/i18n.ts status | check | extract <page> | apply <page> <file>");
  process.exit(2);
}
