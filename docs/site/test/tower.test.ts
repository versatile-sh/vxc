import { describe, expect, test } from "bun:test";
import { existsSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { FOUNDATION, TOOL_DIRS, towerLayers } from "../app/lib/tower";
import { ui } from "../app/lib/ui";
import { isToolListed, previewTools } from "../src/visibility";

const repo = join(import.meta.dir, "../../..");
const app = join(import.meta.dir, "../app");
const listed = (lang: keyof typeof ui) => ui[lang].tools.filter((tool) => isToolListed(tool.id));

describe("towerLayers", () => {
  for (const lang of Object.keys(ui) as (keyof typeof ui)[]) {
    test(`in ${lang} puts the preview tools on the head, the parser above them and the first tool on top`, () => {
      const layers = towerLayers(listed(lang), "");
      const tools = listed(lang).map((tool) => tool.id);
      const preview = listed(lang).filter((tool) => tool.status === "preview").map((tool) => tool.id);
      const stable = tools.filter((id) => !preview.includes(id));
      expect(layers.map((layer) => layer.id)).toEqual([...preview, ...FOUNDATION.map((layer) => layer.id), ...[...stable].reverse()]);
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
