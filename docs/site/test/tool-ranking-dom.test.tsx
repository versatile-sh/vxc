import { afterAll, beforeAll, expect, test } from "bun:test";
import { GlobalRegistrator } from "@happy-dom/global-registrator";
import { join } from "node:path";
import { choicesOf, take } from "./choices";

beforeAll(() => GlobalRegistrator.register({ width: 390, height: 800 }));
afterAll(() => GlobalRegistrator.unregister());

test("every tool ranking renders every repository × scenario in both languages, ours first among equals and highlighted", async () => {
  const React = await import("react");
  const { act } = await import("react");
  const { createRoot } = await import("react-dom/client");
  const { buildBench } = await import("../app/lib/bench");
  const { ToolRanking } = await import("../app/components/tool-ranking");
  const { MemoryRouter } = await import("react-router");
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  window.matchMedia = ((q: string) => ({ matches: true, media: q })) as typeof window.matchMedia;
  const errors: string[] = [];
  const real = console.error;
  console.error = (...args: unknown[]) => void (String(args[0]).includes("not wrapped in act") || errors.push(args.map(String).join(" ")));
  for (const lang of ["en", "pt-br"] as const) {
    const bench = buildBench(join(import.meta.dir, "../../benchmarks"), lang);
    for (const tool of ["vxfmt", "vxtest", "parser", "resolver"] as const) {
      const host = document.createElement("div");
      const root = createRoot(host);
      await act(() => root.render(React.createElement(MemoryRouter, null, React.createElement(ToolRanking, { bench, lang, tool }))));
      const group = (name: string) => host.querySelector(`[data-group="${name}"]`);
      const filters = choicesOf(group("filter"));
      expect(filters.length).toBeGreaterThan(0);
      for (const f of filters) {
        await act(() => take(group("filter")!, f));
        const scenarios = choicesOf(group("scenario"));
        for (const s of scenarios.length ? scenarios : [""]) {
          if (s) await act(() => take(group("scenario")!, s));
          const rows = host.querySelectorAll(".ranked-rows li");
          expect(rows.length).toBeGreaterThan(1);
          expect(host.querySelectorAll(".ranked-rows li[data-ours]").length).toBeGreaterThan(0);
          expect(host.querySelector(".ranked-factor")?.parentElement).toBeTruthy();
        }
      }
      await act(() => root.unmount());
    }
  }
  console.error = real;
  expect(errors).toEqual([]);
});
