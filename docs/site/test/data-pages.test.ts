import { expect, test } from "bun:test";
import { globSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { loader } from "fumadocs-core/source";
import { parseSync } from "vite";
import { dataPages, docsFiles, sourceFiles } from "../src/data-pages";
import { needsData } from "../src/docs-data";

test("the loader recognizes data components by opening tag prefix", () => {
  for (const tag of ["BenchGrid", "ToolBenchmarks", "UseCases", "Acceptance", "AcceptanceRun"]) {
    expect(needsData(`text\n<${tag} />`)).toBe(true);
  }
  expect(needsData("BenchGrid </UseCases> <Other />")).toBe(false);
  expect(needsData("<AcceptanceRun />", "bench")).toBe(false);
  expect(needsData("<BenchGrid />", "bench")).toBe(true);
});

test("only visible data pages keep their original MDX paths in both languages", () => {
  expect(dataPages(join(import.meta.dir, "../testdata/data-pages"))).toEqual([
    "guide/results.mdx", "guide/results.pt-br.mdx", "guide/table.md",
  ]);
});

test("the files sent to the browser resolve every visible page in both languages", () => {
  const root = join(import.meta.dir, "..");
  const source = loader({ source: { files: sourceFiles(root) as never }, baseUrl: "/docs", i18n: { languages: ["en", "pt-br"], defaultLanguage: "en" } });
  const paths = ["en", "pt-br"].flatMap((lang) => source.getPages(lang).map((page) => page.path));
  expect([...docsFiles(root)].map((f) => f.path).filter((path) => !paths.includes(path))).toEqual([]);
  expect(source.getPage(["guide"], "en")?.data.title).toBe("What is vxc?");
});

function checkConsumer(code: string, mdx: string) {
  const contexts = [...code.matchAll(/\buse(?:Context)?\s*\(\s*(Bench|Grid|Acceptance)Context\s*\)/g)];
  if (!contexts.length) return false;
  const component = /\b(?:function|const)\s+(\w+)/.exec(code)?.[1];
  if (!component) throw new Error("unnamed data consumer");
  const bindings = new Set([component]);
  for (const [, wrapper, inner] of mdx.matchAll(/const\s+(\w+)\s*=\s*Guarded\(\s*(\w+)\s*\)/g)) {
    if (inner === component) bindings.add(wrapper!);
  }
  const tags = [];
  const registration = /return\s*\{([^}]*)\}/.exec(mdx)?.[1] ?? "";
  for (const [, tag, value] of registration.matchAll(/(?:^|,)\s*['"]?(\w+)['"]?\s*(?::\s*(\w+))?\s*(?=,|$)/gm)) {
    if (bindings.has(value ?? tag!)) tags.push(tag!);
  }
  if (!tags.length) throw new Error(`${component} has no MDX tag`);
  for (const tag of tags) {
    for (const [, context] of contexts) {
      const kind = context === "Bench" ? "bench" : context === "Grid" ? "grid" : "acceptance";
      const text = `<${tag} />`;
      if (!needsData(text) || !needsData(text, kind)) throw new Error(`${text} needs ${context}Context for ${component}`);
    }
  }
  return true;
}

test("a second alias or context cannot bypass the loader guard", () => {
  const component = "function UseCases() { use(BenchContext); }";
  const mdx = "const GuardedUseCases = Guarded(UseCases); return { UseCases: GuardedUseCases, Examples: GuardedUseCases };";
  expect(() => checkConsumer(component, mdx)).toThrow("<Examples /> needs BenchContext");
  expect(() => checkConsumer("function UseCases() { use(BenchContext); useContext(GridContext); }", "return { UseCases }")).toThrow("<UseCases /> needs GridContext");
});

test("every MDX tag for a consumer requests every context it reads", () => {
  const app = join(import.meta.dir, "../app");
  const mdx = readFileSync(join(app, "components/mdx.tsx"), "utf8");
  let found = 0;
  for (const file of globSync("**/*.{ts,tsx}", { cwd: app })) {
    const text = readFileSync(join(app, file), "utf8");
    if (!/\b(Bench|Grid|Acceptance)Context\b/.test(text)) continue;
    for (const statement of parseSync(file, text).program.body) {
      if (checkConsumer(text.slice(statement.start, statement.end), mdx)) found++;
    }
  }
  expect(found).toBeGreaterThan(0);
});
