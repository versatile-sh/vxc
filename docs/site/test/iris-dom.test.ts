import { afterAll, beforeAll, describe, expect, test } from "bun:test";
import { GlobalRegistrator } from "@happy-dom/global-registrator";

beforeAll(() => GlobalRegistrator.register({ width: 1280, height: 800 }));
afterAll(() => GlobalRegistrator.unregister());

describe("the iris", () => {
  test("its circle is centred on the pointer, sized past the farthest corner, and starts at scale 0", async () => {
    const { irisCircle, irisRadius, IRIS_FRAMES } = await import("../app/lib/iris");
    const el = irisCircle(document, 100, 200, 1280, 800, "rgb(14, 17, 22)");
    const r = irisRadius(100, 200, 1280, 800);
    expect(r).toBeGreaterThanOrEqual(Math.hypot(1180, 600) * 1.4);
    expect(el.className).toBe("iris-circle");
    expect(parseFloat(el.style.left) + r).toBeCloseTo(100, 3);
    expect(parseFloat(el.style.top) + r).toBeCloseTo(200, 3);
    expect(parseFloat(el.style.width)).toBeCloseTo(2 * r, 3);
    expect(el.style.transform).toBe("scale(0)");
    expect(IRIS_FRAMES.at(-1)).toEqual({ transform: "scale(1)" });
  });

  test("it grows, runs the swap underneath while covered, then removes the circle", async () => {
    const { iris } = await import("../app/lib/iris");
    const order: string[] = [];
    const real = Element.prototype.animate;
    Element.prototype.animate = function (frames: Keyframe[]) {
      order.push(`animate ${JSON.stringify(frames.at(-1))} on ${document.querySelectorAll(".iris-circle").length} circle`);
      return { finished: Promise.resolve() } as unknown as Animation;
    };
    window.matchMedia = ((q: string) => ({ matches: false, media: q })) as typeof window.matchMedia;
    await iris(10, 20, "#000", () => {
      order.push(`swap with ${document.querySelectorAll(".iris-circle").length} circle`);
    });
    Element.prototype.animate = real;
    expect(order).toEqual(['animate {"transform":"scale(1)"} on 1 circle', "swap with 1 circle", 'animate {"opacity":0} on 1 circle']);
    expect(document.querySelectorAll(".iris-circle").length).toBe(0);
  });

  test("under reduced motion the swap runs at once and no circle is drawn", async () => {
    const { iris } = await import("../app/lib/iris");
    window.matchMedia = ((q: string) => ({ matches: q.includes("reduce"), media: q })) as typeof window.matchMedia;
    let swapped = false;
    await iris(10, 20, "#000", () => {
      swapped = true;
    });
    expect(swapped).toBe(true);
    expect(document.querySelectorAll(".iris-circle").length).toBe(0);
  });

  test("the wheel over the sidebar, the table of contents, code and tables is left to them", async () => {
    const { ownScroll } = await import("../app/components/motion");
    document.body.innerHTML = '<aside id="nd-sidebar"><a id="a">x</a></aside><main><pre><code id="c">y</code></pre><p id="p">z</p></main>';
    expect(ownScroll(document.getElementById("a")!)).toBe(true);
    expect(ownScroll(document.getElementById("c")!)).toBe(true);
    expect(ownScroll(document.getElementById("p")!)).toBe(false);
  });
});
