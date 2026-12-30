import { afterAll, beforeAll, describe, expect, test } from "bun:test";
import { existsSync, readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { GlobalRegistrator } from "@happy-dom/global-registrator";
import { cutLine, meetsEdges, poses, reachOf, widened } from "../app/lib/brim";
import { paperBands } from "../app/lib/paper-fall";
import { wearsHat } from "../app/home/wears-hat";

const room = { left: 1.5, right: 4 };
const most = 1 + room.left + room.right;

describe("the brim", () => {
  test("grows 1.3 times at each return until both tips meet the edges of the window", () => {
    let wide = 1;
    const widths: number[] = [];
    while (!meetsEdges(wide, room)) widths.push((wide = widened(wide, room)));
    expect(widths[0]).toBeCloseTo(1.3);
    expect(widths[1]! / widths[0]!).toBeCloseTo(1.3);
    expect(widths.at(-1)).toBe(most);
    expect(reachOf(most, room)).toEqual(room);
  });

  test("grows alike to both sides while there is room, and then only where there is some", () => {
    expect(reachOf(2, room)).toEqual({ left: 0.5, right: 0.5 });
    expect(reachOf(5, room)).toEqual({ left: 1.5, right: 2.5 });
  });
});

describe("the cut", () => {
  const box = { left: 600, width: 136, bottom: 500 };
  const cut = cutLine(poses.waits, box, 1440);

  test("goes from one edge of the window to the other and around the crown, so the hat stays on his head", () => {
    expect(cut[0]![0]).toBe(0);
    expect(cut.at(-1)![0]).toBe(1440);
    const crownTop = box.bottom - box.width * (poses.waits.height / poses.waits.width);
    expect(Math.min(...cut.slice(1, -1).map(([, y]) => y))).toBeLessThan(crownTop + 20);
  });

  test("makes one sheet of what lies below it, and none when it is out of sight", () => {
    expect(paperBands([cut], 1440, 900)).toEqual([{ top: cut, bottom: [[0, 900], [1440, 900]] }]);
    expect(paperBands([cut], 1440, 100)).toEqual([]);
  });
});

describe("the platypus with the hat", () => {
  beforeAll(() => GlobalRegistrator.register({ width: 1280, height: 800 }));
  afterAll(() => GlobalRegistrator.unregister());

  const turn = async (state: "hidden" | "visible") => {
    Object.defineProperty(document, "visibilityState", { value: state, configurable: true });
    document.dispatchEvent(new Event("visibilitychange"));
    await import("../app/home/hat");
    await Bun.sleep(0);
  };

  test("gets a brim the first time the tab is left, wears one hat, and gives it back when it goes", async () => {
    document.body.innerHTML = '<main><div id="runner"><span class="vxc-rides"><span><img></span></span><span class="vxc-waits"><span><img></span></span></div></main>';
    const runner = document.getElementById("runner")!;
    const brims = () => runner.querySelectorAll(".vxc-brim").length;
    const off = wearsHat(runner)!;
    await turn("visible");
    expect(brims()).toBe(0);
    await turn("hidden");
    expect(brims()).toBe(2);
    await turn("visible");
    await turn("hidden");
    expect(brims()).toBe(2);
    expect(runner.querySelectorAll("img:not(.vxc-crown)")).toHaveLength(2);
    off();
    await Bun.sleep(0);
    expect(brims()).toBe(0);
  });
});

describe("the part of the site with the hat", () => {
  const built = join(import.meta.dir, "../build/client");
  const parts = existsSync(join(built, "assets")) ? readdirSync(join(built, "assets")).filter((name) => /^hat-/.test(name)) : [];

  test("is fetched on request, never with the race", () => {
    const race = readFileSync(join(import.meta.dir, "../app/home/race.tsx"), "utf8");
    expect(race).not.toMatch(/['"](?:\.\/hat|@\/lib\/(?:brim|paper-fall))['"]/);
  });

  test.skipIf(!parts.length)("is named by no built home page", () => {
    for (const page of ["index.html", "pt-br/index.html"]) {
      const html = readFileSync(join(built, page), "utf8");
      expect(parts.filter((name) => html.includes(name))).toEqual([]);
    }
  });
});
