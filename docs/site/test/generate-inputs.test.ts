import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";

const site = join(import.meta.dir, "..");
const inputs = readFileSync(join(site, "scripts/generate.inputs"), "utf8").split("\n").filter(Boolean).map((line) => new RegExp(line));
const covered = (path: string) => inputs.some((input) => input.test(path));

describe("generate.inputs", () => {
  test("covers every repository file the generator reads, so the drift check runs when one changes", () => {
    const generator = readFileSync(join(site, "scripts/generate.ts"), "utf8");
    const read = [...generator.matchAll(/(?:read\(|join\(repo, |const path = )["`]([^"`]+)["`]|from "\.\/([^"]+)"/g)].map((m) => (m[1] ?? `docs/site/scripts/${m[2]}.ts`).replace(/\$\{[^}]+\}/g, "x"));
    expect(read.length).toBeGreaterThan(10);
    expect(read.filter((path) => !covered(path))).toEqual([]);
  });

  test("covers the generator, its markdown helpers and its demo modules", () => {
    expect(["docs/site/scripts/generate.ts", "docs/site/src/markdown.ts", "docs/site/testdata/shop/go.mod"].filter((path) => !covered(path))).toEqual([]);
  });

  test("leaves the site's own pages and components out", () => {
    expect(["docs/site/app/app.css", "docs/site/content/docs/guide/index.mdx", "fmt/format/format.go"].filter(covered)).toEqual([]);
  });
});
