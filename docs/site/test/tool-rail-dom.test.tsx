import { afterAll, beforeAll, describe, expect, test } from "bun:test";
import { GlobalRegistrator } from "@happy-dom/global-registrator";

type Observed = (entries: { isIntersecting: boolean; target: Element; boundingClientRect: { top: number } }[]) => void;

let seen: Observed | null = null;
let views = 0;

beforeAll(() => {
  GlobalRegistrator.register({ url: "https://vxc.versatile.sh/", width: 1280, height: 800 });
  window.matchMedia = ((q: string) => ({ matches: false, media: q, addEventListener() {}, removeEventListener() {} })) as unknown as typeof window.matchMedia;
  (globalThis as { IntersectionObserver?: unknown }).IntersectionObserver = class {
    constructor(callback: Observed) {
      seen = callback;
    }
    observe() {}
    unobserve() {}
    disconnect() {}
  };
  (document as { startViewTransition?: unknown }).startViewTransition = (update?: () => void) => {
    views++;
    update?.();
    return { ready: Promise.resolve(), finished: Promise.resolve(), updateCallbackDone: Promise.resolve(), skipTransition() {} };
  };
});
afterAll(() => GlobalRegistrator.unregister());

const copy = { rail: "Tools", same: "Same output as", guide: "Guide", bench: "Benchmarks", cpu: "CPU", cpuUnit: "s" };
const tools = [
  { id: "vxlint", name: "vxlint", what: "Linter", href: "/docs/guide/linter" },
  { id: "vxfmt", name: "vxfmt", what: "Formatter", href: "/docs/guide/formatter" },
];

async function mount() {
  const React = await import("react");
  const { act } = await import("react");
  const { createRoot } = await import("react-dom/client");
  const { createMemoryRouter, RouterProvider } = await import("react-router");
  const Lenis = (await import("lenis")).default;
  const { PageTransitions, SmoothScroll } = await import("../app/components/motion");
  const { ToolTiles } = await import("../app/components/tool-tiles");
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  const page = React.createElement(React.Fragment, null, React.createElement(SmoothScroll), React.createElement(PageTransitions), React.createElement(ToolTiles, { tools, race: [], verdicts: [], lang: "en", p: "", t: copy }));
  const router = createMemoryRouter([{ path: "/", element: page }, { path: "docs/*", element: null }], { initialEntries: ["/"] });
  const scrolls: unknown[][] = [];
  const original = Lenis.prototype.scrollTo;
  Lenis.prototype.scrollTo = function (...args: unknown[]) {
    scrolls.push(args);
  } as typeof Lenis.prototype.scrollTo;
  let navigations = 0;
  router.subscribe(() => navigations++);
  const host = document.createElement("div");
  document.body.append(host);
  const root = createRoot(host);
  await act(() => root.render(React.createElement(RouterProvider, { router })));
  const click = async (el: Element) => {
    const event = new MouseEvent("click", { bubbles: true, cancelable: true, button: 0, detail: 1 });
    await act(() => void el.dispatchEvent(event));
    return event;
  };
  const current = () => [...host.querySelectorAll(".kit-rail a[aria-current]")].map((a) => a.textContent);
  const intersect = (id: string) => act(() => seen!([{ isIntersecting: true, target: host.querySelector(`#tool-${id}`)!, boundingClientRect: { top: 0 } }]));
  return {
    host,
    scrolls,
    click,
    current,
    intersect,
    count: () => ({ navigations, views }),
    unmount: async () => {
      Lenis.prototype.scrollTo = original;
      await act(() => root.unmount());
    },
  };
}

describe("the tool rail of the landing page", () => {
  test("one click scrolls once to its tile, with no navigation and no view transition", async () => {
    const { host, scrolls, click, count, unmount } = await mount();
    views = 0;
    const event = await click(host.querySelector('.kit-rail a[href="#tool-vxfmt"]')!);
    expect(event.defaultPrevented).toBe(true);
    expect(scrolls).toHaveLength(1);
    expect(scrolls[0]![0]).toBe(host.querySelector("#tool-vxfmt"));
    expect(count()).toEqual({ navigations: 0, views: 0 });
    expect(window.location.hash).toBe("#tool-vxfmt");
    await unmount();
  });

  test("keeps the clicked tool current while the scroll passes the tiles between", async () => {
    const { host, click, current, intersect, unmount } = await mount();
    await intersect("vxlint");
    expect(current()).toEqual(["vxlint"]);
    await click(host.querySelector('.kit-rail a[href="#tool-vxfmt"]')!);
    expect(current()).toEqual(["vxfmt"]);
    await intersect("vxlint");
    expect(current()).toEqual(["vxfmt"]);
    await intersect("vxfmt");
    await intersect("vxlint");
    expect(current()).toEqual(["vxlint"]);
    await unmount();
  });

  test("lists only the tools the page is given", async () => {
    const { host, unmount } = await mount();
    expect([...host.querySelectorAll(".kit-rail a")].map((a) => a.textContent)).toEqual(["vxlint", "vxfmt"]);
    expect(host.querySelectorAll(".kit-tile")).toHaveLength(2);
    await unmount();
  });
});

describe("a link to another page of the site", () => {
  test("still opens as an iris", async () => {
    const { act } = await import("react");
    const { host, click, count, unmount } = await mount();
    const link = document.createElement("a");
    link.setAttribute("href", "/docs/guide/linter");
    host.append(link);
    views = 0;
    const event = await click(link);
    expect(event.defaultPrevented).toBe(true);
    expect(count().views).toBe(1);
    await act(async () => {});
    await unmount();
  });
});
