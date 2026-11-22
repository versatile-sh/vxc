import { describe, expect, test } from "bun:test";
import { noOrphan, sentences, units } from "../app/lib/headline";
import { HEADLINE_FIT } from "../app/lib/headline-fit";
import { ui } from "../app/lib/ui";

const LAYOUT = { gutter: 20, gutterMd: 32, md: 768, lg: 1024, main: 1280, mascot: 352, gap: 40, floor: 36, cap: 84 };
const WIDTHS = [320, 375, 768, 1024, 1280, 1440, 1920];

function copyWidth(viewport: number): number {
  if (viewport < LAYOUT.md) return viewport - 2 * LAYOUT.gutter;
  if (viewport < LAYOUT.lg) return viewport - 2 * LAYOUT.gutterMd;
  return Math.min(viewport, LAYOUT.main) - 2 * LAYOUT.gutterMd - LAYOUT.mascot - LAYOUT.gap;
}

function fontSize(copy: number, fit: { wide: number; narrow: number }): number {
  return Math.min(copy / fit.narrow, Math.max(LAYOUT.floor, copy / fit.wide), LAYOUT.cap);
}

describe("noOrphan", () => {
  test("joins the last two words with a no-break space", () => {
    expect(noOrphan("Lint before you commit.")).toBe("Lint before you commit.");
    expect(noOrphan("Questions,")).toBe("Questions,");
  });
});

describe("sentences", () => {
  test("splits a line after each full stop", () => {
    expect(sentences("Lint, format, test. Same output.")).toEqual(["Lint, format, test.", "Same output."]);
    expect(sentences("Parse once.")).toEqual(["Parse once."]);
  });
});

describe("units", () => {
  test("keeps the last two words together", () => {
    expect(units("High-performance Go tools.")).toEqual(["High-performance", "Go tools."]);
  });
});

describe("HEADLINE_FIT", () => {
  test("was generated from the hero lines of every language", () => {
    for (const lang of Object.keys(ui) as (keyof typeof ui)[]) {
      const lines: string[] = [...HEADLINE_FIT[lang].lines];
      expect(lines).toEqual([...ui[lang].hero.lines]);
    }
  });

  for (const lang of Object.keys(HEADLINE_FIT) as (keyof typeof HEADLINE_FIT)[]) {
    describe(`computed for ${lang} at ${WIDTHS.join(", ")} px (not viewed)`, () => {
      const fit = HEADLINE_FIT[lang];
      for (const viewport of WIDTHS) {
        const copy = copyWidth(viewport);
        const size = fontSize(copy, fit);
        test(`at ${viewport} px no unbreakable piece is wider than the column`, () => {
          expect(fit.narrow * size).toBeLessThanOrEqual(copy);
        });
        if (viewport >= LAYOUT.md) {
          test(`at ${viewport} px the first line fits on one line`, () => {
            expect(fit.wide * size).toBeLessThanOrEqual(copy);
          });
        }
      }
    });
  }
});
