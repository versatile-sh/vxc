import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";

const app = join(import.meta.dir, "../app");
const read = (name: string) => readFileSync(join(app, name), "utf8");

const css = read("savings.css");
const MOTION = /@media \(prefers-reduced-motion: no-preference\) \{([\s\S]*?)\n\}\n/g;
const motion = [...css.matchAll(MOTION)].map((match) => match[1]!).join("\n");
const still = css.replace(MOTION, "");

type Rule = { selector: string; body: string };

const rules: Rule[] = [...css.matchAll(/(?:^|[}\n])\s*([^{}@\n][^{}]*)\{([^{}]*)\}/g)].map((match) => ({ selector: match[1]!.trim().replace(/\s+/g, " "), body: match[2]! }));

const rule = (selector: string) => {
  const found = rules.filter((r) => r.selector === selector);
  expect(found.length).toBeGreaterThan(0);
  return found.map((r) => r.body).join("\n");
};

const defined = () => {
  const names = new Set<string>();
  for (const name of ["app.css", "shape.css", "frame.css", "hero.css", "savings.css", "rail.css"]) {
    try {
      for (const match of read(name).matchAll(/(--[a-z0-9-]+)\s*:/g)) names.add(match[1]!);
    } catch {
      continue;
    }
  }
  return names;
};

describe("the savings stylesheet", () => {
  test("is loaded by the app stylesheet, and no rule of the calculator is left there", () => {
    const appCss = read("app.css");
    expect(appCss).toContain("@import './savings.css';");
    expect(appCss.replace("@import './savings.css';", "")).not.toMatch(/\.savings/);
    expect(rules.length).toBeGreaterThan(60);
  });

  test("holds no raw colour and no corner radius: colours are tokens and the shape family draws every corner", () => {
    expect(css).not.toMatch(/#[0-9a-fA-F]{3,8}\b|rgba?\(|hsla?\(|oklch\(|color-mix\(/);
    expect(css).not.toMatch(/radius/);
  });

  test("uses only custom properties that a stylesheet or the component defines", () => {
    const known = defined();
    const inline = ["--p", "--share", "--hero-ch"];
    for (const name of inline) known.add(name);
    const used = [...css.matchAll(/var\((--[a-z0-9-]+)/g)].map((match) => match[1]!);
    expect(used.length).toBeGreaterThan(20);
    expect([...new Set(used)].filter((name) => !known.has(name))).toEqual([]);
    expect(read("components/slider-field.tsx")).toContain("'--p'");
    expect(read("components/savings.tsx")).toContain("'--share'");
    expect(read("components/savings.tsx")).toContain("'--hero-ch'");
  });

  test("moves with transform, scale and translate alone, and only when motion is welcome", () => {
    expect(still).not.toMatch(/transition|animation/);
    const properties = [...motion.matchAll(/transition:\s*([^;]+);/g)].flatMap((match) => match[1]!.split(",").map((part) => part.trim().split(/\s+/)[0]!));
    expect(properties.length).toBeGreaterThan(0);
    for (const property of properties) expect(["transform", "scale", "translate", "opacity"]).toContain(property);
  });

  test("lays out by the width of the component, never by the width of the window", () => {
    expect(css).not.toMatch(/@media \((?:min|max)-(?:width|height)/);
    for (const name of ["savings-inputs", "savings-field", "savings-steps"]) expect(css).toMatch(new RegExp(`@container ${name} \\((?:min|max)-width`));
    expect(rule(".savings-layout")).toMatch(/flex-wrap:\s*wrap/);
    expect(rule(".savings-layout > .savings-inputs")).toMatch(/flex:\s*1\.55 1 min\(100%,\s*27rem\)/);
    expect(rule(".savings-layout > .savings-result")).toMatch(/flex:\s*1 1 min\(100%,\s*20rem\)/);
    expect(rule(".savings-steps")).toMatch(/flex:\s*1 1 100%/);
  });

  test("keeps every element that holds a tooltip free of containment and transforms, which would pin its fixed position to them", () => {
    const holders = [".savings", ".savings-layout", ".savings-result", ".savings-tiles", ".savings-tiles > li", ".savings-tiles .tip-host", ".savings-tile"];
    const forbidden = /(?:^|[\s;])(?:container(?:-type|-name)?|contain|transform|filter|backdrop-filter|perspective|will-change|translate|scale|rotate|content-visibility)\s*:/;
    for (const selector of holders) expect({ selector, hit: forbidden.test(rule(selector)) }).toEqual({ selector, hit: false });
    const mixed = rules.filter((r) => /-webkit-/.test(r.selector) && /-moz-/.test(r.selector));
    expect(mixed).toEqual([]);
  });

  test("keeps the numbers in fixed boxes: monospace, tabular, a width reserved in characters for the dollars", () => {
    for (const selector of [".savings-hero-num", ".savings-year", ".savings-tile-value", ".savings-bar-value"]) {
      expect(rule(selector)).toMatch(/font-family:\s*var\(--font-mono\)/);
      expect(rule(selector)).toMatch(/font-variant-numeric:\s*tabular-nums/);
    }
    expect(rule(".savings-hero-num")).toMatch(/min-width:\s*calc\(var\(--hero-ch\) \* 1ch\)/);
    expect(rule(".savings-hero-num")).toMatch(/overflow-wrap:\s*anywhere/);
    expect(rule(".savings-hero-num")).not.toMatch(/white-space:\s*nowrap/);
    expect(rule(".savings-hero-num")).toMatch(/font-size:\s*min\(3\.25rem,\s*calc\(100cqw \/ \(var\(--hero-ch\) \* 0\.6\)\)\)/);
    expect(rule(".savings-hero")).toMatch(/container:\s*savings-hero \/ inline-size/);
  });

  test("gives every target 44 pixels: the slider row, the buttons, the number, the links and the disclosure", () => {
    expect(rule(".savings-slider")).toMatch(/height:\s*2\.75rem/);
    expect(rule(".savings-stepper")).toMatch(/--control:\s*2\.75rem/);
    expect(rule(".savings-slider input::-webkit-slider-thumb")).toMatch(/height:\s*2\.75rem/);
    expect(rule(".savings-slider input::-moz-range-thumb")).toMatch(/height:\s*2\.75rem/);
    expect(rule(".savings-source a, .savings-assumptions a")).toMatch(/min-height:\s*2\.75rem/);
    expect(rule(".acc-out.savings-assumptions summary")).toMatch(/min-height:\s*2\.75rem/);
  });

  test("draws the lime from tokens: a hairline on the result, the slider fill and the after bar", () => {
    expect(rule(".savings-result")).toMatch(/border-top:\s*var\(--accent-rule\) solid var\(--lime-line\)/);
    expect(rule(".savings-fill")).toMatch(/background:\s*var\(--lime-line\)/);
    expect(rule(".savings-fill")).toMatch(/transform:\s*scaleX\(var\(--p\)\)/);
    expect(rule(".savings-thumb")).toMatch(/translate:\s*calc\(var\(--p\) \* \(100cqw - var\(--thumb\)\)\)/);
    expect(rule(".savings-bar[data-side='after'] .savings-bar-fill")).toMatch(/background:\s*var\(--lime-line\)/);
    expect(rule(".savings-bar-fill")).toMatch(/transform:\s*scaleX\(var\(--share\)\)/);
    expect(/(?<![-\w])width:\s*([^;]+);/.exec(rule(".savings-bar-fill"))?.[1]).toBe("100%");
  });

  test("shows a keyboard focus ring on the thumb, the site's ring, only while the keyboard is in use", () => {
    const ring = rule("html:not([data-input='pointer']) .savings-slider:has(input:focus-visible) .savings-thumb");
    expect(ring).toMatch(/outline:\s*2px solid var\(--color-fd-primary\)/);
    expect(rule(".savings-slider input")).toMatch(/touch-action:\s*pan-y/);
  });

  test("hides the native slider's own drawing so the drawn track and thumb are the only ones, and lets the group fall to one column of fields", () => {
    for (const selector of [".savings-slider input::-webkit-slider-runnable-track", ".savings-slider input::-moz-range-track"]) expect(rule(selector)).toMatch(/background:\s*transparent/);
    expect(rule(".savings-slider input")).toMatch(/appearance:\s*none/);
    expect(rule(".savings-row")).toMatch(/grid-template-columns:\s*minmax\(0,\s*1fr\)/);
  });
});
