import { afterAll, beforeAll, beforeEach, describe, expect, test } from "bun:test";
import { GlobalRegistrator } from "@happy-dom/global-registrator";

beforeAll(() => GlobalRegistrator.register({ url: "https://vxc.versatile.sh/docs/guide", width: 1280, height: 800 }));
afterAll(() => GlobalRegistrator.unregister());

function motion(reduced: boolean) {
  window.matchMedia = ((q: string) => ({ matches: reduced && q.includes("reduce"), media: q })) as typeof window.matchMedia;
}

function clickOn(href: string, attrs: Record<string, string> = {}, init: MouseEventInit = {}) {
  document.body.innerHTML = "";
  const link = document.createElement("a");
  link.setAttribute("href", href);
  for (const [k, v] of Object.entries(attrs)) link.setAttribute(k, v);
  link.innerHTML = "<span>go</span>";
  document.body.append(link);
  const event = new MouseEvent("click", { bubbles: true, cancelable: true, button: 0, detail: 1, clientX: 40, clientY: 60, ...init });
  Object.defineProperty(event, "target", { value: link.firstElementChild });
  return event;
}

describe("the iris", () => {
  describe("pageLink", () => {
    test("takes a plain click on a link to another page of the site", async () => {
      const { pageLink } = await import("../app/lib/iris");
      expect(pageLink(clickOn("/docs/guide/benchmarks?x=1#top"))?.url.pathname).toBe("/docs/guide/benchmarks");
      expect(pageLink(clickOn("/pt-br"))?.url.pathname).toBe("/pt-br");
    });

    test("leaves the browser every link that is not a page of this site", async () => {
      const { pageLink } = await import("../app/lib/iris");
      expect(pageLink(clickOn("https://github.com/versatile-sh/vxc"))).toBeNull();
      expect(pageLink(clickOn("/docs/guide"))).toBeNull();
      expect(pageLink(clickOn("#install"))).toBeNull();
      expect(pageLink(clickOn("/llms.txt"))).toBeNull();
      expect(pageLink(clickOn("/api/search"))).toBeNull();
      expect(pageLink(clickOn("/docs/learn", { target: "_blank" }))).toBeNull();
      expect(pageLink(clickOn("/docs/learn", { download: "" }))).toBeNull();
      expect(pageLink(clickOn("/docs/learn", {}, { metaKey: true }))).toBeNull();
      expect(pageLink(clickOn("/docs/learn", {}, { button: 1 }))).toBeNull();
    });
  });

  describe("pointOf", () => {
    test("is the pointer for a pointer click and the middle of the box for a key press", async () => {
      const { pointOf } = await import("../app/lib/iris");
      const box = { getBoundingClientRect: () => ({ left: 100, top: 10, width: 40, height: 20 }) } as Element;
      expect(pointOf(new MouseEvent("click", { detail: 1, clientX: 7, clientY: 9 }), box)).toEqual({ x: 7, y: 9 });
      expect(pointOf(new MouseEvent("click", { detail: 0 }), box)).toEqual({ x: 120, y: 20 });
    });
  });

  describe("aimIris", () => {
    test("puts the circle's centre on the point and its end past the farthest corner", async () => {
      const { aimIris } = await import("../app/lib/iris");
      const root = document.createElement("div");
      aimIris(root, { x: 100, y: 200 }, 1280, 800);
      expect(root.style.getPropertyValue("--iris-x")).toBe("100px");
      expect(root.style.getPropertyValue("--iris-y")).toBe("200px");
      expect(parseFloat(root.style.getPropertyValue("--iris-r"))).toBeGreaterThanOrEqual(Math.hypot(1180, 600) * 1.4);
    });
  });

  describe("revealSwap", () => {
    beforeEach(() => document.documentElement.classList.remove("theme-swap"));

    test("swaps inside a view transition with element transitions off until it finishes", async () => {
      const { revealSwap } = await import("../app/lib/iris");
      motion(false);
      let finish = () => {};
      const seen: string[] = [];
      document.startViewTransition = ((update: () => void) => {
        seen.push(`swap-class ${document.documentElement.classList.contains("theme-swap")}`);
        update();
        return { finished: new Promise<void>((resolve) => (finish = resolve)) };
      }) as typeof document.startViewTransition;
      revealSwap({ x: 10, y: 20 }, () => seen.push("swapped"));
      expect(seen).toEqual(["swap-class true", "swapped"]);
      expect(document.documentElement.style.getPropertyValue("--iris-x")).toBe("10px");
      finish();
      await Promise.resolve();
      await Promise.resolve();
      expect(document.documentElement.classList.contains("theme-swap")).toBe(false);
    });

    test("under reduced motion swaps at once, with no view transition", async () => {
      const { revealSwap } = await import("../app/lib/iris");
      motion(true);
      let transitions = 0;
      document.startViewTransition = (() => {
        transitions++;
        return { finished: Promise.resolve() };
      }) as unknown as typeof document.startViewTransition;
      let swapped = false;
      revealSwap({ x: 10, y: 20 }, () => {
        swapped = true;
      });
      expect(swapped).toBe(true);
      expect(transitions).toBe(0);
      expect(document.documentElement.classList.contains("theme-swap")).toBe(false);
    });
  });

  test("only navigation keys switch the page to keyboard focus; a pointer press switches it back", async () => {
    const React = await import("react");
    const { act } = await import("react");
    const { createRoot } = await import("react-dom/client");
    const { InputModality } = await import("../app/components/motion");
    (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
    const host = document.createElement("div");
    document.body.append(host);
    const root = createRoot(host);
    await act(() => root.render(React.createElement(InputModality)));
    const input = () => document.documentElement.dataset.input;
    document.dispatchEvent(new KeyboardEvent("keydown", { key: "Tab" }));
    expect(input()).toBe("keyboard");
    document.dispatchEvent(new PointerEvent("pointerdown"));
    expect(input()).toBe("pointer");
    document.dispatchEvent(new KeyboardEvent("keydown", { key: "a" }));
    expect(input()).toBe("pointer");
    await act(() => root.unmount());
  });

  test("the wheel over the sidebar, the table of contents, code and tables is left to them", async () => {
    const { ownScroll } = await import("../app/components/motion");
    document.body.innerHTML = '<aside id="nd-sidebar"><a id="a">x</a></aside><main><pre><code id="c">y</code></pre><p id="p">z</p></main>';
    expect(ownScroll(document.getElementById("a")!)).toBe(true);
    expect(ownScroll(document.getElementById("c")!)).toBe(true);
    expect(ownScroll(document.getElementById("p")!)).toBe(false);
  });
});
