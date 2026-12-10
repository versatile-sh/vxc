import { afterAll, beforeAll, beforeEach, describe, expect, test } from "bun:test";
import { GlobalRegistrator } from "@happy-dom/global-registrator";

beforeAll(() => GlobalRegistrator.register({ url: "https://vxc.versatile.sh/docs/guide", width: 1280, height: 800 }));
afterAll(() => GlobalRegistrator.unregister());

function motion(reduced: boolean) {
  const noop = () => {};
  window.matchMedia = ((q: string) => ({ matches: reduced && q.includes("reduce"), media: q, addListener: noop, removeListener: noop, addEventListener: noop, removeEventListener: noop })) as unknown as typeof window.matchMedia;
}

describe("the iris", () => {
  describe("pointOf", () => {
    test("is the pointer for a pointer click and the middle of the box for a key press", async () => {
      const { pointOf } = await import("../app/lib/iris");
      const box = { getBoundingClientRect: () => ({ left: 100, top: 10, width: 40, height: 20 }) } as Element;
      expect(pointOf(new MouseEvent("click", { detail: 1, clientX: 7, clientY: 9 }), box)).toEqual({ x: 7, y: 9 });
      expect(pointOf(new MouseEvent("click", { detail: 0 }), box)).toEqual({ x: 120, y: 20 });
      expect(pointOf(new MouseEvent("click", { detail: 1, clientX: 0, clientY: 0 }), box)).toEqual({ x: 120, y: 20 });
    });
  });

  describe("revealSwap", () => {
    beforeEach(() => document.documentElement.classList.remove("theme-swap"));

    test("opens the new theme as a circle from the exact click point, with element transitions off until it finishes", async () => {
      const { revealSwap } = await import("../app/lib/iris");
      motion(false);
      let finish = () => {};
      const seen: string[] = [];
      const opened: { frames: unknown; options: unknown }[] = [];
      document.documentElement.animate = ((frames: unknown, options: unknown) => {
        opened.push({ frames, options });
        return {} as Animation;
      }) as typeof document.documentElement.animate;
      document.startViewTransition = ((update: () => void) => {
        seen.push(`swap-class ${document.documentElement.classList.contains("theme-swap")}`);
        update();
        return { ready: Promise.resolve(), finished: new Promise<void>((resolve) => (finish = resolve)) };
      }) as typeof document.startViewTransition;
      revealSwap({ x: 10, y: 20 }, () => seen.push("swapped"));
      expect(seen).toEqual(["swap-class true", "swapped"]);
      await Promise.resolve();
      expect(opened).toHaveLength(1);
      expect((opened[0]!.frames as { clipPath: string[] }).clipPath[0]).toBe("circle(0px at 10px 20px)");
      expect((opened[0]!.options as { pseudoElement: string }).pseudoElement).toBe("::view-transition-new(root)");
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

  describe("the theme toggle", () => {
    type Mounted = { button: HTMLButtonElement; thumb: Element; unmount: () => Promise<void> };

    async function mount(): Promise<Mounted> {
      const React = await import("react");
      const { act } = await import("react");
      const { createRoot } = await import("react-dom/client");
      const { ThemeProvider } = await import("next-themes");
      const { ThemeToggle } = await import("../app/components/theme-toggle");
      (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
      localStorage.clear();
      document.documentElement.className = "light";
      document.documentElement.removeAttribute("style");
      document.body.innerHTML = "";
      const host = document.createElement("div");
      document.body.append(host);
      const root = createRoot(host);
      await act(() => root.render(React.createElement(ThemeProvider, { attribute: "class", defaultTheme: "light", enableSystem: false }, React.createElement(ThemeToggle, { label: "Theme" }))));
      const button = host.querySelector<HTMLButtonElement>("[data-theme-toggle]")!;
      return { button, thumb: button.querySelector("[data-thumb]")!, unmount: async () => { await act(() => root.unmount()); } };
    }

    function record(): string[] {
      const calls: string[] = [];
      document.documentElement.animate = ((frames: { clipPath: string[] }) => {
        calls.push(frames.clipPath.join(" -> "));
        return {} as Animation;
      }) as unknown as typeof document.documentElement.animate;
      document.startViewTransition = ((update: () => void) => {
        calls.push("start");
        update();
        return { ready: Promise.resolve(), finished: Promise.resolve() };
      }) as typeof document.startViewTransition;
      return calls;
    }

    test("a click opens the iris at the pointer, growing from it once the transition is ready", async () => {
      motion(false);
      const calls = record();
      const { button, unmount } = await mount();
      const { act } = await import("react");
      await act(async () => {
        button.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true, detail: 1, clientX: 321, clientY: 123 }));
      });
      const r = Math.hypot(Math.max(321, 1280 - 321), Math.max(123, 800 - 123)) * 1.25;
      expect(calls).toEqual(["start", `circle(0px at 321px 123px) -> circle(${r}px at 321px 123px)`]);
      await unmount();
    });

    test("a key press opens the iris at the middle of the toggle", async () => {
      motion(false);
      const calls = record();
      const { button, unmount } = await mount();
      const { act } = await import("react");
      button.getBoundingClientRect = () => ({ left: 1000, top: 20, width: 80, height: 40 }) as DOMRect;
      await act(async () => {
        button.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true, detail: 0 }));
      });
      expect(calls[0]).toBe("start");
      expect(calls[1]).toMatch(/^circle\(0px at 1040px 40px\) -> circle\([\d.]+px at 1040px 40px\)$/);
      await unmount();
    });

    test("the thumb is the same node after the swap and its state follows the theme", async () => {
      motion(false);
      record();
      const { button, thumb, unmount } = await mount();
      const { act } = await import("react");
      const root = document.documentElement;
      expect(root.classList.contains("dark")).toBe(false);
      await act(async () => {
        button.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true, detail: 1, clientX: 5, clientY: 5 }));
      });
      expect(root.classList.contains("dark")).toBe(true);
      expect(button.querySelector("[data-thumb]")).toBe(thumb);
      expect(thumb.isConnected).toBe(true);
      await act(async () => {
        button.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true, detail: 1, clientX: 5, clientY: 5 }));
      });
      expect(root.classList.contains("dark")).toBe(false);
      expect(button.querySelector("[data-thumb]")).toBe(thumb);
      await unmount();
    });

    test("under reduced motion the theme switches at once with no view transition", async () => {
      motion(true);
      const calls = record();
      const { button, unmount } = await mount();
      const { act } = await import("react");
      await act(async () => {
        button.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true, detail: 1, clientX: 5, clientY: 5 }));
      });
      expect(calls).toEqual([]);
      expect(document.documentElement.classList.contains("dark")).toBe(true);
      await unmount();
    });

    test("without the view transition API the theme switches at once", async () => {
      motion(false);
      const { button, unmount } = await mount();
      const { act } = await import("react");
      (document as { startViewTransition?: unknown }).startViewTransition = undefined;
      await act(async () => {
        button.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true, detail: 1, clientX: 5, clientY: 5 }));
      });
      expect(document.documentElement.classList.contains("dark")).toBe(true);
      await unmount();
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
});
