import { describe, expect, test } from "bun:test";
import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { buildRace, buildSavings } from "../app/lib/race";
import { ui } from "../app/lib/ui";
import { hiddenTools, isHiddenFile, isToolShown } from "../src/visibility";

const content = join(import.meta.dir, "../content/docs");
const folders: Record<string, string> = { vxtest: "guide/test-runner" };
const bench = join(import.meta.dir, "../../benchmarks");

describe("a tool that does not ship yet", () => {
  test("is named only by tools with a docs folder here", () => {
    for (const tool of hiddenTools) expect(folders[tool]).toBeDefined();
  });

  for (const tool of hiddenTools) {
    describe(tool, () => {
      test("has every docs page out of the build", () => {
        const pages = readdirSync(join(content, folders[tool]!)).filter((f) => /\.mdx$/.test(f) && !/\.pt-br\.mdx$/.test(f));
        expect(pages.length).toBeGreaterThan(0);
        for (const page of pages) expect([page, isHiddenFile(readFileSync(join(content, folders[tool]!, page), "utf8"))]).toEqual([page, true]);
      });

      test("is out of the menus, the tiles and the questions of every language", () => {
        for (const lang of Object.keys(ui) as (keyof typeof ui)[]) {
          expect(ui[lang].tools.map((t) => t.id)).not.toContain(tool);
          expect(ui[lang].faq.items.map((i) => `${i.q} ${i.a}`).join(" ")).not.toContain(tool);
          for (const text of [ui[lang].hero.lead, ...ui[lang].hero.lines, ...ui[lang].suite.lines]) expect(text).not.toContain(tool);
        }
      });

      test("has no tab in the race and no step in the savings", () => {
        expect(buildRace(bench, "en", () => true).map((t) => t.tool)).not.toContain(tool);
        expect(buildSavings(bench, "en", () => true).steps.map((s) => s.tool)).not.toContain(tool);
      });

      test("has no ranking on the benchmarks page", () => {
        expect(readFileSync(join(content, "guide/benchmarks.mdx"), "utf8")).not.toContain(`tool="${tool}"`);
      });
    });
  }

  test("a tool that ships is shown", () => {
    expect(isToolShown("vxlint")).toBe(true);
    expect(isToolShown("vxfmt")).toBe(true);
  });
});
