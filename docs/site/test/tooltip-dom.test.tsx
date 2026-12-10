import { afterAll, beforeAll, describe, expect, test } from "bun:test";
import { GlobalRegistrator } from "@happy-dom/global-registrator";
import { readFileSync } from "node:fs";
import { join } from "node:path";

beforeAll(() => GlobalRegistrator.register({ width: 1000, height: 700 }));
afterAll(() => GlobalRegistrator.unregister());

const css = readFileSync(join(import.meta.dir, "../app/app.css"), "utf8");

async function mount(anchor: { left: number; right: number; top: number; bottom: number }) {
  const React = await import("react");
  const { createRoot } = await import("react-dom/client");
  const { act } = await import("react");
  const { Tooltip } = await import("../app/components/tooltip");
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  const proto = HTMLElement.prototype as unknown as { getBoundingClientRect: () => DOMRect };
  const realRect = proto.getBoundingClientRect;
  const widths = Object.getOwnPropertyDescriptor(HTMLElement.prototype, "offsetWidth");
  const heights = Object.getOwnPropertyDescriptor(HTMLElement.prototype, "offsetHeight");
  proto.getBoundingClientRect = function (this: HTMLElement) {
    return this.classList.contains("tip-host") ? ({ ...anchor, width: anchor.right - anchor.left, height: anchor.bottom - anchor.top, x: anchor.left, y: anchor.top, toJSON: () => ({}) } as DOMRect) : realRect.call(this);
  };
  Object.defineProperty(HTMLElement.prototype, "offsetWidth", { configurable: true, get: () => 200 });
  Object.defineProperty(HTMLElement.prototype, "offsetHeight", { configurable: true, get: () => 60 });
  const host = document.createElement("div");
  document.body.append(host);
  const root = createRoot(host);
  await act(() => root.render(React.createElement(Tooltip, { text: "Short words", children: (describedBy: string) => React.createElement("button", { type: "button", "aria-describedby": describedBy }, "Go") })));
  const wrap = host.querySelector(".tip-host")!;
  const tip = host.querySelector<HTMLElement>('[role="tooltip"]')!;
  const open = () => act(() => wrap.dispatchEvent(new window.Event("pointerover", { bubbles: true })));
  const finish = async () => {
    await act(() => root.unmount());
    host.remove();
    proto.getBoundingClientRect = realRect;
    if (widths) Object.defineProperty(HTMLElement.prototype, "offsetWidth", widths);
    if (heights) Object.defineProperty(HTMLElement.prototype, "offsetHeight", heights);
  };
  return { host, wrap, tip, open, act, finish };
}

describe("the tooltip", () => {
  test("names itself to the control it wraps and stays closed until the pointer or focus arrives", async () => {
    const { host, tip, finish } = await mount({ left: 400, right: 440, top: 100, bottom: 120 });
    expect(host.querySelector("button")!.getAttribute("aria-describedby")).toBe(tip.id);
    expect(tip.hasAttribute("data-open")).toBe(false);
    await finish();
  });

  test("opens below the control, centred on it, with its arrow on the control", async () => {
    const { tip, open, finish } = await mount({ left: 400, right: 440, top: 100, bottom: 120 });
    await open();
    expect(tip.dataset.side).toBe("bottom");
    expect(tip.style.top).toBe("128px");
    expect(tip.style.left).toBe("320px");
    expect(tip.style.getPropertyValue("--arrow")).toBe("100px");
    await finish();
  });

  test("stays inside the screen at the right edge and keeps the arrow on the control", async () => {
    const { tip, open, finish } = await mount({ left: 940, right: 980, top: 100, bottom: 120 });
    await open();
    expect(tip.style.left).toBe("792px");
    expect(tip.style.getPropertyValue("--arrow")).toBe("168px");
    await finish();
  });

  test("stays inside the screen at the left edge", async () => {
    const { tip, open, finish } = await mount({ left: 0, right: 30, top: 100, bottom: 120 });
    await open();
    expect(tip.style.left).toBe("8px");
    await finish();
  });

  test("flips above the control when there is no room below", async () => {
    const { tip, open, finish } = await mount({ left: 400, right: 440, top: 640, bottom: 660 });
    await open();
    expect(tip.dataset.side).toBe("top");
    expect(tip.style.top).toBe("572px");
    await finish();
  });

  test("never takes the pointer, so it cannot block a click, and moves with transform and opacity only", () => {
    const block = css.match(/\.tip \{[^}]*\}/)![0];
    expect(block).toMatch(/pointer-events: none/);
    expect(block).toMatch(/transition:\s*opacity[^;]*,\s*translate[^;]*,\s*visibility/);
    expect(block).toMatch(/max-width: min\(17\.5rem/);
    expect(css).toMatch(/@media \(prefers-reduced-motion: reduce\) \{[^]*?\.tip,/);
  });
});
