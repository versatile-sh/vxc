import { describe, expect, test } from "bun:test";
import { existsSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { Platypus } from "../app/components/platypus";
import { HAT_STAGES } from "../app/lib/hat";

const app = join(import.meta.dir, "../app");
const css = readFileSync(join(app, "frame.css"), "utf8");
const stages = Array.from({ length: HAT_STAGES }, (_, index) => index + 1);
const rule = (selector: string) => new RegExp(`^${selector.replace(/[.[\]()']/g, "\\$&")}\\s*\\{([^}]*)\\}`, "m").exec(css)?.[1] ?? "";

describe("the platypus art", () => {
  for (const stage of stages) {
    test(`hat ${stage} is one file with no outline, for light and dark grounds alike`, () => {
      const file = `assets/mascot/vx-platypus-hat-${stage}.webp`;
      expect(existsSync(join(app, file))).toBe(true);
      expect(existsSync(join(app, `assets/mascot/vx-platypus-hat-${stage}-dark.webp`))).toBe(false);
      expect(css).not.toContain(`vx-platypus-hat-${stage}`);
      expect(readFileSync(join(app, "components/platypus.tsx"), "utf8")).toContain(`vx-platypus-hat-${stage}.webp?url`);
    });
  }

  test("is drawn whole: contained in its box, never cropped", () => {
    const body = rule(".platypus");
    expect(body).toContain("object-fit: contain");
    expect(body).not.toContain("cover");
    expect(body).not.toContain("overflow");
  });

  test("keeps a fixed square box, so the page does not shift when the image arrives", () => {
    const body = rule(".platypus");
    expect(body).toContain("aspect-ratio: 1");
    expect(body).toContain("width:");
  });

  test("is fetched lazily, so it never delays the first paint or the load event", () => {
    expect(renderToStaticMarkup(createElement(Platypus, { stage: 1 }))).toContain('loading="lazy"');
  });
});

describe("Platypus", () => {
  const render = (stage?: number) => renderToStaticMarkup(createElement(Platypus, { stage }));

  test("is decorative", () => {
    expect(render(1)).toContain('aria-hidden="true"');
  });

  test("shows the hat of its appearance, one larger each time", () => {
    expect(stages.map((stage) => /data-stage="(\d+)"/.exec(render(stage))?.[1])).toEqual(["1", "2", "3", "4", "5"]);
  });

  test("shows the smallest hat when it is given no appearance", () => {
    expect(render()).toContain('data-stage="1"');
  });

  test("stops at the largest hat", () => {
    expect(render(HAT_STAGES + 4)).toContain(`data-stage="${HAT_STAGES}"`);
  });
});

describe("the landing page", () => {
  const home = readFileSync(join(app, "routes/home.tsx"), "utf8");

  test("meets the platypus in growing hats, one size more at each appearance below the hero", () => {
    const seen = [...home.matchAll(/<Platypus stage=\{(\d+)\}|stage=\{(\d+)\} \/>/g)].map((match) => Number(match[1] ?? match[2]));
    expect(seen.length).toBeGreaterThanOrEqual(2);
    expect(seen).toEqual([...seen].sort((a, b) => a - b));
    expect(new Set(seen).size).toBe(seen.length);
    expect(seen).toEqual(seen.map((_, index) => index + 1));
    expect(seen.length).toBeLessThanOrEqual(HAT_STAGES);
  });
});
