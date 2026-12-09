import { describe, expect, test } from "bun:test";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { CopyCommand } from "../app/components/copy";
import { DrawnLine } from "../app/components/drawn-line";
import { noOrphan, sentences, units } from "../app/lib/headline";
import { HEADLINE_FIT } from "../app/lib/headline-fit";
import { ui } from "../app/lib/ui";

const LAYOUT = { gutter: 20, gutterMd: 32, md: 768, outer: 16, rail: 1, frame: 1280, copyMax: 960, floor: 36, cap: 84 };
const SPLIT = { from: 1100, gap: 48, share: 1.2 / 2.2 };
const WIDTHS = [320, 375, 768, 1024, 1099, 1100, 1280, 1440, 1920];

function copyWidth(viewport: number): number {
  const wide = viewport >= LAYOUT.md;
  const frame = wide ? Math.min(viewport - 2 * LAYOUT.outer, LAYOUT.frame) : viewport;
  const inner = frame - 2 * LAYOUT.rail - 2 * (wide ? LAYOUT.gutterMd : LAYOUT.gutter);
  if (viewport >= SPLIT.from) return Math.min((inner - SPLIT.gap) * SPLIT.share, LAYOUT.copyMax);
  return Math.min(inner, LAYOUT.copyMax);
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

  test("holds the outline of each answer sentence, in order", () => {
    for (const lang of Object.keys(ui) as (keyof typeof ui)[]) {
      const texts: string[] = HEADLINE_FIT[lang].answer.map((outline) => outline.text);
      expect(texts).toEqual(sentences(ui[lang].hero.lines[1]));
      for (const outline of HEADLINE_FIT[lang].answer) {
        const letters: number = outline.letters.length;
        expect(letters).toBe(outline.text.replace(/\s/g, "").length);
      }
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

describe("DrawnLine", () => {
  const outline = HEADLINE_FIT.en.answer[1];

  test("gives screen readers the sentence and draws one group per letter", () => {
    const html = renderToStaticMarkup(createElement(DrawnLine, { outline }));
    expect(html).toContain(`<span class="sr-only">${outline.text}</span>`);
    expect(html.match(/class="drawn-ink"/g)?.length).toBe(outline.letters.length);
    expect(html).not.toContain("drawn-cursor");
  });

  test("with cursor, ends in the blinking underscore and widens by it", () => {
    const html = renderToStaticMarkup(createElement(DrawnLine, { outline, start: 17, cursor: true }));
    expect(html).toContain('class="drawn-cursor"');
    expect(html).toContain("--letter:17");
    expect(html).toContain(`width:${(outline.width + 0.5 * outline.unitsPerEm) / outline.unitsPerEm}em`);
  });
});

describe("CopyCommand", () => {
  test("typed, keeps the command readable and types one character at a time", () => {
    const command = "go install vxc.versatile.sh/cmd/vxc@latest";
    const html = renderToStaticMarkup(createElement(CopyCommand, { command, label: "Copy", done: "Copied", typed: true }));
    expect(html).toContain(`<span class="sr-only">${command}</span>`);
    expect(html.match(/class="typed-char"/g)?.length).toBe(command.length);
  });
});

describe("FooterWordmark", () => {
  test("pathBox holds every point of the path, padded", async () => {
    const { pathBox } = await import("../app/components/footer-wordmark");
    expect(pathBox("M0 0L10-20Q5 3 2 1Z", 1)).toEqual({ x: -1, y: -21, width: 12, height: 25 });
  });

  test("shows every glyph whole: its view box holds the wordmark's lowest and highest points", async () => {
    const { FooterWordmark } = await import("../app/components/footer-wordmark");
    const { WORDMARK } = await import("../app/components/logo");
    const html = renderToStaticMarkup(createElement(FooterWordmark));
    const [x, y, width, height] = /viewBox="([^"]+)"/.exec(html)![1]!.split(" ").map(Number) as [number, number, number, number];
    const numbers = WORDMARK.match(/-?\d*\.?\d+/g)!.map(Number);
    const ys = numbers.filter((_, index) => index % 2 === 1);
    const xs = numbers.filter((_, index) => index % 2 === 0);
    expect(y).toBeLessThan(Math.min(...ys));
    expect(y + height).toBeGreaterThan(Math.max(...ys));
    expect(x).toBeLessThan(Math.min(...xs));
    expect(x + width).toBeGreaterThan(Math.max(...xs));
    expect(Math.max(...ys)).toBeGreaterThan(0);
  });
});
