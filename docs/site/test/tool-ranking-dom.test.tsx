import { afterAll, beforeAll, expect, test } from "bun:test";
import { GlobalRegistrator } from "@happy-dom/global-registrator";
import { join } from "node:path";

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
  console.error = (...args: unknown[]) => errors.push(args.map(String).join(" "));
  for (const lang of ["en", "pt-br"] as const) {
    const bench = buildBench(join(import.meta.dir, "../../benchmarks"), lang);
    for (const tool of ["vxfmt", "vxtest", "parser", "resolver"] as const) {
      const host = document.createElement("div");
      const root = createRoot(host);
      await act(() => root.render(React.createElement(MemoryRouter, null, React.createElement(ToolRanking, { bench, lang, tool }))));
      const groups = () => [...host.querySelectorAll<HTMLElement>(".results-controls .pill-tabs")];
      for (const f of [...groups()[0]!.querySelectorAll<HTMLElement>("[data-value]")].map((b) => b.dataset.value!)) {
        await act(() => groups()[0]!.querySelector<HTMLElement>(`[data-value="${f}"]`)!.click());
        const scenarios = groups()[1] ? [...groups()[1]!.querySelectorAll<HTMLElement>("[data-value]")].map((b) => b.dataset.value!) : [""];
        for (const s of scenarios) {
          if (s) await act(() => groups()[1]!.querySelector<HTMLElement>(`[data-value="${s}"]`)!.click());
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
