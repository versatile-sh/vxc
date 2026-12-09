import { describe, expect, test } from "bun:test";
import { readdirSync, readFileSync } from "node:fs";
import { join, relative } from "node:path";
import { HEADLINE_FIT } from "../app/lib/headline-fit";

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
const RADIUS_ANYWHERE = /(?<![\w-])border(?:-[a-z]+){0,2}-radius(?![\w-])|(?<![\w-])borderRadius(?![\w-])/g;
const RADIUS_TOKEN = /^(?:[^\s:]+:)*!?rounded(?:-(?:[a-z0-9]+|\[[^\]\s]*\]))*$/;
const RADIUS_VALUE = /^(?:var\(--radius-[a-z-]+\)|0|inherit)(?:\s+(?:var\(--radius-[a-z-]+\)|0|inherit))*$/;
const BUTTON_SKIN = /(?<![\w-])(?:button|quiet-button|btn(?:-[a-z]+)?|icon-btn)(?![\w(-])/;
const OTHER_SKIN = /(?<![\w-])(?:bubble-word(?:-sent)?|round|keycap|badge(?:-[a-z]+)?)(?![\w(-])/;
const SKIN_CLASS = new RegExp(`${BUTTON_SKIN.source}|${OTHER_SKIN.source}`);
const SKIN_SELECTOR = /(?<![\w-])\.(?:button|quiet-button|btn(?:-[a-z]+)?|icon-btn|bubble(?:-[a-z]+)*|round|keycap|badge(?:-[a-z]+)?)(?![\w-])/;
const CLASS_TOKEN = /^[a-z0-9:_/[\].!&>*%-]+$/;
const OWN_BUTTON_WORD = /^(?:quiet-button|btn(?:-[a-z]+)?|icon-btn)$/;

type Source = { name: string; text: string };

function line(text: string, index: number): number {
  return text.slice(0, index).split("\n").length;
}

function radiusDeclarations(file: Source): { where: string; value: string }[] {
  return [...file.text.matchAll(RADIUS_PROPERTY)].map((match) => ({ where: `${file.name}:${line(file.text, match.index)}`, value: match[1]!.trim() }));
}

function classStrings(source: string): { tokens: string[]; index: number }[] {
  const flat = source.replace(/\$\{[^}]*\}/g, (hole) => " ".repeat(hole.length));
  return [...flat.matchAll(/(["'`])((?:(?!\1)[^\n])*)\1/g)].flatMap((match) => {
    const tokens = match[2]!.split(/\s+/).filter(Boolean);
    return tokens.length > 0 && tokens.every((token) => CLASS_TOKEN.test(token)) ? [{ tokens, index: match.index }] : [];
  });
}

function looseRadii(files: Source[]): string[] {
  return files.flatMap((file) => {
    if (file.name.endsWith(".css")) {
      const declared = file.name === SHAPE ? [] : radiusDeclarations(file).map((hit) => `${hit.where}: border-radius ${hit.value}`);
      const applied = [...file.text.matchAll(/@apply\s+([^;}]*)/g)].flatMap((match) => match[1]!.split(/\s+/).filter((token) => RADIUS_TOKEN.test(token)).map((token) => `${file.name}:${line(file.text, match.index)}: @apply ${token}`));
      return [...declared, ...applied];
    }
    if (!/\.tsx?$/.test(file.name)) return [];
    const named = [...file.text.matchAll(RADIUS_ANYWHERE)].map((match) => `${file.name}:${line(file.text, match.index)}: ${match[0]}`);
    const utilities = classStrings(file.text).flatMap(({ tokens, index }) => tokens.filter((token) => RADIUS_TOKEN.test(token)).map((token) => `${file.name}:${line(file.text, index)}: ${token}`));
    return [...named, ...utilities];
  });
}

function attributeValue(tag: string, name: string): string {
  const at = tag.search(new RegExp(`\\s${name}=`));
  if (at < 0) return "";
  const start = at + name.length + 2;
  const open = tag[start];
  if (open === '"' || open === "'") return tag.slice(start + 1, tag.indexOf(open, start + 1));
  let depth = 0;
  for (let index = start; index < tag.length; index++) {
    if (tag[index] === "{") depth++;
    if (tag[index] === "}" && --depth === 0) return tag.slice(start, index + 1);
  }
  return tag.slice(start);
}

function openingTags(source: string): { name: string; tag: string; index: number }[] {
  return [...source.matchAll(/<([A-Za-z][\w.]*)(?=[\s>/])/g)].map((match) => {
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
    return { name: match[1]!, tag: source.slice(match.index, end), index: match.index };
  });
}

function handmadeSkins(files: Source[]): string[] {
  const markup = files
    .filter((file) => /\.tsx$/.test(file.name) && !PRIMITIVES.includes(file.name))
    .flatMap((file) => {
      const hits = new Map<number, string>();
      for (const { name, tag, index } of openingTags(file.text)) {
        const classes = attributeValue(tag, "className");
        const role = attributeValue(tag, "role");
        const interactive = /^(?:button|a|Link|NavLink)$/.test(name) || /^(?:button|link)$/.test(role) || /\sonClick=/.test(tag);
        if (BUTTON_SKIN.test(classes) || (interactive && OTHER_SKIN.test(classes))) hits.set(line(file.text, index), classes.slice(0, 70));
      }
      for (const { tokens, index } of classStrings(file.text)) {
        if (tokens.some((token) => BUTTON_SKIN.test(token)) && (tokens.length > 1 || OWN_BUTTON_WORD.test(tokens[0]!))) hits.set(line(file.text, index), tokens.join(" ").slice(0, 70));
      }
      return [...hits].map(([at, classes]) => `${file.name}:${at}: ${classes}`);
    });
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

  test("marks exactly five places in each language: the hero, the race, the savings, the close and the sponsor page", () => {
    const copy = text("lib/ui.ts");
    const english = copy.indexOf("const en: Strings = {");
    const portuguese = copy.indexOf("const ptBr: Strings = {");
    expect(english).toBeGreaterThanOrEqual(0);
    expect(portuguese).toBeGreaterThan(english);
    expect((copy.slice(english, portuguese).match(/^\s+mark: '/gm) ?? []).length).toBe(5);
    expect((copy.slice(portuguese, copy.indexOf("export const ui")).match(/^\s+mark: '/gm) ?? []).length).toBe(5);
  });

  test("leans the lime block and the text by the same angle, in ink", () => {
    const css = text("app.css");
    expect(rule(css, ".mark::before")).toMatch(/skewX\(-12deg\)/);
    expect(rule(css, ".mark::before")).toMatch(/background:\s*var\(--lime\)/);
    expect(rule(css, ".mark-text")).toMatch(/transform:\s*skewX\(-12deg\)/);
    expect(rule(css, ".mark")).not.toMatch(/transform|skew/);
    expect(rule(css, ".mark")).toMatch(/color:\s*var\(--ink\)/);
  });

  test("has square corners and an oblique drawn by one transform, never a synthesised italic face", () => {
    const css = text("app.css");
    expect(text("shape.css")).not.toMatch(/\.mark/);
    expect(rule(css, ".mark::before")).not.toMatch(/radius/);
    for (const selector of [".mark", ".mark-text"]) expect(rule(css, selector)).not.toMatch(/font-style:\s*italic/);
  });

  test("gets its padding from the one number the headline fit also reads", () => {
    expect(rule(text("app.css"), ".mark")).toMatch(/padding-inline:\s*var\(--mark-pad\)/);
    expect(text("components/mark.tsx")).toMatch(/--mark-pad.*MARK_PAD_EM/);
    expect(text("lib/mark.ts")).toMatch(/MARK_EXTRA_EM = 2 \* MARK_PAD_EM/);
  });

  test("carries the gopher in the one headline that names Go, and nowhere else", () => {
    const users = all.filter((file) => /\.tsx$/.test(file.name) && file.name !== "components/gopher.tsx" && /<Gopher[\s/>]/.test(file.text)).map((file) => file.name);
    expect(users).toEqual(["routes/home.tsx"]);
  });

  test("shows the gopher only where the first line fits on one line, so it never rises over a wrapped line", () => {
    const css = text("app.css");
    expect(rule(css, ".peek")).toMatch(/display:\s*none/);
    const gate = /@container \(min-width:\s*([\d.]+)rem\) \{\s*\.peek \{\s*display:\s*(?:inline|inline-block);/.exec(css);
    expect(gate).not.toBeNull();
    const floorRem = 2.25;
    const widest = Math.max(...Object.values(HEADLINE_FIT).map((fit) => fit.wide));
    expect(Number(gate![1])).toBeGreaterThanOrEqual(floorRem * widest);
  });

  test("draws the gopher from tokens only, in no colour of its own", () => {
    const css = text("app.css");
    expect(text("components/gopher.tsx")).not.toMatch(/#[0-9a-f]{3,8}\b|rgba?\(|hsla?\(|currentColor/i);
    for (const token of ["--gopher-body", "--gopher-line", "--gopher-eye", "--gopher-snout"]) {
      expect(css).toMatch(new RegExp(`:root \\{[^}]*${token}:\\s*#[0-9a-f]{6};`));
      expect(css).toContain(`var(${token})`);
    }
  });

  test("lets the gopher change no layout: it is positioned out of the flow and clipped at the top edge of the block", () => {
    const css = text("app.css");
    expect(rule(css, ".peek-head")).toMatch(/position:\s*absolute/);
    expect(rule(css, ".peek-head")).toMatch(/overflow:\s*clip/);
    expect(rule(css, ".peek-paws")).toMatch(/position:\s*absolute/);
    expect(rule(css, ".peek-head")).toMatch(/z-index:\s*-2/);
    expect(rule(css, ".mark::before")).toMatch(/z-index:\s*-1/);
    expect(css).not.toMatch(/^\.peek\s*\{[^}]*(?:width|height|margin|padding)\s*:/m);
  });

  test("draws in only when motion is welcome, and moves the gopher with transform and opacity alone", () => {
    const css = text("app.css");
    const motion = css.slice(css.indexOf("@media (prefers-reduced-motion: no-preference) {\n  .paw"));
    expect(motion).toContain("scale 400ms");
    expect(css.slice(0, css.indexOf(".mark::before"))).not.toMatch(/\.mark\[data-draw/);
    expect(css.replace(motion, "")).not.toMatch(/animation:\s*(?:paw-pop|head-rise|gopher-blink)/);
    for (const name of ["paw-pop", "head-rise", "gopher-blink"]) {
      const keyframes = new RegExp(`@keyframes ${name} \\{([\\s\\S]*?)\\n\\}`).exec(css)?.[1] ?? "";
      expect(keyframes).not.toBe("");
      const properties = [...keyframes.matchAll(/([a-z-]+)\s*:/g)].map((match) => match[1]);
      expect(properties.filter((property) => !["opacity", "scale", "translate", "transform"].includes(property!))).toEqual([]);
    }
  });

  test("is never inside an element whose text is a clip for a gradient, which would paint its skewed text again at the line start", () => {
    const clipped = styles.flatMap((file) => [...file.text.matchAll(/(?:^|[}\n])\s*([^{}@\n][^{}]*)\{([^{}]*)\}/g)].filter((match) => /background-clip:\s*text/.test(match[2]!)).map((match) => match[1]!.trim()));
    expect(clipped.length).toBeGreaterThan(0);
    for (const selector of clipped) for (const part of selector.split(",")) expect(part.trim()).toMatch(/\.run$/);
  });

  test("holds the letters and no more: a hair above the capitals and below the baseline, reaching further only for a word that hangs", () => {
    const css = text("app.css");
    const mark = rule(css, ".mark");
    const top = Number(/--mark-top:\s*([\d.]+)em/.exec(mark)![1]);
    const bottom = Number(/--mark-bottom:\s*(-?[\d.]+)em/.exec(mark)![1]);
    const deep = Number(/--mark-bottom:\s*(-?[\d.]+)em/.exec(rule(css, ".mark-deep"))![1]);
    const aboveCapitals = 0.984 - top - 0.7;
    const belowBaseline = 0.292 - bottom;
    expect(aboveCapitals).toBeGreaterThan(0.04);
    expect(aboveCapitals).toBeLessThanOrEqual(0.1);
    expect(belowBaseline).toBeGreaterThan(0.04);
    expect(belowBaseline).toBeLessThanOrEqual(0.1);
    expect(0.292 - deep).toBeGreaterThan(0.214);
    expect(mark).toMatch(/-webkit-text-fill-color:\s*var\(--ink\)/);
  });
});

describe("the lime accents", () => {
  const text = (name: string) => all.find((file) => file.name === name)!.text;
  const rule = (css: string, selector: string) => new RegExp(`^${selector.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")}\\s*\\{([^}]*)\\}`, "m").exec(css)?.[1] ?? "";

  test("come from three tokens, one line colour for each theme, one thumb colour and one thickness", () => {
    const css = text("app.css");
    for (const token of ["--lime-line", "--thumb-fill", "--accent-rule"]) expect(css).toContain(`${token}:`);
    expect(css).toMatch(/\.dark \{\s*--lime-line:\s*var\(--lime\);\s*--thumb-fill:/);
  });

  test("mark the one action of the hero, the active choice, the section label and the cards a reader points at", () => {
    expect((text("routes/home.tsx").match(/variant: 'accent'/g) ?? []).length).toBe(1);
    expect(rule(text("app.css"), ".segmented [data-pill]")).toMatch(/background:\s*var\(--thumb-fill\)/);
    expect(rule(text("app.css"), ".segmented [data-pill][data-on]")).not.toMatch(/box-shadow/);
    const frame = text("frame.css");
    expect(rule(frame, ".family-title::before")).toMatch(/background:\s*var\(--lime-line\)/);
    expect(rule(frame, ".tool-big::after")).toMatch(/background:\s*var\(--lime-line\)/);
    expect(frame).toMatch(/\.family-card:is\(:hover, :focus-visible\) \{[^}]*border-color:\s*var\(--lime-line\)/);
  });

  test("move with transform alone, and only when motion is welcome", () => {
    const frame = text("frame.css");
    expect(rule(frame, ".tool-big::after")).toMatch(/transform:\s*scaleX\(0\)/);
    expect(rule(frame, ".tool-big::after")).not.toMatch(/transition/);
    expect(frame).toMatch(/@media \(prefers-reduced-motion: no-preference\) \{\s*\.tool-big::after \{\s*transition:\s*transform /);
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

  test("flags the bare rounded utility, its sides, its extra sizes and its variants", () => {
    for (const utility of ["rounded", "rounded-t", "rounded-xs", "rounded-4xl", "rounded-s-lg", "md:rounded-lg", "hover:rounded", "!rounded-full", "group-hover:rounded-tl-xl"]) {
      expect(looseRadii(tsx(`<div className="flex ${utility}" />`))).toEqual([`components/x.tsx:1: ${utility}`]);
    }
  });

  test("flags a rounded utility applied from a stylesheet", () => {
    expect(looseRadii(css(".card {\n  @apply rounded-xl px-4;\n}"))).toEqual(["app.css:2: @apply rounded-xl"]);
    expect(looseRadii(css(".card {\n  @apply md:rounded;\n}"))).toHaveLength(1);
    expect(looseRadii([{ name: SHAPE, text: ".bubble {\n  @apply rounded-lg;\n}" }])).toHaveLength(1);
    expect(looseRadii(css(".card {\n  @apply px-4 py-2;\n}"))).toEqual([]);
  });

  test("flags a radius property written as a string or an arbitrary utility in markup", () => {
    expect(looseRadii(tsx("<div style={{ 'border-radius': 8 }} />"))).toHaveLength(1);
    expect(looseRadii(tsx('<div className="[border-radius:8px]" />'))).toHaveLength(1);
    expect(looseRadii(tsx('<div className="[border-top-left-radius:4px] p-2" />'))).toHaveLength(1);
    expect(looseRadii(tsx("const style = { borderStartStartRadius: 4, borderRadius: 2 };"))).toHaveLength(1);
  });

  test("lets prose that merely says rounded through", () => {
    expect(looseRadii(tsx("const billed = 'Billed minutes (each job rounded up)';"))).toEqual([]);
    expect(looseRadii(tsx("const note = 'Prices are rounded to the cent.';"))).toEqual([]);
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

  test("flags a skin class on a role=button element, on a component and on a class held in a variable", () => {
    expect(handmadeSkins(tsx('<div role="button" className="button" tabIndex={0} />'))).toHaveLength(1);
    expect(handmadeSkins(tsx('<div role="button" className="round" tabIndex={0} />'))).toHaveLength(1);
    expect(handmadeSkins(tsx('<span onClick={open} className="keycap" />'))).toHaveLength(1);
    expect(handmadeSkins(tsx('<Card className="btn btn-primary" />'))).toHaveLength(1);
    expect(handmadeSkins(tsx('<Card className="quiet-button" />'))).toHaveLength(1);
    expect(handmadeSkins(tsx("const skin = 'button primary';\nconst view = <a className={skin} href=\"/x\" />;"))).toEqual(["components/x.tsx:1: button primary"]);
    expect(handmadeSkins(tsx("const skin = `btn ${size}`;"))).toHaveLength(1);
    expect(handmadeSkins(tsx("const skin = 'icon-btn';"))).toHaveLength(1);
  });

  test("lets the word button through when it is not a skin", () => {
    expect(handmadeSkins(tsx('<button type="button" className="swap" />'))).toEqual([]);
    expect(handmadeSkins(tsx("const label = 'Copy the button';"))).toEqual([]);
    expect(handmadeSkins(tsx('<div className="button-row" />'))).toEqual([]);
    expect(handmadeSkins(tsx('<span className="badge">new</span>'))).toEqual([]);
    expect(handmadeSkins(tsx("<Card className={button({ variant: 'quiet' })} />"))).toEqual([]);
  });

  test("states its limit: a control skinned with plain utilities and no skin class is not seen", () => {
    expect(handmadeSkins(tsx('<a className="bg-lime px-4 py-2 font-semibold" href="/x" />'))).toEqual([]);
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
