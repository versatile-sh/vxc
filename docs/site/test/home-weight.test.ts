import { describe, expect, test } from "bun:test";
import { existsSync, readFileSync } from "node:fs";
import { join } from "node:path";

const site = join(import.meta.dir, "..");
const app = join(site, "app");
const read = (name: string) => readFileSync(join(app, name), "utf8");
const built = join(site, "build/client");
const MAX_MODULEPRELOADS = 17;

describe("the home page weight (issue 822)", () => {
  test("the root route reaches search only through the lazy gate", () => {
    const root = read("root.tsx");
    expect(root).toContain("@/components/search-gate");
    expect(root).not.toMatch(/from '@\/components\/search'/);
    expect(read("components/search-gate.tsx")).toMatch(/lazy\(\(\) => import\('\.\/search'\)\)/);
  });

  test("the docs-only sidebar trigger stays out of the shared header", () => {
    expect(read("components/site-header.tsx")).not.toContain("notebook/slots/sidebar");
    expect(read("components/docs-header.tsx")).toContain("notebook/slots/sidebar");
  });

  test("the hat platypus images are lazy", () => {
    expect(read("components/platypus.tsx")).toContain('loading="lazy"');
    expect(read("frame.css")).not.toContain("vx-platypus-hat");
  });

  describe.skipIf(!existsSync(join(built, "index.html")))("the built index.html", () => {
    const html = existsSync(join(built, "index.html")) ? readFileSync(join(built, "index.html"), "utf8") : "";
    const preloads = [...html.matchAll(/<link[^>]*rel="modulepreload"[^>]*href="([^"]+)"/g)].map((match) => match[1]!);

    test("does not preload the search or orama chunks", () => {
      expect(preloads.filter((href) => /search|orama/.test(href))).toEqual([]);
    });

    test("keeps the modulepreload count from growing", () => {
      expect(preloads.length).toBeLessThanOrEqual(MAX_MODULEPRELOADS);
    });
  });
});
