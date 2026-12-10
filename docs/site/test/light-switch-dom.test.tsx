import { afterAll, beforeAll, describe, expect, test } from "bun:test";
import { GlobalRegistrator } from "@happy-dom/global-registrator";

beforeAll(() => {
  GlobalRegistrator.register({ url: "https://vxc.versatile.sh/", width: 1280, height: 800 });
  window.matchMedia = ((q: string) => ({ matches: q.includes("reduce"), media: q, addEventListener() {}, removeEventListener() {} })) as unknown as typeof window.matchMedia;
});
afterAll(() => GlobalRegistrator.unregister());

describe("the light switch", () => {
  describe("on the first page", () => {
    test("leaves the entry animations on", async () => {
      const React = await import("react");
      const { act } = await import("react");
      const { createRoot } = await import("react-dom/client");
      const { createMemoryRouter, RouterProvider } = await import("react-router");
      const { LightSwitch } = await import("../app/components/motion");
      (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
      delete document.documentElement.dataset.navigated;
      const router = createMemoryRouter([{ path: "/", element: React.createElement(LightSwitch) }], { initialEntries: ["/"] });
      const host = document.createElement("div");
      document.body.append(host);
      const root = createRoot(host);
      await act(() => root.render(React.createElement(RouterProvider, { router })));
      expect(document.documentElement.dataset.navigated).toBeUndefined();
      await act(() => root.unmount());
    });
  });

  describe("when a page change starts", () => {
    test("marks the root before the next page renders", async () => {
      const React = await import("react");
      const { act } = await import("react");
      const { createRoot } = await import("react-dom/client");
      const { createMemoryRouter, RouterProvider } = await import("react-router");
      const { LightSwitch } = await import("../app/components/motion");
      (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
      delete document.documentElement.dataset.navigated;
      let release = () => {};
      const router = createMemoryRouter(
        [
          { path: "/", element: React.createElement(LightSwitch) },
          { path: "next", loader: () => new Promise<null>((resolve) => (release = () => resolve(null))), element: React.createElement("p", null, "next") },
        ],
        { initialEntries: ["/"] },
      );
      const host = document.createElement("div");
      document.body.append(host);
      const root = createRoot(host);
      await act(() => root.render(React.createElement(RouterProvider, { router })));
      await act(async () => void router.navigate("/next"));
      expect(router.state.navigation.state).toBe("loading");
      expect(document.documentElement.getAttribute("data-navigated")).toBe("");
      await act(async () => release());
      await act(() => root.unmount());
    });
  });
});
