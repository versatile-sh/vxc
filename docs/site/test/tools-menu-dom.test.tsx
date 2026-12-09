import { afterAll, beforeAll, describe, expect, test } from "bun:test";
import { GlobalRegistrator } from "@happy-dom/global-registrator";

beforeAll(() => GlobalRegistrator.register({ width: 390, height: 800 }));
afterAll(() => GlobalRegistrator.unregister());

async function mount() {
  const React = await import("react");
  const { act } = await import("react");
  const { createRoot } = await import("react-dom/client");
  const { createMemoryRouter, Outlet, RouterProvider } = await import("react-router");
  const { SiteHeader } = await import("../app/components/site-header");
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  const layout = React.createElement(React.Fragment, null, React.createElement(SiteHeader), React.createElement(Outlet));
  const router = createMemoryRouter([{ path: "/", element: layout, children: [{ index: true }, { path: "docs/*" }] }], { initialEntries: ["/"] });
  const host = document.createElement("div");
  document.body.append(host);
  const root = createRoot(host);
  await act(() => root.render(React.createElement(RouterProvider, { router })));
  const click = (el: Element) => act(() => void (el as HTMLElement).click());
  return { host, router, click, unmount: () => act(() => root.unmount()) };
}

describe("the Tools menu of the site header", () => {
  for (const [tool, path] of [["vxlint", "/docs/guide/linter"], ["vxfmt", "/docs/guide/formatter"]] as const) {
    test(`opens the ${tool} docs`, async () => {
      const { host, router, click, unmount } = await mount();
      await click(host.querySelector(".site-nav .tools-menu button")!);
      await click(host.querySelector(`.site-nav .tools-popover a[href="${path}"]`)!);
      expect(router.state.location.pathname).toBe(path);
      await unmount();
    });
  }

  test("labels vxtest as a preview", async () => {
    const { host, click, unmount } = await mount();
    await click(host.querySelector(".site-nav .tools-menu button")!);
    const link = host.querySelector('.site-nav .tools-popover a[href="/docs/guide/test-runner"]');
    expect(link?.querySelector(".status-badge")?.textContent).toBe("Preview");
    await unmount();
  });

  describe("when picked from the phone menu", () => {
    test("navigates and closes the menu", async () => {
      const { host, router, click, unmount } = await mount();
      await click(host.querySelector(".site-menu-button")!);
      expect(host.querySelector(".site-menu")!.hasAttribute("hidden")).toBe(false);
      await click(host.querySelector(".site-menu .tools-menu button")!);
      await click(host.querySelector('.site-menu .tools-popover a[href="/docs/guide/linter"]')!);
      expect(router.state.location.pathname).toBe("/docs/guide/linter");
      expect(host.querySelector(".site-menu")!.hasAttribute("hidden")).toBe(true);
      await unmount();
    });
  });
});
