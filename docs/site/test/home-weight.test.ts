import { describe, expect, test } from "bun:test";
import { existsSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { gzipSync } from "node:zlib";

const site = join(import.meta.dir, "..");
const read = (name: string) => readFileSync(join(site, "app", name), "utf8");
const built = join(site, "build/client");
const MAX = { modulepreloads: 14, scriptGzip: 178_000, styleGzip: 27_500, fontBytes: 36_000 };

describe("the home page weight (issue 822)", () => {
  test("the root route reaches search only through the lazy gate", () => {
    const root = read("root.tsx");
    expect(root).toContain("@/components/search-gate");
    expect(root).not.toContain("@/kit/docs/search");
    expect(read("components/search-gate.tsx")).toMatch(/lazy\(\(\) => import\('@\/kit\/docs\/search'\)\)/);
  });

  test("the docs menu stays out of the header the other pages share", () => {
    expect(read("components/site-header.tsx")).not.toContain("@/kit/docs/");
    expect(read("components/docs-header.tsx")).toContain("@/kit/docs/docs-menu");
  });

  describe.skipIf(!existsSync(join(built, "index.html")))("the built index.html", () => {
    const html = existsSync(join(built, "index.html")) ? readFileSync(join(built, "index.html"), "utf8") : "";
    const linked = (pattern: RegExp) => [...new Set([...html.matchAll(pattern)].map((match) => match[1]!))];
    const scripts = linked(/<link[^>]*rel="modulepreload"[^>]*href="([^"]+)"/g);
    const styles = linked(/<link[^>]*rel="stylesheet"[^>]*href="([^"]+)"/g);
    const fonts = linked(/<link[^>]*rel="preload"[^>]*href="([^"]+\.woff2)"/g);
    const bytes = (href: string) => readFileSync(join(built, href.split("#")[0]!));
    const gzipped = (hrefs: string[]) => hrefs.reduce((sum, href) => sum + gzipSync(bytes(href)).length, 0);

    test("does not preload the search or orama chunks", () => {
      expect(scripts.filter((href) => /search|orama/.test(href))).toEqual([]);
    });

    test("keeps the modulepreload count from growing", () => {
      expect(scripts.length).toBeLessThanOrEqual(MAX.modulepreloads);
    });

    test("keeps its scripts, styles and fonts within the budget", () => {
      expect(gzipped(scripts)).toBeLessThanOrEqual(MAX.scriptGzip);
      expect(gzipped(styles)).toBeLessThanOrEqual(MAX.styleGzip);
      expect(fonts.reduce((sum, href) => sum + bytes(href).length, 0)).toBeLessThanOrEqual(MAX.fontBytes);
    });
  });
});
