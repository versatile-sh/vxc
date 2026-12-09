import { describe, expect, test } from "bun:test";
import { readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { StaticRouter } from "react-router";
import { HeroArt } from "../app/components/hero-art";
import { hatShapes } from "../app/lib/hero-hat-art";
import { BODY, HAT, LIFT, SWAY, cssTransform, groundedPose, hatSpecs, introEnd, sceneOf, schedule, stackPose, stepSpring, type Spring } from "../app/lib/hero-stack";
import { towerLayers } from "../app/lib/tower";
import { ui } from "../app/lib/ui";
import { isToolListed } from "../src/visibility";

const app = join(import.meta.dir, "../app");
const layers = towerLayers(ui.en.tools.filter((tool) => isToolListed(tool.id)), "");
const specs = hatSpecs(layers);
const none = specs.map(() => 0);
const end = introEnd(specs.length);
const frames = (from: number, to: number) => Array.from({ length: Math.round((to - from) * 60) + 1 }, (_, i) => from + i / 60);

describe("hatSpecs", () => {
  test("gives one spec per layer, the top layer the tall crown and each preview layer its kind", () => {
    expect(specs.map((spec) => spec.id)).toEqual(layers.map((layer) => layer.id));
    expect(specs.filter((spec) => spec.kind === "top").map((spec) => spec.id)).toEqual([layers.at(-1)!.id]);
    expect(specs.filter((spec) => spec.kind === "preview").map((spec) => spec.id)).toEqual(layers.filter((layer) => layer.preview && !layer.top).map((layer) => layer.id));
    expect(specs.at(-1)!.H / specs.at(-1)!.R).toBeGreaterThan(Math.max(...specs.slice(0, -1).map((spec) => spec.H / spec.R)));
  });

  test("makes every brim wider than its crown by the shared ratio, and every crown narrower at the top", () => {
    for (const spec of specs) {
      expect(spec.R / spec.cr).toBeCloseTo(HAT.brimToCrown, 6);
      expect(spec.ct).toBeLessThan(spec.cr);
      expect(spec.ry).toBeCloseTo(spec.R * HAT.ry, 6);
    }
  });

  test("is the same on every call, so every load draws the same stack", () => {
    expect(hatSpecs(layers)).toEqual(specs);
  });
});

describe("hatShapes", () => {
  test("paints the brim, then the crown, then the band, then the top plane, back to front", () => {
    for (const spec of specs) {
      const order = hatShapes(spec).map((shape) => shape.className);
      const at = (name: string) => order.indexOf(name);
      expect(at("hat-edge")).toBeLessThan(at("hat-brim"));
      expect(at("hat-brim")).toBeLessThan(at("hat-crown"));
      expect(at("hat-crown")).toBeLessThan(at("hat-band"));
      expect(at("hat-band")).toBeLessThan(at("hat-top"));
      expect(order.at(-1)).toBe("hat-crease");
    }
  });

  test("draws every shape from finite numbers only", () => {
    for (const spec of specs) {
      for (const shape of hatShapes(spec)) {
        if (shape.kind === "path") expect(shape.d).not.toMatch(/NaN|undefined|Infinity/);
        else expect([shape.cx, shape.cy, shape.rx, shape.ry].every(Number.isFinite)).toBe(true);
      }
    }
  });
});

describe("stackPose at rest", () => {
  const rest = stackPose(specs, { time: 0, lifts: [], animate: false });

  test("shows every hat, none falling, and is the same at any time", () => {
    expect(rest.hats.every((hat) => hat.visible && hat.fall === 0 && hat.hop === 0 && hat.squash === 1)).toBe(true);
    expect(stackPose(specs, { time: 77, lifts: [], animate: false })).toEqual(rest);
  });

  test("rises from the head and each hat sits on the crown of the one below, within the width of its top", () => {
    expect(rest.hats[0]!.seat.y).toBeGreaterThan(BODY.seatY - 12);
    expect(rest.hats[0]!.seat.y).toBeLessThan(BODY.seatY + 12);
    for (let i = 1; i < specs.length; i++) {
      const below = rest.hats[i - 1]!;
      const hat = rest.hats[i]!;
      expect(hat.seat.y).toBeLessThan(below.seat.y);
      expect(Math.hypot(hat.seat.x - below.contact.x, hat.seat.y - below.contact.y)).toBeCloseTo(Math.abs(specs[i]!.shift), 6);
      expect(Math.abs(specs[i]!.shift)).toBeLessThanOrEqual(specs[i - 1]!.ct);
    }
  });
});

describe("the intro", () => {
  test("shows the hats in order, never takes one back, and never lets a hat fall upward", () => {
    let shown = 0;
    for (const time of frames(0, end)) {
      const pose = stackPose(specs, { time, lifts: none, animate: true });
      const visible = pose.hats.filter((hat) => hat.visible).length;
      expect(visible).toBeGreaterThanOrEqual(shown);
      expect(pose.hats.slice(0, visible).every((hat) => hat.visible)).toBe(true);
      for (const hat of pose.hats) {
        expect(hat.fall).toBeGreaterThanOrEqual(0);
        expect(hat.hop).toBeGreaterThanOrEqual(0);
      }
      shown = visible;
    }
    expect(stackPose(specs, { time: 0, lifts: none, animate: true }).hats.some((hat) => hat.visible)).toBe(false);
  });

  test("drops the hats one after another, each landing after the one below", () => {
    const lands = specs.map((_, index) => schedule(index, 600).land);
    for (let i = 1; i < lands.length; i++) expect(lands[i]!).toBeGreaterThan(lands[i - 1]!);
    const landed = (time: number) => stackPose(specs, { time, lifts: none, animate: true }).hats.filter((hat) => hat.visible && hat.fall === 0).length;
    expect(landed(0)).toBe(0);
    expect(landed(end)).toBe(specs.length);
    let previous = 0;
    for (const time of frames(0, end)) {
      const count = landed(time);
      expect(count).toBeGreaterThanOrEqual(previous);
      previous = count;
    }
  });

  test("lands each hat exactly on the crown below it at every frame, with the squash included", () => {
    for (const time of frames(0, end + SWAY.period * 2)) {
      const pose = stackPose(specs, { time, lifts: none, animate: true });
      for (let i = 1; i < specs.length; i++) {
        const below = pose.hats[i - 1]!;
        const hat = pose.hats[i]!;
        if (!hat.visible || hat.fall > 0 || below.fall > 0) continue;
        const gap = Math.hypot(hat.seat.x - below.contact.x, hat.seat.y - below.contact.y);
        expect(gap).toBeLessThanOrEqual(Math.abs(specs[i]!.shift) + hat.hop + 0.1);
        expect(gap).toBeGreaterThanOrEqual(Math.abs(specs[i]!.shift) - 0.1);
      }
    }
  });

  test("squashes on impact and stretches while falling, and settles back to its size", () => {
    const { land } = schedule(0, 600);
    const squashes = frames(0, end).map((time) => stackPose(specs, { time, lifts: none, animate: true }).hats[0]!.squash);
    expect(Math.min(...squashes)).toBeLessThan(0.9);
    expect(Math.max(...squashes)).toBeGreaterThan(1);
    expect(stackPose(specs, { time: land + 4, lifts: none, animate: true }).hats[0]!.squash).toBeCloseTo(1, 3);
  });
});

describe("the idle sway", () => {
  const settled = frames(end + SWAY.ramp, end + SWAY.ramp + SWAY.period * 2).map((time) => stackPose(specs, { time, lifts: none, animate: true }));

  test("moves every hat, and the top hat further than the lowest", () => {
    const span = (index: number) => {
      const xs = settled.map((pose) => pose.hats[index]!.tip.x);
      return Math.max(...xs) - Math.min(...xs);
    };
    expect(span(0)).toBeGreaterThan(0.5);
    expect(span(specs.length - 1)).toBeGreaterThan(span(0));
  });

  test("lags each hat behind the one below it, so the stack bends like a spring", () => {
    const peak = (index: number) => settled.reduce((best, pose, at) => (pose.hats[index]!.tip.x > settled[best]!.hats[index]!.tip.x ? at : best), 0);
    expect(peak(specs.length - 1)).not.toBe(peak(0));
  });

  test("keeps every landed hat on the crown below while it sways", () => {
    for (const pose of settled) {
      for (let i = 1; i < specs.length; i++) {
        const gap = Math.hypot(pose.hats[i]!.seat.x - pose.hats[i - 1]!.contact.x, pose.hats[i]!.seat.y - pose.hats[i - 1]!.contact.y);
        expect(Math.abs(gap - Math.abs(specs[i]!.shift))).toBeLessThan(0.1);
      }
    }
  });

  test("repeats after a whole number of sway and breathing periods", () => {
    const a = stackPose(specs, { time: end + 5, lifts: none, animate: true });
    const b = stackPose(specs, { time: end + 5 + SWAY.period * 17, lifts: none, animate: true });
    expect(b.hats[2]!.tip.x).toBeCloseTo(a.hats[2]!.tip.x, 6);
  });
});

describe("the hover lift", () => {
  const settle = (): Spring => {
    const spring: Spring = { value: 0, velocity: 0 };
    for (let i = 0; i < 300; i++) stepSpring(spring, LIFT.distance, 1 / 60);
    return spring;
  };
  const still = (lifts: number[]) => stackPose(specs, { time: 0, lifts, animate: false });

  test("settles at the lift distance and back to rest, with a small overshoot at most", () => {
    const spring: Spring = { value: 0, velocity: 0 };
    let peak = 0;
    for (let i = 0; i < 300; i++) {
      stepSpring(spring, LIFT.distance, 1 / 60);
      peak = Math.max(peak, spring.value);
    }
    expect(spring.value).toBeCloseTo(LIFT.distance, 2);
    expect(peak).toBeLessThan(LIFT.distance * 1.2);
    for (let i = 0; i < 300; i++) stepSpring(spring, 0, 1 / 60);
    expect(spring.value).toBeCloseTo(0, 2);
  });

  test("lifts the hat and every hat above it by the same distance, and leaves the ones below", () => {
    const base = still([]);
    const lifted = still(specs.map((_, index) => (index === 2 ? settle().value : 0)));
    specs.forEach((_, index) => {
      const moved = base.hats[index]!.seat.y - lifted.hats[index]!.seat.y;
      if (index < 2) expect(moved).toBeCloseTo(0, 6);
      else expect(moved).toBeGreaterThan(LIFT.distance * 0.9);
    });
  });
});

describe("the hit areas", () => {
  test("follow the sway and the landing but never the hover lift, so the pointer is never handed to the hat below", () => {
    const lifts = specs.map((_, index) => (index === 2 ? LIFT.distance : 0));
    for (const time of [0.9, 1.4, 2.2, end + 3, end + 7.7]) {
      const motion = { time, lifts, animate: true };
      expect(groundedPose(specs, motion)).toEqual(stackPose(specs, { time, lifts: [], animate: true }));
      expect(groundedPose(specs, motion)).not.toEqual(stackPose(specs, motion));
    }
  });
});

describe("the scene", () => {
  const scene = sceneOf(specs);

  test("holds the figure, the glow and every pose of the stack, with a lifted lowest hat", () => {
    expect(scene.left).toBe(0);
    expect(scene.top).toBeLessThan(0);
    expect(scene.top + scene.height).toBe(BODY.height);
    const lifts = specs.map((_, index) => (index === 0 ? LIFT.distance : 0));
    for (const time of frames(end, end + SWAY.period * 2)) {
      for (const hat of stackPose(specs, { time, lifts, animate: true }).hats) {
        expect(hat.top.y).toBeGreaterThan(scene.top);
        expect(hat.tip.x).toBeLessThan(scene.width);
        expect(hat.tip.x).toBeGreaterThan(0);
      }
    }
  });

  test("leaves a column on the right of the stack wide enough for the chips", () => {
    const right = Math.max(...stackPose(specs, { time: 0, lifts: [], animate: false }).hats.map((hat) => hat.tip.x));
    expect(scene.width - right).toBeGreaterThan(scene.width * 0.4);
  });

  test("writes a transform of the scene unit that moves nothing in layout", () => {
    expect(cssTransform([1, 0, 0, 1, 10, scene.top + 20], scene)).toBe("translate(calc(var(--u) * 10), calc(var(--u) * 20)) matrix(1, 0, 0, 1, 0, 0)");
  });
});

describe("HeroArt", () => {
  const t = ui.en;
  const html = renderToStaticMarkup(createElement(StaticRouter, { location: "/" }, createElement(HeroArt, { layers, label: t.hero.tower, previewLabel: t.status.preview })));

  test("renders the final pose with the figure and one hat per layer, before any script runs", () => {
    expect(html).toContain('data-phase="rest"');
    expect(html.match(/class="hero-hat"/g)?.length).toBe(layers.length);
    expect(html.match(/class="hero-body"/g)?.length).toBe(1);
    const hats = [...html.matchAll(/class="hero-hat"[^>]*style="transform:([^"]+)"/g)];
    expect(hats).toHaveLength(layers.length);
  });

  test("keeps a fixed aspect ratio from the scene, so nothing moves while the hats drop in", () => {
    const scene = sceneOf(specs);
    expect(html).toMatch(/--hero-ratio:\d+(\.\d+)?/);
    expect(Number(/--hero-ratio:([\d.]+)/.exec(html)![1])).toBeCloseTo(scene.width / scene.height, 2);
    expect(html).toContain(`--u:calc(100cqw / ${scene.width})`);
  });

  test("lists one chip per layer with its page and its label as live text, the top layer first", () => {
    const list = /<ul class="hero-chips"[^>]*>([\s\S]*?)<\/ul>/.exec(html)![1]!;
    expect(list.match(/class="hero-chip"/g)?.length).toBe(layers.length);
    const labels = [...list.matchAll(/class="hero-chip-name">([^<]+)</g)].map((match) => match[1]);
    expect(labels).toEqual([...layers].reverse().map((layer) => layer.label));
    for (const layer of layers) expect(list).toContain(`href="${layer.to}"`);
  });

  test("marks each preview layer once with the badge of the design system, and no other", () => {
    expect(html.match(/class="status-badge"/g)?.length ?? 0).toBe(layers.filter((layer) => layer.preview).length);
    expect(html.match(/data-variant="top"/g)?.length).toBe(2);
    expect(html.match(/data-variant="preview"/g)?.length ?? 0).toBe(2 * layers.filter((layer) => layer.preview && !layer.top).length);
  });

  test("puts one hit area per hat above all the hats, with the link on it and none on the drawn hat", () => {
    expect(html.match(/class="hero-hit"/g)?.length).toBe(layers.length);
    expect(html.lastIndexOf('class="hero-hat"')).toBeLessThan(html.indexOf('class="hero-hit"'));
    const drawn = html.slice(html.indexOf('class="hero-hat"'), html.indexOf('class="hero-hit"'));
    expect(drawn).not.toContain("<a ");
    expect(html.match(/class="hero-hit-shape"/g)?.length).toBeGreaterThan(layers.length);
  });

  test("hides the hat links from assistive technology and leaves the chips as the only tab stops", () => {
    expect(html.match(/class="hero-hat-link"[^>]*tabindex="-1"[^>]*aria-hidden="true"/g)?.length).toBe(layers.length);
    expect(html).toContain(`aria-label="${t.hero.tower}"`);
  });

  test("renders the art by default and no canvas, since no designer file is given", () => {
    expect(html).toContain('data-art="svg"');
    expect(html).not.toContain("<canvas");
  });
});

describe("the hero styles", () => {
  const css = readFileSync(join(app, "tower.css"), "utf8");

  test("holds no raw colour, every colour is a token", () => {
    expect(css).not.toMatch(/#[0-9a-fA-F]{3,8}\b|rgba?\(/);
  });

  test("animates only transform and opacity, with no keyframes", () => {
    const transitions = [...css.matchAll(/transition:([^;]+);/g)];
    expect(transitions.length).toBeGreaterThan(0);
    for (const rule of transitions) {
      for (const part of rule[1]!.split(/,(?![^(]*\))/).filter((item) => item.trim() !== "" && item.trim() !== "none") ) expect(part.trim()).toMatch(/^(opacity|transform)\b/);
    }
    expect(css).not.toMatch(/@keyframes|animation:/);
  });

  test("keeps the hit areas out of the way until a hat has landed", () => {
    expect(css).toMatch(/\.hero-hit\[data-off='true'\] \.hero-hit-shape\s*\{[^}]*pointer-events:\s*none/);
    expect(css).toMatch(/\.hero-hat svg,\s*\.hero-hit svg\s*\{[^}]*pointer-events:\s*none/);
  });

  test("hides the hats before the intro only when script runs and motion is allowed", () => {
    expect(css).toMatch(/@media \(scripting: enabled\) and \(prefers-reduced-motion: no-preference\)\s*\{[^}]*\[data-phase='rest'\][^}]*visibility:\s*hidden/);
  });

  test("ends with one reduced-motion block that stops the transitions", () => {
    const blocks = css.match(/@media \(prefers-reduced-motion: reduce\)/g) ?? [];
    expect(blocks).toHaveLength(1);
    const block = /@media \(prefers-reduced-motion: reduce\)\s*\{([\s\S]*)\}\s*$/.exec(css)?.[1] ?? "";
    expect(block).toMatch(/transition:\s*none/);
  });
});

describe("the hero imports", () => {
  const files = (dir: string): string[] => readdirSync(dir, { withFileTypes: true }).flatMap((entry) => (entry.isDirectory() ? files(join(dir, entry.name)) : [join(dir, entry.name)]));
  const sources = files(app).filter((file) => /\.(ts|tsx)$/.test(file));

  test("pulls in no 3D library and no designer runtime at build time", () => {
    for (const file of sources) expect(readFileSync(file, "utf8")).not.toMatch(/from ['"](three|@rive-app\/[^'"]+)['"]/);
    const manifest = readFileSync(join(import.meta.dir, "../package.json"), "utf8");
    expect(manifest).not.toMatch(/"(three|@types\/three|@rive-app\/[^"]+)"/);
  });
});
