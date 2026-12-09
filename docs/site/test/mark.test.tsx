import { describe, expect, test } from "bun:test";
import { renderToStaticMarkup } from "react-dom/server";
import { Gopher } from "../app/components/gopher";
import { markWord } from "../app/components/mark";
import { units } from "../app/lib/headline";
import { findMark, MARK_EXTRA_EM, MARK_PAD_EM, markExtraEm } from "../app/lib/mark";

describe("findMark", () => {
  test("finds the first whole word, never a part of a longer or a hyphenated word", () => {
    expect(findMark("High-performance Go tools.", "Go")).toEqual({ index: 17 });
    expect(findMark("Gopher tools", "Go")).toBeNull();
    expect(findMark("Go-based tools", "Go")).toBeNull();
    expect(findMark("Ferramentas Go rápidas.", "Go")).toEqual({ index: 12 });
    expect(findMark("Ferramentas Go rápidas.")).toBeNull();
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

describe("markWord", () => {
  test("wraps only the word and keeps the rest of the line as it was", () => {
    const html = renderToStaticMarkup(<span>{markWord("High-performance Go tools.", "Go")}</span>);
    expect(html).toContain(`High-performance <span class="mark" style="--mark-pad:${MARK_PAD_EM}em"><span class="mark-text">Go</span></span> tools.`);
  });

  test("returns the line when there is no word or it is not in the line", () => {
    expect(markWord("Lint and format.", undefined)).toBe("Lint and format.");
    expect(markWord("Lint and format.", "Go")).toBe("Lint and format.");
  });

  test("puts the peek inside the mark, before the word, out of the text", () => {
    const html = renderToStaticMarkup(<span>{markWord("High-performance Go tools.", "Go", <Gopher />)}</span>);
    const mark = /<span class="mark"[^>]*>(.*?)<\/span><\/span> tools\./s.exec(html)?.[1] ?? "";
    expect(mark.startsWith('<span class="peek"')).toBe(true);
    expect(mark.indexOf('class="peek"')).toBeLessThan(mark.indexOf('class="mark-text"'));
    expect(mark.endsWith('<span class="mark-text">Go')).toBe(true);
    expect(html).toContain('aria-hidden="true"');
    expect(html.match(/class="paw"/g)).toHaveLength(2);
  });
});
