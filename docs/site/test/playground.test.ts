import { describe, expect, test } from "bun:test";
import { changed, diffLines } from "../app/components/playground/diff";
import { indexOf } from "../app/components/playground/editor";
import { decode, encode } from "../app/components/playground/share";
import { examples } from "../app/components/playground/examples";
import { copy } from "../app/components/playground/copy";

describe("playground diff", () => {
  test("marks the changed line and folds a long unchanged run", () => {
    const before = Array.from({ length: 20 }, (_, k) => `line ${k}`).join("\n");
    const after = before.replace("line 10", "line ten");
    const rows = diffLines(before, after);
    expect(rows.filter((row) => row.kind === "del").map((row) => row.text)).toEqual(["line 10"]);
    expect(rows.filter((row) => row.kind === "add").map((row) => row.text)).toEqual(["line ten"]);
    expect(rows.filter((row) => row.kind === "gap").length).toBe(2);
    expect(changed(rows)).toBe(2);
  });

  test("identical text has no change", () => {
    expect(changed(diffLines("a\nb", "a\nb"))).toBe(0);
  });
});

describe("playground editor", () => {
  test("indexOf counts runes, not bytes", () => {
    expect(indexOf("ab\ncé x", 2, 4)).toBe(6);
    expect(indexOf("ab\ncd", 9, 1)).toBe(5);
  });
});

describe("playground share", () => {
  test("round-trips the state with non-ASCII text", () => {
    const state = { code: "package é\n", mode: "lint" as const, simplify: true, fumpt: false, imports: true, rules: ["no-init"] };
    expect(decode(encode(state))).toEqual(state);
  });

  test("rejects a damaged fragment", () => {
    expect(decode("#s=!!")).toBeUndefined();
    expect(decode("#s=e30")).toBeUndefined();
    expect(decode("")).toBeUndefined();
  });
});

describe("playground copy", () => {
  test("every example has a name in both languages", () => {
    for (const lang of ["en", "pt-br"] as const) for (const example of examples) expect(copy[lang].exampleNames[example.id]).toBeTruthy();
  });
});
