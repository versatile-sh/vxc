import { describe, expect, test } from "bun:test";
import { readdirSync, readFileSync } from "node:fs";
import { join, relative } from "node:path";

const app = join(import.meta.dir, "../app");
const SHAPE = "shape.css";
const PRIMITIVES = ["components/segmented.tsx", "components/theme-toggle.tsx"];

function walk(dir: string): string[] {
  return readdirSync(dir, { withFileTypes: true }).flatMap((entry) => (entry.isDirectory() ? walk(join(dir, entry.name)) : [join(dir, entry.name)]));
}

const all = walk(app).map((file) => ({ name: relative(app, file), text: readFileSync(file, "utf8") }));
const styles = all.filter((file) => file.name.endsWith(".css"));
const sources = all.filter((file) => /\.tsx?$/.test(file.name));

const RADIUS_PROPERTY = /(?<![\w-])border(?:-(?:top|bottom|start|end)-(?:left|right|start|end))?-radius\s*:\s*([^;}]*)/g;
const RADIUS_UTILITY = /(?<![\w-])(?:rounded(?:-[a-z]{1,2})?-(?:\[[^\]]*\]|none|sm|md|lg|xl|2xl|3xl|full)|borderRadius)(?![\w-])/g;
const RADIUS_VALUE = /^(?:var\(--radius-[a-z-]+\)|0|inherit)(?:\s+(?:var\(--radius-[a-z-]+\)|0|inherit))*$/;
const SKIN_CLASS = /(?<![\w-])(?:button|quiet-button|btn(?:-[a-z]+)?|icon-btn|bubble-word(?:-sent)?|round|keycap|badge(?:-[a-z]+)?)(?![\w(-])/;
const SKIN_SELECTOR = /(?<![\w-])\.(?:button|quiet-button|btn(?:-[a-z]+)?|icon-btn|bubble(?:-[a-z]+)*|round|keycap|badge(?:-[a-z]+)?)(?![\w-])/;

function line(text: string, index: number): number {
  return text.slice(0, index).split("\n").length;
}

function radiusDeclarations(file: { name: string; text: string }): { where: string; value: string }[] {
  return [...file.text.matchAll(RADIUS_PROPERTY)].map((match) => ({ where: `${file.name}:${line(file.text, match.index)}`, value: match[1]!.trim() }));
}

function looseRadii(files: { name: string; text: string }[]): string[] {
  const css = files.filter((file) => file.name.endsWith(".css") && file.name !== SHAPE).flatMap((file) => radiusDeclarations(file).map((hit) => `${hit.where}: border-radius ${hit.value}`));
  const utilities = files.filter((file) => /\.tsx?$/.test(file.name)).flatMap((file) => [...file.text.matchAll(RADIUS_UTILITY)].map((match) => `${file.name}:${line(file.text, match.index)}: ${match[0]}`));
  return [...css, ...utilities];
}

function attributeValue(tag: string, name: string): string {
  const at = tag.indexOf(`${name}=`);
  if (at < 0) return "";
  const start = at + name.length + 1;
  const open = tag[start];
  if (open === '"' || open === "'") return tag.slice(start + 1, tag.indexOf(open, start + 1));
  let depth = 0;
  for (let index = start; index < tag.length; index++) {
    if (tag[index] === "{") depth++;
    if (tag[index] === "}" && --depth === 0) return tag.slice(start, index + 1);
  }
  return tag.slice(start);
}

function interactiveTags(source: string): { tag: string; index: number }[] {
  return [...source.matchAll(/<(?:button|a|Link|NavLink)(?=[\s>])/g)].map((match) => {
    let depth = 0;
    let quote = "";
    let end = match.index + match[0].length;
    for (; end < source.length; end++) {
      const char = source[end]!;
      if (quote) quote = char === quote ? "" : quote;
      else if (depth === 0 && (char === '"' || char === "'")) quote = char;
      else if (char === "{") depth++;
      else if (char === "}") depth--;
      else if (char === ">" && depth === 0) break;
    }
    return { tag: source.slice(match.index, end), index: match.index };
  });
}

function handmadeSkins(files: { name: string; text: string }[]): string[] {
  const markup = files
    .filter((file) => /\.tsx$/.test(file.name) && !PRIMITIVES.includes(file.name))
    .flatMap((file) => interactiveTags(file.text).flatMap(({ tag, index }) => (SKIN_CLASS.test(attributeValue(tag, "className")) ? [`${file.name}:${line(file.text, index)}: ${attributeValue(tag, "className").slice(0, 70)}`] : [])));
  const rules = files
    .filter((file) => file.name.endsWith(".css") && file.name !== SHAPE)
    .flatMap((file) => [...file.text.matchAll(/^([^{}@\n][^{}]*)\{/gm)].filter((match) => SKIN_SELECTOR.test(match[1]!)).map((match) => `${file.name}:${line(file.text, match.index)}: ${match[1]!.trim().slice(0, 70)}`));
  return [...markup, ...rules];
}

describe("the shape family", () => {
  test("only the shape file declares a corner radius, in CSS and in markup", () => {
    expect(looseRadii(all)).toEqual([]);
  });

  test("the shape file draws every radius from a token", () => {
    const shape = styles.find((file) => file.name === SHAPE)!;
    const declarations = radiusDeclarations(shape);
    expect(declarations.length).toBeGreaterThan(0);
    expect(declarations.filter((hit) => !RADIUS_VALUE.test(hit.value)).map((hit) => `${hit.where}: ${hit.value}`)).toEqual([]);
  });

  test("the shape file defines the one family and its tokens", () => {
    const shape = styles.find((file) => file.name === SHAPE)!.text;
    for (const name of ["bubble", "bubble-sent", "bubble-word", "bubble-word-sent", "round", "keycap"]) expect(shape).toMatch(new RegExp(`(?:^|[\\s,])\\.${name}(?![\\w-])`, "m"));
    for (const token of ["--radius-bubble", "--radius-tail", "--radius-word", "--radius-word-tail", "--radius-round", "--radius-key"]) expect(shape).toMatch(new RegExp(`${token}:\\s*[\\d.]+(?:rem|em|px)`));
  });

  test("no button, badge or bubble skin is built by hand outside the helpers and the shape file", () => {
    expect(handmadeSkins(all)).toEqual([]);
  });

  test("the sources the guard reads are not empty", () => {
    expect(sources.length).toBeGreaterThan(30);
    expect(styles.map((file) => file.name)).toContain(SHAPE);
  });
});

describe("the mark", () => {
  const text = (name: string) => all.find((file) => file.name === name)!.text;
  const rule = (css: string, selector: string) => new RegExp(`^${selector.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")}\\s*\\{([^}]*)\\}`, "m").exec(css)?.[1] ?? "";

  test("is drawn only by the headline components, never by body copy or the docs", () => {
    const users = all.filter((file) => /\.tsx?$/.test(file.name) && file.name !== "components/mark.tsx" && /<Mark[\s>]|markWord\(/.test(file.text)).map((file) => file.name);
    expect(users.sort()).toEqual(["components/page-shell.tsx", "routes/home.tsx"]);
  });

  test("marks at most five places in each language", () => {
    expect((text("lib/ui.ts").match(/^\s+mark: '/gm) ?? []).length).toBeLessThanOrEqual(10);
  });

  test("leans the lime block and keeps the text upright, in ink", () => {
    const css = text("app.css");
    expect(rule(css, ".mark::before")).toMatch(/skewX\(-12deg\)/);
    expect(rule(css, ".mark::before")).toMatch(/background:\s*var\(--lime\)/);
    expect(rule(css, ".mark")).not.toMatch(/transform|skew/);
    expect(rule(css, ".mark")).toMatch(/color:\s*var\(--ink\)/);
  });

  test("has square corners and italic text", () => {
    expect(text("shape.css")).not.toMatch(/\.mark/);
    expect(rule(text("app.css"), ".mark")).toMatch(/font-style:\s*italic/);
    expect(rule(text("app.css"), ".mark::before")).not.toMatch(/radius/);
  });

  test("carries the gopher in the one headline that names Go, and nowhere else", () => {
    const users = all.filter((file) => /\.tsx$/.test(file.name) && file.name !== "components/gopher.tsx" && /<Gopher[\s/>]/.test(file.text)).map((file) => file.name);
    expect(users).toEqual(["routes/home.tsx"]);
  });

  test("draws in only when motion is welcome", () => {
    const css = text("app.css");
    const motion = css.slice(css.indexOf("@media (prefers-reduced-motion: no-preference) {\n  .mark"));
    expect(motion).toContain("scale 400ms");
    expect(css.slice(0, css.indexOf(".mark::before"))).not.toMatch(/\.mark\[data-draw/);
  });
});

describe("the product glyphs", () => {
  const glyphs = all.find((file) => file.name === "components/product-glyph.tsx")!.text;

  test("name only Versatile products, never a tool we compare against", () => {
    const ids = [...glyphs.matchAll(/^ {2}(\w+): \w+,$/gm)].map((match) => match[1]);
    expect(ids.sort()).toEqual(["shinsoku", "versatile", "vtc", "vxfmt", "vxlint", "vxtest"]);
  });

  test("keep an icon and its name on one line", () => {
    const css = all.find((file) => file.name === "app.css")!.text;
    expect(new RegExp("^\\.inline-product \\{[^}]*white-space:\\s*nowrap", "m").test(css)).toBe(true);
  });
});

describe("the guard itself", () => {
  const css = (text: string) => [{ name: "app.css", text }];
  const tsx = (text: string) => [{ name: "components/x.tsx", text }];

  test("flags a literal radius in a stylesheet other than the shape file", () => {
    expect(looseRadii(css(".card {\n  border-radius: 12px;\n}"))).toEqual(["app.css:2: border-radius 12px"]);
    expect(looseRadii(css(".card { border-top-left-radius: var(--radius-bubble); }"))).toHaveLength(1);
  });

  test("flags a rounded utility or an inline radius in markup", () => {
    expect(looseRadii(tsx('<div className="rounded-xl" />'))).toHaveLength(1);
    expect(looseRadii(tsx('<div className="rounded-[10px]" />'))).toHaveLength(1);
    expect(looseRadii(tsx("<div style={{ borderRadius: 8 }} />"))).toHaveLength(1);
    expect(looseRadii(tsx('<div className="bubble" />'))).toEqual([]);
  });

  test("tells a token from a literal inside the shape file", () => {
    expect(RADIUS_VALUE.test("var(--radius-bubble) var(--radius-bubble) 0 0")).toBe(true);
    expect(RADIUS_VALUE.test("0 0 var(--radius-bubble) var(--radius-tail)")).toBe(true);
    expect(RADIUS_VALUE.test("inherit")).toBe(true);
    expect(RADIUS_VALUE.test("12px")).toBe(false);
    expect(RADIUS_VALUE.test("var(--radius-bubble) 4px")).toBe(false);
  });

  test("flags a clickable element that carries a skin class, even after an arrow function", () => {
    expect(handmadeSkins(tsx('<a className="button primary" href="/x">go</a>'))).toHaveLength(1);
    expect(handmadeSkins(tsx('<button type="button" onClick={() => go()} className="btn btn-primary">go</button>'))).toHaveLength(1);
    expect(handmadeSkins(tsx('<Link className={`bubble-word ${other}`} to="/x" />'))).toHaveLength(1);
    expect(handmadeSkins(tsx('<a onClick={() => (open = true)} className="round" />'))).toHaveLength(1);
  });

  test("lets a clickable element use the helpers, and a surface use the bubble", () => {
    expect(handmadeSkins(tsx("<Link className={button({ variant: 'quiet' })} to=\"/x\" />"))).toEqual([]);
    expect(handmadeSkins(tsx('<a className="bubble" href="/x" />'))).toEqual([]);
    expect(handmadeSkins(tsx('<span className="badge bubble-word">new</span>'))).toEqual([]);
  });

  test("flags a button or badge rule written outside the shape file", () => {
    expect(handmadeSkins(css(".button.primary {\n  color: red;\n}"))).toHaveLength(1);
    expect(handmadeSkins(css(".race .badge-planned { color: red; }"))).toHaveLength(1);
    expect(handmadeSkins(css(".race-prelim {\n  margin-left: 0.5rem;\n}"))).toEqual([]);
  });
});
