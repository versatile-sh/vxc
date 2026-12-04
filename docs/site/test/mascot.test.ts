import { expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";

const css = readFileSync(join(import.meta.dir, "../app/app.css"), "utf8");
const rule = (selector: string) => new RegExp(`${selector}\\s*\\{([^}]*)\\}`).exec(css)?.[1] ?? "";
const token = (scope: string, name: string) => new RegExp(`--${name}:\\s*([^;]+);`).exec(scope)?.[1]?.trim() ?? "";

const luminance = (hex: string) => {
  const [r, g, b] = [1, 3, 5].map((i) => {
    const c = parseInt(hex.slice(i, i + 2), 16) / 255;
    return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r! + 0.7152 * g! + 0.0722 * b!;
};
const contrast = (a: string, b: string) => {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (hi! + 0.05) / (lo! + 0.05);
};

test("the dark theme gives the mascot a light rim, so the black hat keeps its edge", () => {
  const filter = /filter:\s*([^;]+);/.exec(rule("\\.dark \\.mascot"))?.[1] ?? "";
  expect(filter).toContain("drop-shadow");
  expect(filter).toContain("var(--color-fd-foreground)");
});

test("the rim colour stays at least 3:1 against the dark background", () => {
  const dark = rule("\\.dark");
  const rim = token(dark, "color-fd-foreground");
  const background = token(dark, "color-fd-background");
  expect(rim).toMatch(/^#[0-9a-f]{6}$/i);
  expect(background).toMatch(/^#[0-9a-f]{6}$/i);
  expect(contrast(rim, background)).toBeGreaterThanOrEqual(3);
});
