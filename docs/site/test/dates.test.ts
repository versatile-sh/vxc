import { describe, expect, test } from "bun:test";
import { behind, hashOf, renew, wordsOf, type Made } from "../scripts/dates";

const page = (url: string, words: string): Made => ({ url, words, files: [], data: [] });
const dated = (updated: string, made: Made) => ({ [made.url]: { updated, hash: hashOf(made) } });
const before = page("/docs/guide", "Install vxc.");
const after = page("/docs/guide", "Install vxc with one command.");

describe("the words of a page", () => {
  test("leave out the marks of the translation and the ids of the headings, which no reader sees", () => {
    const text = "{/* i18n-section:0123456789ab */}\n\n## Instalar [#install]\n\nRode `a[#b]` agora.";
    expect(wordsOf(text)).toBe("## Instalar\n\nRode `a[#b]` agora.");
  });
});

describe("the day of a page", () => {
  test("stays while the page reads as it did", () => {
    const recorded = dated("2026-11-01", before);
    expect(renew(recorded, [before], () => "2026-12-29")).toEqual(recorded);
    expect(behind(recorded, [before])).toEqual([]);
  });

  test("is the day of its files when the words change, and the check names the page until then", () => {
    const recorded = dated("2026-11-01", before);
    expect(behind(recorded, [after])).toEqual(["/docs/guide"]);
    expect(renew(recorded, [after], () => "2026-12-29")).toEqual(dated("2026-12-29", after));
  });

  test("comes with a new page and goes with a page that is no more", () => {
    const [old, fresh] = [page("/docs/old", "Old."), page("/docs/new", "New.")];
    const recorded = dated("2026-11-01", old);
    expect(behind(recorded, [fresh])).toEqual(["/docs/new", "/docs/old"]);
    expect(renew(recorded, [fresh], () => "2026-12-29")).toEqual(dated("2026-12-29", fresh));
  });
});
