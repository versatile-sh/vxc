import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";

const app = join(import.meta.dir, "../app");
const read = (name: string) => readFileSync(join(app, name), "utf8");

const FAMILY_OF: Record<string, string> = { "--font-sans": "Noto Sans", "--font-serif": "Space Grotesk", "--font-mono": "JetBrains Mono Variable" };
const FOLD = /\.(?:hero[\w-]*|display|lead|install|segmented|command|typed[\w-]*|btn[\w-]*|icon-btn|inline-product|mark[\w-]*|note|site-[\w-]+|tools-[\w-]+|agent-prompt[\w-]*|swap|prompt|actions)(?![\w-])/;
const STYLESHEETS = ["app.css", "frame.css", "shape.css", "hero.css", "rail.css", "savings.css"];

type Face = { family: string; from: number; to: number; file: string };
type Use = { selector: string; family: string; weight: number };

function faces(): Face[] {
  return [...read("fonts.css").matchAll(/@font-face\s*\{([^}]*)\}/g)].flatMap((match) => {
    const body = match[1]!;
    const family = /font-family:\s*'([^']+)'/.exec(body)?.[1];
    const weight = /font-weight:\s*(\d+)(?:\s+(\d+))?/.exec(body);
    const file = /url\('[^']*\/([^/']+\.woff2)'\)/.exec(body)?.[1];
    return family && weight && file ? [{ family, from: Number(weight[1]), to: Number(weight[2] ?? weight[1]), file }] : [];
  });
}

function preloaded(): string[] {
  const root = read("root.tsx");
  const files = new Map([...root.matchAll(/import (\w+) from '[^']*\/([^/']+\.woff2)\?url'/g)].map((match) => [match[1]!, match[2]!]));
  const listed = /\.\.\.\[([^\]]*)\]\.map\(/.exec(root)?.[1] ?? "";
  return listed.split(",").map((name) => files.get(name.trim())).filter((file): file is string => Boolean(file));
}

function foldUses(): Use[] {
  return STYLESHEETS.flatMap((name) =>
    [...read(name).matchAll(/(?:^|[}\n])\s*([^{}@\n][^{}]*)\{([^{}]*)\}/g)].flatMap((rule) => {
      const selector = rule[1]!.trim().replace(/\s+/g, " ");
      const weight = /font-weight:\s*(\d+|bold)\s*;/.exec(rule[2]!)?.[1];
      if (!weight || !FOLD.test(selector)) return [];
      const family = FAMILY_OF[/font-family:\s*var\((--font-[a-z]+)\)/.exec(rule[2]!)?.[1] ?? "--font-sans"]!;
      return [{ selector, family, weight: weight === "bold" ? 700 : Number(weight) }];
    }),
  );
}

const faceFor = (family: string, weight: number) => faces().find((face) => face.family === family && weight >= face.from && weight <= face.to);

describe("the fonts the first screen draws", () => {
  const uses = foldUses();
  const files = preloaded();

  test("are found in the stylesheets: the guard reads the rules it is meant to read", () => {
    const seen = new Set(uses.map((use) => `${use.family}:${use.weight}`));
    for (const expected of ["Space Grotesk:700", "Noto Sans:600"]) expect(seen.has(expected)).toBe(true);
    expect(uses.some((use) => use.selector.includes(".inline-product b"))).toBe(true);
    expect(uses.some((use) => /(^|[ ,])\.btn(?![\w-])/.test(use.selector))).toBe(true);
  });

  test("have a face to draw them", () => {
    expect(uses.filter((use) => !faceFor(use.family, use.weight)).map((use) => `${use.selector}: ${use.family} ${use.weight}`)).toEqual([]);
  });

  test("are all preloaded, so no swap re-wraps the headline, the lead or the buttons", () => {
    const missing = uses.flatMap((use) => {
      const face = faceFor(use.family, use.weight);
      return face && face.family !== "JetBrains Mono Variable" && !files.includes(face.file) ? [`${use.selector}: ${use.family} ${use.weight} (${face.file})`] : [];
    });
    expect(missing).toEqual([]);
  });

  test("include the body face and the display face whatever the rules say", () => {
    for (const [family, weight] of [["Noto Sans", 400], ["Space Grotesk", 700]] as const) expect(files).toContain(faceFor(family, weight)!.file);
  });

  test("leave out the monospace face only because its fallback keeps the same advance width", () => {
    const css = read("fonts.css");
    const fallback = /@font-face\s*\{[^}]*font-family:\s*'JetBrains Mono Fallback'[^}]*\}/.exec(css)?.[0] ?? "";
    expect(fallback).toMatch(/size-adjust:\s*100%/);
    expect(files.some((file) => file.includes("jetbrains"))).toBe(false);
  });

  test("preload only files that a face declares", () => {
    const declared = faces().map((face) => face.file);
    expect(files.filter((file) => !declared.includes(file))).toEqual([]);
    expect(files.length).toBe(new Set(files).size);
  });
});
