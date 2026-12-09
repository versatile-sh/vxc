import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { renderToStaticMarkup } from "react-dom/server";
import { hasIllustration, ProductIllustration } from "../app/components/product-illustration";
import { ui } from "../app/lib/ui";

const IDS = ["vxtest", "vtc", "shinsoku", "versatile"] as const;
const frame = readFileSync(join(import.meta.dir, "../app/frame.css"), "utf8");
const markup = (id: (typeof IDS)[number]) => renderToStaticMarkup(<ProductIllustration id={id} />);

function extent(html: string): { minX: number; maxX: number; minY: number; maxY: number } {
  const xs: number[] = [];
  const ys: number[] = [];
  for (const match of html.matchAll(/points="([^"]*)"/g)) {
    for (const pair of match[1]!.split(" ")) {
      const [x, y] = pair.split(",").map(Number);
      xs.push(x!);
      ys.push(y!);
    }
  }
  for (const match of html.matchAll(/<ellipse[^>]*cx="([\d.-]+)" cy="([\d.-]+)" rx="([\d.-]+)" ry="([\d.-]+)"/g)) {
    const [cx, cy, rx, ry] = match.slice(1).map(Number);
    xs.push(cx! - rx!, cx! + rx!);
    ys.push(cy! - ry!, cy! + ry!);
  }
  for (const match of html.matchAll(/ d="M([\d.-]+),([\d.-]+)L[\d.-]+,[\d.-]+A([\d.-]+),([\d.-]+) 0 0 0 ([\d.-]+),([\d.-]+)L/g)) {
    const [left, , , ry, right, base] = match.slice(1).map(Number);
    xs.push(left!, right!);
    ys.push(base! + ry!);
  }
  return { minX: Math.min(...xs), maxX: Math.max(...xs), minY: Math.min(...ys), maxY: Math.max(...ys) };
}

describe("the isometric illustrations", () => {
  test("cover every product of the family cards, in both languages", () => {
    for (const lang of ["en", "pt-br"] as const) {
      const ids = ui[lang].family.items.map((item) => item.id);
      expect(ids.sort()).toEqual([...IDS].sort());
      for (const id of ids) expect(hasIllustration(id)).toBe(true);
    }
  });

  test("are decoration: hidden from assistive technology, not focusable", () => {
    for (const id of IDS) {
      const html = markup(id);
      expect(html).toContain('aria-hidden="true"');
      expect(html).toContain('focusable="false"');
      expect(html).not.toContain("<title");
    }
  });

  test("sit on one 48 by 48 grid and fit it whole, so a card never crops one", () => {
    for (const id of IDS) {
      const html = markup(id);
      expect(html).toContain('viewBox="0 0 48 48"');
      const box = extent(html);
      expect(box.minX).toBeGreaterThanOrEqual(1);
      expect(box.minY).toBeGreaterThanOrEqual(1);
      expect(box.maxX).toBeLessThanOrEqual(47);
      expect(box.maxY).toBeLessThanOrEqual(47);
      expect(box.maxX - box.minX).toBeGreaterThan(24);
    }
  });

  test("take every colour from a class that the stylesheet colours from tokens, and carry a lime accent", () => {
    for (const id of IDS) {
      const html = markup(id);
      expect(html).not.toMatch(/#[0-9a-f]{3,8}\b|rgba?\(|fill="|stroke="|style=/i);
      expect(html).toMatch(/iso-(?:top|left|right)-lime/);
      for (const name of new Set([...html.matchAll(/class="([^"]*)"/g)].flatMap((match) => match[1]!.split(" ")))) {
        if (name === "illustration") continue;
        expect(frame).toMatch(new RegExp(`\\.${name}[ ,{]`));
      }
    }
  });

  test("keep to three tones and the lime accent: no tone of their own", () => {
    const rules = frame.slice(frame.indexOf(".iso-top-plain"));
    const fills = [...rules.matchAll(/fill:\s*([^;]+);/g)].map((match) => match[1]).filter((value) => value !== "none");
    expect(fills.every((value) => /^var\(--(?:hat|hat-top)-[a-z]+\)$/.test(value!))).toBe(true);
  });
});
