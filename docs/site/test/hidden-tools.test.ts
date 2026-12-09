import { describe, expect, test } from "bun:test";
import { Glob } from "bun";
import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { buildRace, buildSavings } from "../app/lib/race";
import { shownLine } from "../app/lib/ci-month";
import { ui } from "../app/lib/ui";
import { hiddenTools, isHiddenFile, isToolListed, isToolShown, previewTools } from "../src/visibility";

const content = join(import.meta.dir, "../content/docs");
const folders: Record<string, string> = { vxtest: "guide/test-runner", vxbench: "guide/bench" };
const bench = join(import.meta.dir, "../../benchmarks");

describe("a tool that does not ship yet", () => {
  test("is named only by tools with a docs folder here", () => {
    for (const tool of hiddenTools) expect(folders[tool]).toBeDefined();
  });

  for (const tool of hiddenTools) {
    describe(tool, () => {
      const preview = previewTools.includes(tool);

      if (preview) {
        test("has every docs page built and labelled preview, in both languages", () => {
          const pages = readdirSync(join(content, folders[tool]!)).filter((f) => /\.mdx$/.test(f));
          expect(pages.length).toBeGreaterThan(0);
          for (const page of pages) {
            const text = readFileSync(join(content, folders[tool]!, page), "utf8");
            expect([page, isHiddenFile(text), /^status: preview$/m.test(text)]).toEqual([page, false, true]);
          }
        });

        test("states no speed, ratio or benchmark on its pages, in either language", () => {
          const claim = /\b\d+([.,]\d+)?\s*(x|×|times|vezes)\b|\b(faster|slower|sooner|quicker)\b|mais (rápido|lento|cedo)|\b(less|more) (cpu|time|memory)\b|menos (cpu|tempo|memória)|<ToolBenchmarks|\/docs\/guide\/benchmarks#/i;
          const found: string[] = [];
          for (const page of readdirSync(join(content, folders[tool]!)).filter((f) => /\.mdx$/.test(f))) {
            readFileSync(join(content, folders[tool]!, page), "utf8").split("\n").forEach((line, i) => {
              if (claim.test(line)) found.push(`${page}:${i + 1}`);
            });
          }
          expect(found).toEqual([]);
        });
      } else {
        test("has every docs page out of the build", () => {
          const pages = readdirSync(join(content, folders[tool]!)).filter((f) => /\.mdx$/.test(f) && !/\.pt-br\.mdx$/.test(f));
          expect(pages.length).toBeGreaterThan(0);
          for (const page of pages) expect([page, isHiddenFile(readFileSync(join(content, folders[tool]!, page), "utf8"))]).toEqual([page, true]);
        });
      }

      test(preview ? "is in the Tools menu labelled preview, and out of the tiles and the questions of every language" : "is out of the menus, the tiles and the questions of every language", () => {
        expect(isToolShown(tool)).toBe(false);
        expect(isToolListed(tool)).toBe(preview);
        for (const lang of Object.keys(ui) as (keyof typeof ui)[]) {
          const entry = ui[lang].tools.find((t) => t.id === tool);
          if (preview) expect(entry?.status).toBe("preview");
          else expect(entry).toBeUndefined();
          expect(ui[lang].faq.items.map((i) => `${i.q} ${i.a}`).join(" ")).not.toContain(tool);
          for (const text of [ui[lang].hero.lead, ...ui[lang].hero.lines, ...ui[lang].suite.lines]) expect(text).not.toContain(tool);
        }
      });

      test("has no tab in the race, and a step in the savings only while in preview", () => {
        expect(buildRace(bench, "en", () => true).map((t) => t.tool)).not.toContain(tool);
        const steps = buildSavings(bench, "en", () => true).steps.map((s) => s.tool);
        if (preview) expect(steps).toContain(tool);
        else expect(steps).not.toContain(tool);
      });

      test("has no ranking on the benchmarks page", () => {
        expect(readFileSync(join(content, "guide/benchmarks.mdx"), "utf8")).not.toContain(`tool="${tool}"`);
      });
    });
  }

  test("is named by no page that is built, in either language, but the pages of a tool in preview", () => {
    const named = new RegExp(`\\b(${hiddenTools.join("|")})\\b`, "i");
    const own = previewTools.map((tool) => `${folders[tool]!}/`);
    const found: string[] = [];
    for (const file of new Glob("**/*.mdx").scanSync(content)) {
      const text = readFileSync(join(content, file), "utf8");
      if (isHiddenFile(text) || own.some((dir) => file.startsWith(dir))) continue;
      text.split("\n").forEach((line, i) => {
        if (named.test(line)) found.push(`${file}:${i + 1}`);
      });
    }
    expect(found).toEqual([]);
  });

  test("a tool that ships is shown", () => {
    expect(isToolShown("vxlint")).toBe(true);
    expect(isToolShown("vxfmt")).toBe(true);
  });

  test("leaves no broken sentence where a hidden tool was taken out of the prose", () => {
    const broken = [/\b(and|or|until)\s*[.;)]/, /(^|\s)\(\s*\)/, /,\s*,/, /\b(vxfmt|vxlint) (ship|are measured)\b/, /\b(and|or) (and|or)\b/];
    const found: string[] = [];
    for (const file of new Glob("**/*.mdx").scanSync(content)) {
      if (file.includes("test-runner") || file.includes(".pt-br.")) continue;
      let fenced = false;
      readFileSync(join(content, file), "utf8").split("\n").forEach((line, i) => {
        if (/^\s*```/.test(line)) fenced = !fenced;
        if (fenced || line.startsWith("|")) return;
        const prose = line.replace(/`[^`]*`/g, "CODE");
        for (const rule of broken) if (rule.test(prose)) found.push(`${file}:${i + 1}: ${rule}`);
      });
    }
    expect(found).toEqual([]);
  });
});

describe("a changelog fragment", () => {
  test("loses a hidden tool from its lists in both languages", async () => {
    const { withoutHidden } = await import("../scripts/changes");
    expect(withoutHidden("- Start-up in vxfmt, vxlint, vxtest and vxc.")).toBe("- Start-up in vxfmt, vxlint and vxc.");
    expect(withoutHidden("- Builds `vxc`, `vxlint`, `vxfmt` and `vxtest` without access.")).toBe("- Builds `vxc`, `vxlint` and `vxfmt` without access.");
    expect(withoutHidden("- Compila `vxlint`, `vxfmt` e `vxtest` sem acesso.")).toBe("- Compila `vxlint` e `vxfmt` sem acesso.");
    expect(withoutHidden("- Only vxtest changes.\n- vxlint changes.")).toBe("- vxlint changes.");
  });
});

describe("the CI month data", () => {
  test("shows no hidden tool in a line's text or scenario", () => {
    const month = JSON.parse(readFileSync(join(bench, "src/oss-ci-month.json"), "utf8")) as { lines: Parameters<typeof shownLine>[0][] };
    expect(month.lines.length).toBeGreaterThan(0);
    const text = JSON.stringify(month.lines.map(shownLine));
    for (const tool of hiddenTools) expect(text).not.toContain(tool);
  });
});
