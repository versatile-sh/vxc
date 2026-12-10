import { describe, expect, test } from "bun:test";
import { readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";
import { LAYERS, railModel, speedup } from "../app/lib/rail";
import { railCopy, type RailId, type Sample } from "../app/lib/rail-copy";
import type { Strip, StripRow } from "../app/lib/strip";
import { ui } from "../app/lib/ui";
import { isToolListed } from "../src/visibility";

const site = join(import.meta.dir, "..");
const app = join(site, "app");
const docs = join(site, "content/docs");
const read = (path: string) => readFileSync(path, "utf8");
const css = read(join(app, "rail.css"));
const component = read(join(app, "components/rail-tabs.tsx"));
const section = read(join(app, "components/tool-rail.tsx"));
const home = read(join(app, "routes/home.tsx"));
const langs = ["en", "pt-br"] as const;

const row = (tool: string, scenario: StripRow["scenario"], median: number | null): StripRow => ({ tool, scenario, peer: "peer", version: null, href: "/docs/guide/benchmarks", measure: median === null ? null : { median, lo: median / 2, hi: median * 2, repos: 7 } });
const strip = (rows: StripRow[]): Strip => ({ rows, top: 3 });
const listed = (lang: (typeof langs)[number]) => ui[lang].tools.filter((tool) => isToolListed(tool.id));
const model = (lang: (typeof langs)[number], rows: StripRow[]) => railModel({ copy: railCopy[lang], tools: listed(lang), strip: strip(rows), p: lang === "en" ? "" : "/pt-br" });

const norm = (text: string) => text.replace(/`/g, "").replace(/\s+/g, " ").trim();

function rule(text: string, selector: string): string {
  const escaped = selector.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
  return [...text.matchAll(new RegExp(`(?:^|[}\\n])\\s*${escaped}\\s*\\{([^{}]*)\\}`, "g"))].map((match) => match[1]!).join(";");
}

function media(text: string, query: string): string {
  const start = text.indexOf(`@media ${query} {`);
  if (start < 0) return "";
  let depth = 0;
  for (let at = text.indexOf("{", start); at < text.length; at++) {
    if (text[at] === "{") depth++;
    if (text[at] === "}" && --depth === 0) return text.slice(text.indexOf("{", start) + 1, at);
  }
  return "";
}

function keysOf(value: unknown): string[] {
  if (Array.isArray(value)) return [`[${value.length}]`, ...value.flatMap((entry, index) => keysOf(entry).map((key) => `${index}.${key}`))];
  if (value && typeof value === "object") return Object.entries(value).flatMap(([key, entry]) => [key, ...keysOf(entry).map((inner) => `${key}.${inner}`)]);
  return [];
}

describe("the rail model", () => {
  test("lists vxlint, vxfmt, vxtest, then the loader, the parser and the kit, in both languages", () => {
    for (const lang of langs) expect(model(lang, []).items.map((item) => item.id)).toEqual(["vxlint", "vxfmt", "vxtest", "loader", "parser", "kit"]);
  });

  test("labels a tool with a command and a layer with its folder, and marks only the tool in preview", () => {
    const items = model("en", []).items;
    expect(items.map((item) => item.label)).toEqual(["vxlint .", "vxfmt -w .", "vxtest", "kit/load", "parser", "kit"]);
    expect(items.filter((item) => item.preview).map((item) => item.id)).toEqual(["vxtest"]);
  });

  test("links each tool to its guide and each layer to the architecture page, under the language prefix", () => {
    const items = model("pt-br", []).items;
    for (const item of items) expect(item.to.startsWith("/pt-br/docs/")).toBe(true);
    expect(items.find((item) => item.id === "vxlint")!.to).toBe("/pt-br/docs/guide/linter");
    expect(items.filter((item) => LAYERS.some((layer) => layer.id === item.id)).every((item) => item.to.includes("/docs/learn/architecture#"))).toBe(true);
  });

  test("describes a tool with the site's own line and a layer with its own copy", () => {
    for (const lang of langs) {
      const items = model(lang, []).items;
      for (const tool of listed(lang)) expect(items.find((item) => item.id === tool.id)!.what).toBe(tool.what);
      for (const layer of LAYERS) expect(items.find((item) => item.id === layer.id)!.what).toBe(railCopy[lang].layers[layer.id]);
    }
  });

  test("leaves out a listed tool that has no sample, so a new tool is added with its block", () => {
    const tools = [...listed("en"), { id: "vxnew", name: "vxnew", what: "x", href: "/docs/guide/new", status: "available" }];
    expect(railModel({ copy: railCopy.en, tools, strip: strip([]), p: "" }).items.map((item) => item.id)).not.toContain("vxnew");
    expect(listed("en").every((tool) => railCopy.en.samples[tool.id as RailId])).toBe(true);
  });

  test("takes a speedup only from a measured row of the strip, and shows none for a tool whose row is pending", () => {
    const items = model("en", [row("vxlint", "cold", 6.5), row("vxlint", "edit", 4.2), row("vxfmt", "runs", null)]).items;
    expect(items.find((item) => item.id === "vxlint")!.stats.map((stat) => [stat.scenario, stat.median, stat.repos])).toEqual([["cold", 6.5, 7], ["edit", 4.2, 7]]);
    for (const id of ["vxfmt", "vxtest", "loader", "parser", "kit"]) expect(items.find((item) => item.id === id)!.stats).toEqual([]);
    const measured = model("en", [row("vxfmt", "runs", 3.1)]).items.find((item) => item.id === "vxfmt")!;
    expect(measured.stats.map((stat) => stat.median)).toEqual([3.1]);
  });

  test("sizes the panel from the longest sample and the most speedups, and never zero columns", () => {
    const empty = model("en", []);
    expect(empty.lines).toBe(Math.max(...empty.items.map((item) => item.sample.length)));
    expect(empty.rows).toBe(1);
    expect(model("en", [row("vxlint", "cold", 5), row("vxlint", "edit", 4)]).rows).toBe(2);
  });

  test("writes a speedup as the strip does: one decimal below ten, none from ten, the locale's separator", () => {
    expect(speedup("en", 6.54)).toBe("6.5×");
    expect(speedup("en", 12.4)).toBe("12×");
    expect(speedup("pt-br", 6.54)).toBe("6,5×");
  });
});

describe("the rail copy", () => {
  test("has the same keys in English and Portuguese, with every sentence translated", () => {
    expect(keysOf(railCopy["pt-br"])).toEqual(keysOf(railCopy.en));
    for (const key of ["lead", "label"] as const) expect(railCopy["pt-br"][key]).not.toBe(railCopy.en[key]);
    expect(railCopy["pt-br"].lines).not.toEqual(railCopy.en.lines);
    for (const layer of LAYERS) expect(railCopy["pt-br"].layers[layer.id]).not.toBe(railCopy.en.layers[layer.id]);
  });

  test("spells the Portuguese with its accents", () => {
    expect(railCopy["pt-br"].layers.kit).toContain("configuração e saída");
    expect(railCopy["pt-br"].layers.parser).toContain("gramática");
  });

  test("names no tool that is hidden and no mark, which the headlines reserve for five places", () => {
    for (const lang of langs) {
      const copy = railCopy[lang];
      expect([copy.lines.join(" "), copy.lead, copy.label].join(" ")).not.toMatch(/vxtest|vxbench/);
      expect(copy).not.toHaveProperty("mark");
    }
  });
});

describe("the sample blocks", () => {
  const where: Record<RailId, { en: string; "pt-br": string }> = {
    vxlint: { en: "guide/linter/nested-configs.mdx", "pt-br": "guide/linter/nested-configs.pt-br.mdx" },
    vxfmt: { en: "guide/formatter/quickstart.mdx", "pt-br": "guide/formatter/quickstart.pt-br.mdx" },
    vxtest: { en: "guide/test-runner/quickstart.mdx", "pt-br": "guide/test-runner/quickstart.pt-br.mdx" },
    loader: { en: "learn/architecture.mdx", "pt-br": "learn/architecture.pt-br.mdx" },
    parser: { en: "learn/architecture.mdx", "pt-br": "learn/architecture.pt-br.mdx" },
    kit: { en: "learn/architecture.mdx", "pt-br": "learn/architecture.pt-br.mdx" },
  };

  const inDocs = (sample: Sample, text: string) =>
    sample.flatMap((line) => {
      const found =
        line.kind === "row"
          ? text.includes(`${norm(line.name)} ${norm(line.text)}`) || text.includes(`${norm(line.name)} | ${norm(line.text)}`)
          : text.includes(norm(line.text)) || text.includes(norm(`$ ${line.text}`));
      return found ? [] : [line.kind === "row" ? `${line.name}: ${line.text}` : line.text];
    });

  for (const lang of langs) {
    for (const id of Object.keys(where) as RailId[]) {
      test(`of ${id} in ${lang} is copied line by line from its guide page`, () => {
        expect(inDocs(railCopy[lang].samples[id], norm(read(join(docs, where[id][lang]))))).toEqual([]);
      });
    }
  }

  test("is caught when a line is not in the guide", () => {
    const text = norm(read(join(docs, where.vxlint.en)));
    expect(inDocs([{ kind: "out", text: "internal/store/store.go:99:1: invented finding" }], text)).toHaveLength(1);
    expect(inDocs([{ kind: "cmd", text: "vxlint --made-up ." }], text)).toHaveLength(1);
    expect(inDocs([{ kind: "row", name: "kit/port/", text: "Contract: invented" }], norm(read(join(docs, where.kit.en))))).toHaveLength(1);
  });

  test("uses each label of a tool in the guides of that tool, and each layer folder of the repository", () => {
    const folders: Record<string, string> = { vxlint: "guide/linter", vxfmt: "guide/formatter", vxtest: "guide/test-runner" };
    for (const item of model("en", []).items) {
      if (item.id in folders) {
        const pages = readdirSync(join(docs, folders[item.id]!)).filter((name) => /\.mdx$/.test(name) && !/\.pt-br\./.test(name));
        expect(pages.some((name) => read(join(docs, folders[item.id]!, name)).includes(item.label))).toBe(true);
      } else expect(norm(read(join(docs, "learn/architecture.mdx")))).toContain(item.label);
    }
  });

  test("keeps every line short enough that the block scrolls rather than wraps, and leaves out the prompt, which the block draws", () => {
    for (const lang of langs) {
      for (const sample of Object.values(railCopy[lang].samples)) {
        for (const line of sample) expect(line.kind === "row" ? line.name.length + line.text.length : line.text.length).toBeLessThan(96);
        for (const line of sample) if (line.kind === "cmd") expect(line.text.startsWith("$")).toBe(false);
      }
    }
  });
});

describe("the rail styles", () => {
  test("hold no raw colour, no radius and no comment: every colour is a token and the shape file draws every corner", () => {
    expect(css).not.toMatch(/#[0-9a-fA-F]{3,8}\b|rgba?\(|hsla?\(/);
    expect(css).not.toMatch(/radius/);
    expect(css).not.toContain("/*");
  });

  test("slide the one indicator by a transform on a constant height, from a variable the markup sets", () => {
    const indicator = rule(css, ".rail-indicator");
    expect(indicator).toMatch(/height:\s*var\(--rail-item-h\)/);
    expect(indicator).toMatch(/transform:\s*translateY\(calc\(var\(--i\) \* var\(--rail-item-h\)\)\)/);
    expect(indicator).toMatch(/width:\s*var\(--accent-rule\)/);
    expect(indicator).toMatch(/background:\s*var\(--lime-line\)/);
    expect(rule(css, ".rail-tab")).toMatch(/height:\s*var\(--rail-item-h\)/);
  });

  test("animate transform and opacity only, and only when motion is welcome", () => {
    const properties = [...css.matchAll(/transition:\s*([^;]+);/g)].map((match) => match[1]!.trim().split(/\s+/)[0]);
    expect(properties.length).toBeGreaterThan(0);
    for (const property of properties) expect(["transform", "opacity"]).toContain(property);
    expect(css).not.toMatch(/transition-property|transition:\s*all/);
    const welcome = media(css, "(prefers-reduced-motion: no-preference)");
    expect(css.replace(welcome, "").replace(media(css, "(prefers-reduced-motion: reduce)"), "")).not.toMatch(/transition:|animation:/);
    expect(welcome).toMatch(/\.rail-indicator\s*\{[^}]*transition:\s*transform /);
    const keyframes = [...css.matchAll(/@keyframes rail-fill-[ab]\s*\{((?:[^{}]|\{[^}]*\})*)\}/g)].map((match) => match[1]!);
    expect(keyframes).toHaveLength(2);
    for (const body of keyframes) expect([...body.matchAll(/([a-z-]+)\s*:/g)].map((match) => match[1])).toEqual(["transform", "transform"]);
    expect(keyframes[0]).toBe(keyframes[1]!);
  });

  test("fill the segment over six seconds in a linear animation of scaleY, restarted by a parity attribute, only after hydration", () => {
    expect(css).toMatch(/--rail-cycle:\s*6s;/);
    const welcome = media(css, "(prefers-reduced-motion: no-preference)");
    expect(welcome).toMatch(/\.rail-tabs\[data-ready\] \.rail-fill\[data-cycle='a'\]\s*\{\s*animation:\s*rail-fill-a var\(--rail-cycle\) linear forwards;/);
    expect(welcome).toMatch(/\.rail-tabs\[data-ready\] \.rail-fill\[data-cycle='b'\]\s*\{\s*animation:\s*rail-fill-b var\(--rail-cycle\) linear forwards;/);
    expect(rule(css, ".rail-fill")).toMatch(/transform:\s*scaleY\(0\)/);
    expect(css).toMatch(/@keyframes rail-fill-a\s*\{\s*from\s*\{\s*transform:\s*scaleY\(0\);\s*\}\s*to\s*\{\s*transform:\s*scaleY\(1\);/);
  });

  test("pause the fill while the pointer or focus is inside, with a selector strong enough to beat the animation rule", () => {
    const welcome = media(css, "(prefers-reduced-motion: no-preference)");
    const pause = /(\.rail-tabs\[data-ready\]:is\(:hover, :focus-within\) \.rail-fill\[data-cycle\])\s*\{\s*animation-play-state:\s*paused;/.exec(welcome);
    expect(pause).not.toBeNull();
    const weight = (selector: string) => (selector.match(/\.[\w-]+|\[[^\]]+\]|:is\([^)]*\)|:[\w-]+/g) ?? []).length;
    expect(weight(pause![1]!)).toBeGreaterThan(weight(".rail-tabs[data-ready] .rail-fill[data-cycle='a']"));
  });

  test("draw no fill and run no animation under reduced motion, where the segment is plain lime and nothing advances", () => {
    const reduced = media(css, "(prefers-reduced-motion: reduce)");
    expect(reduced).toMatch(/\.rail-fill\s*\{[^}]*animation:\s*none;/);
    expect(reduced).toMatch(/\.rail-fill\s*\{[^}]*display:\s*none;/);
    expect(rule(css, ".rail-indicator")).toMatch(/background:\s*var\(--lime-line\)/);
    expect(css.replace(media(css, "(prefers-reduced-motion: no-preference)"), "")).not.toMatch(/color-mix/);
  });

  test("preview a hovered item without the progress fill, which belongs to the chosen one", () => {
    expect(media(css, "(prefers-reduced-motion: no-preference)")).toMatch(/\.rail-list\[data-preview\] \.rail-fill\s*\{\s*opacity:\s*0;/);
  });

  test("brighten a label with a second layer that fades in, so the label is in the tab once and no colour animates", () => {
    expect(rule(css, ".rail-label::after")).toMatch(/content:\s*attr\(data-label\) \/ '';/);
    expect(rule(css, ".rail-label::after")).toMatch(/opacity:\s*0;/);
    expect(css).toMatch(/\.rail-tab:hover \.rail-label::after,\s*\.rail-tab\[aria-selected='true'\] \.rail-label::after\s*\{\s*opacity:\s*1;/);
    expect(rule(css, ".rail-tab")).toMatch(/color:\s*var\(--color-fd-muted-foreground\)/);
    expect(rule(css, ".rail-tab")).toMatch(/font-family:\s*var\(--font-sans\)/);
    expect(rule(css, ".rail-tab")).toMatch(/font-weight:\s*600/);
    expect(rule(css, ".rail-label::after")).toMatch(/color:\s*var\(--color-fd-foreground\)/);
  });

  test("run the rail down the left in a neutral line colour at the accent thickness", () => {
    expect(rule(css, ".rail-list::before")).toMatch(/width:\s*var\(--accent-rule\)/);
    expect(rule(css, ".rail-list::before")).toMatch(/background:\s*var\(--line-strong\)/);
  });

  test("hand the narrow screens to the segmented control and the wide ones to the rail, with display none so the other leaves the accessibility tree", () => {
    expect(media(css, "(max-width: 767px)")).toMatch(/\.rail-list\s*\{\s*display:\s*none;/);
    expect(media(css, "(min-width: 768px)")).toMatch(/\.rail-seg\s*\{\s*display:\s*none;/);
    expect(css.indexOf("@media (max-width: 767px)")).toBeGreaterThan(css.indexOf(".rail-list {\n  position: relative;"));
  });

  test("keep one height for the terminal block, the benchmark area and the descriptions whatever the item", () => {
    expect(rule(css, ".rail-term")).toMatch(/min-height:\s*calc\(var\(--rail-lines\) \* 1lh \+ 2 \* var\(--rail-pad\) \+ 2 \* var\(--rail-edge\)\)/);
    expect(rule(css, ".rail-term")).toMatch(/white-space:\s*pre/);
    expect(rule(css, ".rail-term")).toMatch(/border:\s*var\(--rail-edge\) solid/);
    expect(rule(css, ".rail-bench")).toMatch(/repeat\(var\(--rail-rows\), minmax\(0, 1fr\)\)/);
    expect(rule(css, ".rail-bench")).toMatch(/min-height:\s*var\(--rail-stat-h\)/);
    expect(css).toMatch(/@container \(max-width: 34rem\)\s*\{\s*\.rail-bench\s*\{[^}]*min-height:\s*calc\(var\(--rail-rows\) \* var\(--rail-stat-h\)/);
    expect(rule(css, ".rail-what")).toMatch(/display:\s*grid/);
    expect(rule(css, ".rail-what > p")).toMatch(/grid-area:\s*1 \/ 1/);
    expect(rule(css, ".rail-what > p")).toMatch(/visibility:\s*hidden/);
    expect(rule(css, ".rail-what > p[data-on]")).toMatch(/visibility:\s*visible/);
  });
});

describe("the rail source", () => {
  test("uses no effect and no timer: the cycle is a CSS animation and the next item is chosen when it ends", () => {
    for (const source of [component, section]) expect(source).not.toMatch(/useEffect|useLayoutEffect|setInterval|setTimeout|requestAnimationFrame/);
    expect(component).toMatch(/onAnimationEnd=\{onAdvance\}/);
    expect(component).toMatch(/event\.target !== event\.currentTarget/);
  });

  test("draws one indicator element and takes the narrow control from the design system", () => {
    expect((component.match(/className="rail-indicator"/g) ?? []).length).toBe(1);
    expect((component.match(/className="rail-fill"/g) ?? []).length).toBe(1);
    expect(component).toContain("import { Segmented } from './segmented'");
    expect(component).toMatch(/<Segmented\b[\s\S]*? mono tabs ids=\{`\$\{base\}-seg`\} panel=\{panel\} \/>/);
  });

  test("keeps the panel one element with no key, and builds the Preview chip with the badge helper", () => {
    expect(component).not.toMatch(/key=\{current|key=\{active/);
    expect(section).toContain("badge('planned')");
    expect(section).not.toMatch(/className="[^"]*\bbadge\b/);
  });

  test("sits right after the hero band of the home page as the tool stack, with the site's usual heading and no mark", () => {
    const hero = home.indexOf('<Band className="hero">');
    const commands = home.indexOf('<Band id="commands" labelledBy="commands-title">');
    const tools = home.indexOf('<Band id="tools" labelledBy="tools-title">');
    expect(hero).toBeGreaterThanOrEqual(0);
    expect(commands).toBeGreaterThan(hero);
    expect(tools).toBeGreaterThan(commands);
    const band = home.slice(commands, tools);
    expect(band).toContain('<div className="band-head suite-head">');
    expect(band).toContain("<Headline lines={stackCopy[lang].lines} />");
    expect(band).toContain("<ToolStack ");
    expect(band).not.toMatch(/mark=|variant: 'accent'/);
    expect(home.slice(hero, commands)).not.toContain("<Band id=");
  });
});
