import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";

const root = join(import.meta.dir, "../../..");
const read = (file: string) => readFileSync(join(root, file), "utf8");
const pages = ["docs/site/content/docs/learn/benchmark-methodology.mdx", "docs/site/content/docs/guide/benchmarks.mdx"];

describe("benchmark scope", () => {
  test("the methodology states the 67 of 100 scope with the reason behind each of the other 33", () => {
    const body = read("docs/benchmarks/methodology.md");
    expect(body).toContain("publishes ratios for 67 of 100 repositories");
    for (const reason of ["(24, including pingcap/tidb)", "of its migration (6)", "(1, v2fly/v2ray-core)", "(1, mudler/LocalAI)", "(1, Tencent/WeKnora)"]) expect(body).toContain(reason);
    expect(body).toContain("is a tie, not a win");
  });

  test("the published pages carry the scope and the noop tie rule", () => {
    for (const page of pages) {
      const body = read(page);
      expect(body).toMatch(/67 of 100|67 of them/);
      expect(body).toMatch(/tie, not a win/);
    }
  });

  test("the Portuguese pages carry them too", () => {
    for (const page of pages) {
      const body = read(page.replace(/\.mdx$/, ".pt-br.mdx"));
      expect(body).toMatch(/67 de 100|67 deles/);
      expect(body).toMatch(/empate, não uma vitória/);
    }
  });
});
