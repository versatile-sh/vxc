import { afterAll, beforeAll, describe, expect, test } from "bun:test";
import { GlobalRegistrator } from "@happy-dom/global-registrator";

let views = 0;
let reduced = false;

beforeAll(() => {
  GlobalRegistrator.register({ url: "https://vxc.versatile.sh/", width: 1280, height: 800 });
  window.matchMedia = ((q: string) => ({ matches: reduced && q.includes("reduce"), media: q, addEventListener() {}, removeEventListener() {} })) as unknown as typeof window.matchMedia;
  (document as { startViewTransition?: unknown }).startViewTransition = (update?: () => void) => {
    views++;
    update?.();
    return { ready: Promise.resolve(), finished: Promise.resolve(), updateCallbackDone: Promise.resolve(), skipTransition() {} };
  };
});
afterAll(() => GlobalRegistrator.unregister());

async function mount() {
  const React = await import("react");
  const { act } = await import("react");
  const { createRoot } = await import("react-dom/client");
  const { createMemoryRouter, RouterProvider } = await import("react-router");
  const { AnchorScroll, PageTransitions } = await import("../app/components/motion");
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  const page = React.createElement(
    React.Fragment,
    null,
    React.createElement(AnchorScroll),
    React.createElement(PageTransitions),
    React.createElement("a", { id: "to-tools", href: "#tools" }, "tools"),
    React.createElement("a", { id: "to-top", href: "#top" }, "top"),
    React.createElement("a", { id: "to-guide", href: "/docs/guide/linter" }, "guide"),
    React.createElement("section", { id: "tools" }, "tools"),
  );
  const router = createMemoryRouter([{ path: "/", element: page }, { path: "docs/*", element: null }], { initialEntries: ["/"] });
  const placed: { target: unknown; options: unknown }[] = [];
  const tops: unknown[] = [];
  const original = { scrollIntoView: Element.prototype.scrollIntoView, scrollTo: window.scrollTo };
  Element.prototype.scrollIntoView = function (this: Element, options?: unknown) {
    placed.push({ target: this, options });
  } as typeof Element.prototype.scrollIntoView;
  window.scrollTo = ((options: unknown) => void tops.push(options)) as typeof window.scrollTo;
  let navigations = 0;
  router.subscribe(() => navigations++);
  const host = document.createElement("div");
  document.body.append(host);
  const root = createRoot(host);
  await act(() => root.render(React.createElement(RouterProvider, { router })));
  const click = async (selector: string) => {
    const event = new MouseEvent("click", { bubbles: true, cancelable: true, button: 0, detail: 1 });
    await act(() => void host.querySelector(selector)!.dispatchEvent(event));
    return event;
  };
  return {
    host,
    placed,
    tops,
    click,
    count: () => ({ navigations, views }),
    unmount: async () => {
      Element.prototype.scrollIntoView = original.scrollIntoView;
      window.scrollTo = original.scrollTo;
      await act(() => root.unmount());
    },
  };
}

describe("a link to a place of the same page", () => {
  test("scrolls once to its target, smoothly, with no navigation and no view transition", async () => {
    reduced = false;
    const { host, placed, click, count, unmount } = await mount();
    views = 0;
    const event = await click("#to-tools");
    expect(event.defaultPrevented).toBe(true);
    expect(placed).toHaveLength(1);
    expect(placed[0]!.target).toBe(host.querySelector("#tools"));
    expect(placed[0]!.options).toEqual({ behavior: "smooth", block: "start" });
    expect(count()).toEqual({ navigations: 0, views: 0 });
    expect(window.location.hash).toBe("#tools");
    await unmount();
  });

  test("under reduced motion scrolls at once", async () => {
    reduced = true;
    const { placed, click, unmount } = await mount();
    await click("#to-tools");
    expect(placed[0]!.options).toEqual({ behavior: "auto", block: "start" });
    reduced = false;
    await unmount();
  });

  test("with #top scrolls the page to its top", async () => {
    reduced = false;
    const { tops, placed, click, unmount } = await mount();
    await click("#to-top");
    expect(tops).toEqual([{ top: 0, behavior: "smooth" }]);
    expect(placed).toHaveLength(0);
    await unmount();
  });
});

describe("a link to another page of the site", () => {
  test("still opens as an iris", async () => {
    const { act } = await import("react");
    reduced = false;
    const { click, count, unmount } = await mount();
    views = 0;
    const event = await click("#to-guide");
    expect(event.defaultPrevented).toBe(true);
    expect(count().views).toBe(1);
    await act(async () => {});
    await unmount();
  });
});
