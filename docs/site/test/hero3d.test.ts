import { describe, expect, test } from "bun:test";
import { readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";
import { createElement } from "react";
import { AnimationClip, Box3, BoxGeometry, Group, Mesh, Vector3 } from "three";
import type { GLTF } from "three/addons/loaders/GLTFLoader.js";
import { renderToStaticMarkup } from "react-dom/server";
import { StaticRouter } from "react-router";
import { HeroTower } from "../app/components/hero-tower";
import { brimGeometry, crownGeometry } from "../app/hero-3d/fedora";
import { fitBody, fitHat, idleClip } from "../app/hero-3d/models";
import { BODY_WORLD, HAT3D, INTRO, LOW_MEMORY_GB, cameraDistance, damp, dropHeight, frameOf, hatSpecs, introEnd, introPose, liftTarget, sway, wants3d } from "../app/lib/hero3d";
import { towerLayers } from "../app/lib/tower";
import { ui } from "../app/lib/ui";
import { isToolListed } from "../src/visibility";

const app = join(import.meta.dir, "../app");
const layers = towerLayers(ui.en.tools.filter((tool) => isToolListed(tool.id)), "");
const specs = hatSpecs(layers);

describe("wants3d", () => {
  const capable = { webgl2: true, reducedMotion: false, saveData: false, deviceMemory: 8 };

  test("runs on a capable device", () => {
    expect(wants3d(capable)).toBe(true);
  });

  test("trusts a browser that does not report its memory", () => {
    expect(wants3d({ ...capable, deviceMemory: undefined })).toBe(true);
  });

  test("stays flat without WebGL 2, with reduced motion, with the data saver and on a low-memory device", () => {
    expect(wants3d({ ...capable, webgl2: false })).toBe(false);
    expect(wants3d({ ...capable, reducedMotion: true })).toBe(false);
    expect(wants3d({ ...capable, saveData: true })).toBe(false);
    expect(wants3d({ ...capable, deviceMemory: LOW_MEMORY_GB })).toBe(false);
    expect(wants3d({ ...capable, deviceMemory: 2 })).toBe(false);
  });
});

describe("hatSpecs", () => {
  test("gives every layer a hat, in order, from the first up", () => {
    expect(specs.map((spec) => spec.id)).toEqual(layers.map((layer) => layer.id));
    expect(specs.filter((spec) => spec.kind === "top").map((spec) => spec.id)).toEqual([layers.at(-1)!.id]);
  });

  test("seats each brim on the crown below and narrows the brims layer by layer", () => {
    for (let i = 1; i < specs.length; i++) {
      expect(specs[i]!.y).toBeCloseTo(specs[i - 1]!.y + specs[i - 1]!.crownH - HAT3D.seat, 10);
      expect(specs[i]!.brimR).toBeLessThan(specs[i - 1]!.brimR);
    }
    for (const spec of specs) expect(spec.crownR).toBeLessThan(spec.brimR);
  });

  test("draws the same tilt, turn and shift for the same layer every time, and a small one", () => {
    expect(hatSpecs(layers)).toEqual(specs);
    for (const spec of specs) {
      expect(Math.abs(spec.tiltX)).toBeLessThanOrEqual(HAT3D.tiltMax);
      expect(Math.abs(spec.tiltZ)).toBeLessThanOrEqual(HAT3D.tiltMax);
      expect(Math.abs(spec.shiftX)).toBeLessThanOrEqual(HAT3D.shiftMax * spec.brimR);
    }
    expect(new Set(specs.map((spec) => spec.tiltX)).size).toBe(specs.length);
  });

  test("puts the label of each hat on its crown, between its brim and the brim above", () => {
    for (const spec of specs) {
      expect(spec.faceY).toBeGreaterThan(0);
      expect(spec.faceY).toBeLessThan(spec.crownH - HAT3D.seat);
    }
  });
});

describe("the frame", () => {
  const frame = frameOf(specs);

  test("holds the floor, the whole stack and room for the lift", () => {
    const top = specs.at(-1)!;
    expect(frame.bottom).toBeLessThan(0);
    expect(frame.top).toBeGreaterThanOrEqual(top.y + top.crownH + HAT3D.lift);
  });

  test("puts the camera far enough that the frame fills the field of view", () => {
    const distance = cameraDistance(frame, 18);
    expect(Math.atan(frame.height / 2 / distance) * 2 * (180 / Math.PI)).toBeCloseTo(18, 6);
  });

  test("starts every hat above the frame", () => {
    for (const spec of specs) expect(spec.y + dropHeight(spec, frame)).toBeGreaterThan(frame.top);
  });
});

describe("the motion", () => {
  test("drops the hats in one after another and has them all landed at the end", () => {
    expect(introPose(0, 0).started).toBe(false);
    for (let i = 1; i < specs.length; i++) {
      const at = INTRO.delay + i * INTRO.stagger + 0.01;
      expect(introPose(at, i - 1).started).toBe(true);
    }
    const end = introEnd(specs.length);
    for (let i = 0; i < specs.length; i++) {
      const pose = introPose(end + 0.01, i);
      expect(pose).toMatchObject({ started: true, fall: 0, hop: 0 });
      expect(pose.squash).toBeCloseTo(1, 1);
    }
  });

  test("falls monotonically and hops after the landing", () => {
    let previous = 1;
    for (let s = 0; s <= INTRO.fall; s += INTRO.fall / 20) {
      const { fall } = introPose(INTRO.delay + s, 0);
      expect(fall).toBeLessThanOrEqual(previous);
      previous = fall;
    }
    expect(introPose(INTRO.delay + INTRO.fall + INTRO.hopOne / 2, 0).hop).toBeGreaterThan(0);
  });

  test("turns the stack within fifteen degrees and a little more for the lag of one hat", () => {
    for (let t = 0; t < 40; t += 0.37) {
      for (let i = 0; i < specs.length; i++) expect(Math.abs(sway(t, i).yaw)).toBeLessThanOrEqual(15 + 2.5 + 1e-9);
    }
  });

  test("lifts the hovered hat most, the hats stacked on it less and the hats below not at all", () => {
    expect(liftTarget(2, null)).toBe(0);
    expect(liftTarget(1, 2)).toBe(0);
    expect(liftTarget(2, 2)).toBe(HAT3D.lift);
    expect(liftTarget(3, 2)).toBeGreaterThan(0);
    expect(liftTarget(3, 2)).toBeLessThan(HAT3D.lift);
  });

  test("damps toward a target without overshooting, whatever the frame time", () => {
    for (const dt of [0.004, 0.016, 0.1, 5]) {
      const next = damp(0, 1, 12, dt);
      expect(next).toBeGreaterThan(0);
      expect(next).toBeLessThanOrEqual(1);
    }
  });
});

describe("the fedora geometry", () => {
  const spec = specs[2]!;
  const bounds = (positions: ArrayLike<number>, axis: 0 | 1 | 2) => {
    let min = Infinity;
    let max = -Infinity;
    for (let i = axis; i < positions.length; i += 3) {
      min = Math.min(min, positions[i]!);
      max = Math.max(max, positions[i]!);
    }
    return { min, max };
  };

  test("builds a crown of finite vertices and unit normals, as tall as the spec with the crease pressed in", () => {
    const geometry = crownGeometry(spec, true);
    const position = geometry.getAttribute("position").array;
    const normal = geometry.getAttribute("normal").array;
    expect(Array.from(position).every(Number.isFinite)).toBe(true);
    for (let i = 0; i < normal.length; i += 3) expect(Math.hypot(normal[i]!, normal[i + 1]!, normal[i + 2]!)).toBeCloseTo(1, 4);
    const height = bounds(position, 1);
    expect(height.min).toBeCloseTo(0, 6);
    expect(height.max).toBeLessThanOrEqual(spec.crownH * 1.021);
    expect(height.max).toBeGreaterThan(spec.crownH * 0.9);
    const apex = Array.from({ length: position.length / 3 }, (_, i) => i).filter((i) => Math.hypot(position[i * 3]!, position[i * 3 + 2]!) < 1e-6);
    expect(apex.length).toBeGreaterThan(0);
    for (const i of apex) expect(position[i * 3 + 1]!).toBeLessThan(spec.crownH * 0.95);
  });

  test("builds a brim as wide as the spec with its sides curled above its front", () => {
    const geometry = brimGeometry(spec);
    const position = geometry.getAttribute("position").array;
    expect(bounds(position, 0).max).toBeCloseTo(spec.brimR - HAT3D.brimThick / 2 + HAT3D.brimThick / 2, 1);
    let side = -Infinity;
    let front = -Infinity;
    for (let i = 0; i < position.length; i += 3) {
      const x = position[i]!;
      const z = position[i + 2]!;
      if (Math.hypot(x, z) < spec.brimR * 0.95) continue;
      if (Math.abs(z) < spec.brimR * 0.15 && x > 0) side = Math.max(side, position[i + 1]!);
      if (Math.abs(x) < spec.brimR * 0.15 && z > 0) front = Math.max(front, position[i + 1]!);
    }
    expect(side).toBeGreaterThan(front);
  });
});

describe("the model seam", () => {
  const model = (width: number, height: number, depth: number, at = new Vector3()) => {
    const scene = new Group();
    const mesh = new Mesh(new BoxGeometry(width, height, depth));
    mesh.position.copy(at);
    scene.add(mesh);
    return { scene, animations: [] } as unknown as GLTF;
  };

  test("stands a body model on the floor at the height of the art with its centre on the hat axis", () => {
    const root = fitBody(model(1, 2, 1.5, new Vector3(3, 5, -2)));
    const box = new Box3().setFromObject(root);
    expect(box.min.y).toBeCloseTo(0, 6);
    expect(box.max.y).toBeCloseTo(BODY_WORLD.height, 6);
    expect(box.getCenter(new Vector3()).x).toBeCloseTo(0, 6);
    expect(box.getCenter(new Vector3()).z).toBeCloseTo(0, 6);
  });

  test("turns a body model by the given yaw", () => {
    const size = new Box3().setFromObject(fitBody(model(1, 2, 4), 90)).getSize(new Vector3());
    expect(size.x).toBeGreaterThan(size.z);
  });

  test("scales a hat model to a brim of radius one, flattens a tall one to the stack's limit and seats its base", () => {
    const { template, shape } = fitHat(model(2, 3, 2.2));
    const box = new Box3().setFromObject(template);
    expect(box.max.x).toBeCloseTo(1, 6);
    expect(box.max.y - box.min.y).toBeCloseTo(HAT3D.modelHeight, 6);
    expect(box.min.y).toBeCloseTo(-HAT3D.brimThick / 2, 6);
    expect(shape.crownHShare).toBeCloseTo(HAT3D.modelHeight, 6);
  });

  test("keeps the proportions of a hat shorter than the limit", () => {
    expect(fitHat(model(2, 0.5, 2)).shape.crownHShare).toBeCloseTo(0.5, 6);
  });

  test("loops the clip named idle, else one that mentions it, else the first", () => {
    const clip = (name: string) => new AnimationClip(name, 1, []);
    expect(idleClip([clip("walk"), clip("idle")])?.name).toBe("idle");
    expect(idleClip([clip("walk"), clip("Idle_02")])?.name).toBe("Idle_02");
    expect(idleClip([clip("walk"), clip("wave")])?.name).toBe("walk");
    expect(idleClip([])).toBeUndefined();
  });
});

describe("HeroTower", () => {
  const html = renderToStaticMarkup(createElement(StaticRouter, { location: "/" }, createElement(HeroTower, { layers, label: ui.en.hero.tower, previewLabel: ui.en.status.preview })));

  test("is, before the browser has decided, the SVG stack in a box of fixed aspect and nothing else", () => {
    expect(html).toContain('data-mode="static"');
    expect(html).toMatch(/class="tower-stage"[^>]*--tower-ratio:\d+ \/ \d+/);
    expect(html.match(/class="hat-link"/g)?.length).toBe(layers.length);
    expect(html).not.toContain("tower-3d");
    expect(html).not.toContain("tower-face");
  });

  test("keeps the three.js scene out of every module the page loads eagerly", () => {
    const files = (dir: string): string[] => readdirSync(dir, { withFileTypes: true }).flatMap((entry) => (entry.isDirectory() ? files(join(dir, entry.name)) : [join(dir, entry.name)]));
    const offenders = files(app)
      .filter((file) => /\.tsx?$/.test(file) && !file.startsWith(join(app, "hero-3d")))
      .filter((file) => /^(?!import type).*from ['"](@\/hero-3d\/|three)/m.test(readFileSync(file, "utf8")));
    expect(offenders).toEqual([]);
  });
});

describe("the 3D styles and tokens", () => {
  const css = readFileSync(join(app, "tower.css"), "utf8");
  const tokens = readFileSync(join(app, "app.css"), "utf8");
  const scene = readFileSync(join(app, "hero-3d/scene.ts"), "utf8");
  const root = /:root\s*\{([\s\S]*?)\n\}/.exec(tokens)![1]!;

  test("defines every token the scene reads, and the label tokens the styles read, and overrides the felt for the dark theme", () => {
    const read = [...scene.matchAll(/'(--fedora-[a-z-]+)'/g)].map((match) => match[1]!);
    expect(read.length).toBeGreaterThan(10);
    for (const name of read) {
      expect(root).toContain(`${name}:`);
    }
    for (const name of new Set([...css.matchAll(/var\((--fedora-[a-z-]+)\)/g)].map((match) => match[1]!))) expect(root).toContain(`${name}:`);
    expect(tokens).toMatch(/\.dark\s*\{[^}]*--fedora-felt:/);
  });

  test("fades the canvas and the SVG with opacity and shows the labels only once a hat has landed", () => {
    expect(css).toMatch(/\.tower-3d\s*\{[^}]*opacity:\s*0/);
    expect(css).toMatch(/\.tower-stage\[data-mode='live'\] \.tower-3d\s*\{[^}]*opacity:\s*1/);
    expect(css).toMatch(/\.tower-item\s*\{[^}]*opacity:\s*0/);
    expect(css).toMatch(/\.tower-item\[data-state='in'\]\s*\{[^}]*opacity:\s*1/);
  });

  test("stops the fades under prefers-reduced-motion", () => {
    const block = /@media \(prefers-reduced-motion: reduce\)\s*\{([\s\S]*)\}\s*$/.exec(css)?.[1] ?? "";
    expect(block).toMatch(/\.tower-fallback,\s*\.tower-3d,\s*\.tower-item,\s*\.tower-face\s*\{[^}]*transition:\s*none/);
  });
});
