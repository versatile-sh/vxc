import { describe, expect, test } from "bun:test";
import { renderToStaticMarkup } from "react-dom/server";
import { Gopher } from "../app/components/gopher";
import { markWord } from "../app/components/mark";
import { units } from "../app/lib/headline";
import { findMark, hangsBelow, MARK_EXTRA_EM, MARK_PAD_EM, markExtraEm } from "../app/lib/mark";
import { ui } from "../app/lib/ui";

function marksOf(value: unknown): string[] {
  if (!value || typeof value !== "object") return [];
  return Object.entries(value).flatMap(([key, child]) => (key === "mark" && typeof child === "string" ? [child] : marksOf(child)));
}

describe("findMark", () => {
  test("finds the first whole word, never a part of a longer or a hyphenated word", () => {
    expect(findMark("High-performance Go tools.", "Go")).toEqual({ index: 17 });
    expect(findMark("Gopher tools", "Go")).toBeNull();
    expect(findMark("Go-based tools", "Go")).toBeNull();
    expect(findMark("Ferramentas Go rápidas.", "Go")).toEqual({ index: 12 });
    expect(findMark("Ferramentas Go rápidas.")).toBeNull();
    expect(findMark("Gopher Go", "Go")).toEqual({ index: 7 });
    expect(findMark("a-Go Go.", "Go")).toEqual({ index: 5 });
    expect(findMark("Go", "Go")).toEqual({ index: 0 });
  });
});

describe("markExtraEm", () => {
  test("is the padding on both sides, for the piece that holds the word and for no other", () => {
    expect(MARK_EXTRA_EM).toBe(2 * MARK_PAD_EM);
    expect(markExtraEm("Go tools.", "Go")).toBe(MARK_EXTRA_EM);
    expect(markExtraEm("High-performance", "Go")).toBe(0);
    expect(markExtraEm("Go tools.", undefined)).toBe(0);
  });

  test("lands on exactly one piece of a hero line, so the fit counts the mark once", () => {
    for (const line of ["High-performance Go tools.", "Ferramentas Go rápidas."]) {
      expect(units(line).filter((piece) => markExtraEm(piece, "Go") > 0)).toHaveLength(1);
    }
  });
});

describe("hangsBelow", () => {
  test("is true for the words whose letters reach below the baseline, so their block reaches down with them", () => {
    expect(hangsBelow("open")).toBe(true);
    expect(hangsBelow("fração")).toBe(true);
    expect(hangsBelow("done")).toBe(false);
    expect(hangsBelow("Go")).toBe(false);
  });

  test("answers for every mark of the site as the font does", () => {
    const hanging: Record<string, string[]> = { en: ["open"], "pt-br": ["fração"] };
    for (const lang of ["en", "pt-br"] as const) {
      const marks = marksOf(ui[lang]);
      expect(marks).toHaveLength(5);
      expect(marks.filter(hangsBelow)).toEqual(hanging[lang]!);
    }
  });
});

describe("markWord", () => {
  test("wraps only the word and keeps the text around it in plain runs", () => {
    const html = renderToStaticMarkup(<span>{markWord("High-performance Go tools.", "Go")}</span>);
    expect(html).toContain(`<span class="run">High-performance </span><span class="mark" style="--mark-pad:${MARK_PAD_EM}em"><span class="mark-text">Go</span></span><span class="run"> tools.</span>`);
  });

  test("never puts the mark inside a run, which a stylesheet may paint through a gradient", () => {
    const html = renderToStaticMarkup(<span>{markWord("High-performance Go tools.", "Go", <Gopher />)}</span>);
    for (const run of html.match(/<span class="run">[^<]*<\/span>/g) ?? []) expect(run).not.toContain("mark");
    expect(html.match(/class="run"/g)).toHaveLength(2);
  });

  test("leaves out a run that would be empty", () => {
    const html = renderToStaticMarkup(<span>{markWord("Go tools.", "Go")}</span>);
    expect(html.match(/class="run"/g)).toHaveLength(1);
  });

  test("returns the line when there is no word or it is not in the line", () => {
    expect(markWord("Lint and format.", undefined)).toBe("Lint and format.");
    expect(markWord("Lint and format.", "Go")).toBe("Lint and format.");
  });

  test("puts the peek inside the mark, before the word, out of the text", () => {
    const html = renderToStaticMarkup(<span>{markWord("High-performance Go tools.", "Go", <Gopher />)}</span>);
    const mark = /<span class="mark"[^>]*>(.*?)<\/span><\/span><span class="run"> tools\./s.exec(html)?.[1] ?? "";
    expect(mark.startsWith('<span class="peek"')).toBe(true);
    expect(mark.indexOf('class="peek"')).toBeLessThan(mark.indexOf('class="mark-text"'));
    expect(mark.endsWith('<span class="mark-text">Go')).toBe(true);
    expect(html).toContain('aria-hidden="true"');
    expect(html.match(/class="paw"/g)).toHaveLength(2);
  });

  test("marks a word that hangs below the baseline for the block to reach down", () => {
    expect(renderToStaticMarkup(<span>{markWord("It is open.", "open")}</span>)).toContain('class="mark mark-deep"');
    expect(renderToStaticMarkup(<span>{markWord("It is done.", "done")}</span>)).toContain('class="mark" ');
  });
});
