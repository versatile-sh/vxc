import { describe, expect, test } from "bun:test";
import { existsSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { StaticRouter } from "react-router";
import { HatTower } from "../app/components/hat-tower";
import { POSE_FRONT_BOX } from "../app/lib/pose";
import { FOUNDATION, HAT, TOOL_DIRS, placeLayer, towerBox, towerLayers } from "../app/lib/tower";
import { ui } from "../app/lib/ui";
import { isToolListed, previewTools } from "../src/visibility";

const repo = join(import.meta.dir, "../../..");
const app = join(import.meta.dir, "../app");
const listed = (lang: keyof typeof ui) => ui[lang].tools.filter((tool) => isToolListed(tool.id));

describe("towerLayers", () => {
  for (const lang of Object.keys(ui) as (keyof typeof ui)[]) {
    test(`in ${lang} stacks the foundation at the bottom and the first tool on top`, () => {
      const layers = towerLayers(listed(lang), "");
      const tools = listed(lang).map((tool) => tool.id);
      expect(layers.map((layer) => layer.id)).toEqual([...FOUNDATION.map((layer) => layer.id), ...[...tools].reverse()]);
      expect(layers.at(-1)!.id).toBe(tools[0]!);
      expect(layers.filter((layer) => layer.top).map((layer) => layer.id)).toEqual([tools[0]!]);
    });
  }

  test("labels each layer with its slash name and links it under the language prefix", () => {
    const layers = towerLayers(listed("pt-br"), "/pt-br");
    for (const layer of layers) {
      expect(layer.label).toBe(`/${layer.id}`);
      expect(layer.to.startsWith("/pt-br/docs/")).toBe(true);
    }
  });

  test("marks only the tools in preview", () => {
    const layers = towerLayers(listed("en"), "");
    expect(layers.filter((layer) => layer.preview).map((layer) => layer.id)).toEqual(previewTools.filter((tool) => isToolListed(tool)));
  });

  test("names only tools the site lists, and only modules that exist in the repository", () => {
    for (const tool of listed("en")) {
      expect(TOOL_DIRS[tool.id]).toBeDefined();
      expect(existsSync(join(repo, TOOL_DIRS[tool.id]!, "go.mod"))).toBe(true);
    }
    for (const layer of FOUNDATION) expect(existsSync(join(repo, layer.dir))).toBe(true);
    expect(existsSync(join(import.meta.dir, "../content/docs/learn/architecture.mdx"))).toBe(true);
  });
});

describe("placeLayer", () => {
  const placed = towerLayers(listed("en"), "").map((layer, index) => placeLayer(layer, index));

  test("rises from the head and narrows layer by layer", () => {
    expect(placed[0]!.y).toBeGreaterThan(POSE_FRONT_BOX.top);
    for (let i = 1; i < placed.length; i++) {
      expect(placed[i]!.y).toBeLessThan(placed[i - 1]!.y);
      expect(placed[i]!.brimRx).toBeLessThan(placed[i - 1]!.brimRx);
    }
    for (const layer of placed) expect(layer.crownRx).toBeLessThan(layer.brimRx);
  });

  test("leaves a rhythm of one crown and one brim edge, so each brim rests on the crown below", () => {
    for (let i = 1; i < placed.length; i++) expect(placed[i - 1]!.y - placed[i]!.y).toBe(HAT.crownH + HAT.edge);
  });

  test("keeps the whole stack inside the box and the box the width of the figure", () => {
    const box = towerBox(placed);
    expect(box.width).toBe(2 * POSE_FRONT_BOX.half);
    expect(box.y + box.height).toBe(POSE_FRONT_BOX.bottom);
    for (const layer of placed) expect(box.y).toBeLessThan(layer.y - layer.crownH);
    for (const layer of placed) expect(Math.abs(layer.shift) + layer.brimRx).toBeLessThan(POSE_FRONT_BOX.half);
  });
});

describe("HatTower", () => {
  const t = ui.en;
  const layers = towerLayers(listed("en"), "");
  const html = renderToStaticMarkup(createElement(StaticRouter, { location: "/" }, createElement(HatTower, { layers, label: t.hero.tower, previewLabel: t.status.preview })));

  test("is one labelled group with a fixed aspect ratio, so nothing moves while the hats drop in", () => {
    expect(html).toContain('role="group"');
    expect(html).toContain(`aria-label="${t.hero.tower}"`);
    expect(html).toMatch(/--tower-ratio:\d+ \/ \d+/);
  });

  test("renders one link per layer to its page, with the label as live text", () => {
    expect(html.match(/class="hat-link"/g)?.length).toBe(layers.length);
    for (const layer of layers) {
      expect(html).toContain(`href="${layer.to}"`);
      expect(html).toContain(`>${layer.label}</text>`);
    }
  });

  test("tags each preview layer once and no other", () => {
    expect(html.match(/class="hat-tag"/g)?.length ?? 0).toBe(layers.filter((layer) => layer.preview).length);
  });

  test("gives the top layer the accent and each preview layer the dim variant", () => {
    expect(html.match(/data-variant="top"/g)?.length).toBe(1);
    expect(html.match(/data-variant="preview"/g)?.length ?? 0).toBe(layers.filter((layer) => layer.preview).length);
  });
});

describe("the tower styles", () => {
  const css = readFileSync(join(app, "tower.css"), "utf8");

  test("drops the hats in with a delay per layer and lifts one on hover with transform properties only", () => {
    expect(css).toMatch(/\.tower-hat\s*\{[^}]*animation:\s*hat-drop/);
    expect(css).toMatch(/animation-delay:\s*calc\([^)]*var\(--i\)/);
    expect(css).toMatch(/\.hat-lift\s*\{[^}]*transition:\s*translate/);
    expect(css).toMatch(/@keyframes hat-drop\s*\{[^@]*opacity[^@]*transform/);
  });

  test("shows the stack still under prefers-reduced-motion", () => {
    const block = /@media \(prefers-reduced-motion: reduce\)\s*\{([\s\S]*)\}\s*$/.exec(css)?.[1] ?? "";
    expect(block).toMatch(/\.tower-hat\s*\{[^}]*animation:\s*none/);
    expect(block).toMatch(/\.hat-lift\s*\{[^}]*transition:\s*none/);
  });

  test("holds no raw colour, every colour is a token", () => {
    expect(css).not.toMatch(/#[0-9a-fA-F]{3,8}\b|rgba?\(/);
  });
});
