import { afterAll, beforeAll, describe, expect, test } from "bun:test";
import { GlobalRegistrator } from "@happy-dom/global-registrator";
import { join } from "node:path";
import { choicesOf, take } from "./choices";

beforeAll(() => GlobalRegistrator.register({ width: 390, height: 800 }));
afterAll(() => GlobalRegistrator.unregister());

const dir = join(import.meta.dir, "../../benchmarks");

describe("the cases view", () => {
  for (const lang of ["en", "pt-br"] as const) {
    test(`renders every case × scenario × repository in ${lang} without an error or a duplicate key`, async () => {
      const React = await import("react");
      const { createRoot } = await import("react-dom/client");
      const { act } = await import("react");
      const { buildBench } = await import("../app/lib/bench");
      const { CasesView } = await import("../app/components/cases-view");
      (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
      window.matchMedia = ((q: string) => ({ matches: true, media: q })) as typeof window.matchMedia;
      const errors: string[] = [];
      const real = console.error;
      console.error = (...args: unknown[]) => void (String(args[0]).includes("not wrapped in act") || errors.push(args.map(String).join(" ")));
      const bench = buildBench(dir, lang);
      const host = document.createElement("div");
      document.body.append(host);
      const root = createRoot(host, { onUncaughtError: (e) => errors.push(String(e)), onCaughtError: (e) => errors.push(String(e)) });
      await act(() => root.render(React.createElement(CasesView, { bench, lang })));
      const group = (name: string) => host.querySelector<HTMLElement>(`[data-group="${name}"]`);
      const values = (name: string) => choicesOf(group(name));
      const pick = (name: string, value: string) => act(() => take(group(name)!, value));
      const cases = values("case");
      expect(cases.length).toBe(bench.cases.length);
      expect(cases.map((c) => c.split(":")[0])).toEqual(cases.map((_, i) => `${lang === "en" ? "Case" : "Caso"} ${i + 1}`));
      let seen = 0;
      for (const c of cases) {
        await pick("case", c);
        const scenarios = values("scenario");
        for (const s of scenarios.length ? scenarios : [""]) {
          if (s) await pick("scenario", s);
          const corpora = values("corpus");
          expect(corpora[0]).toBe(lang === "en" ? "All" : "Todos");
          for (const corpus of corpora) {
            await pick("corpus", corpus);
            expect(host.querySelector(".case-description")?.textContent?.length).toBeGreaterThan(0);
            expect(host.querySelectorAll(".case-rows li, .case-pending li").length).toBeGreaterThan(0);
            seen++;
          }
        }
      }
      await act(() => root.unmount());
      console.error = real;
      expect(errors).toEqual([]);
      expect(seen).toBeGreaterThan(cases.length);
    }, 60_000);
  }
});

describe("a section boundary", () => {
  test("shows a notice in place of a widget that throws and keeps its siblings", async () => {
    const React = await import("react");
    const { createRoot } = await import("react-dom/client");
    const { act } = await import("react");
    const { SectionBoundary } = await import("../app/components/boundary");
    const real = console.error;
    console.error = () => {};
    const Broken = () => {
      throw new Error("bad data");
    };
    const host = document.createElement("div");
    const root = createRoot(host);
    await act(() => root.render(React.createElement("div", null, React.createElement(SectionBoundary, { lang: "en" }, React.createElement(Broken)), React.createElement("p", { id: "sibling" }, "still here"))));
    console.error = real;
    expect(host.querySelector(".section-failed")?.textContent).toContain("could not be shown");
    expect(host.querySelector("#sibling")?.textContent).toBe("still here");
    await act(() => root.unmount());
  });
});
