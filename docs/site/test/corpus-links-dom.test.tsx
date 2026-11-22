import { afterAll, beforeAll, expect, test } from "bun:test";
import { GlobalRegistrator } from "@happy-dom/global-registrator";
import { join } from "node:path";

beforeAll(() => GlobalRegistrator.register({ width: 390, height: 800 }));
afterAll(() => GlobalRegistrator.unregister());

for (const lang of ["en", "pt-br"] as const) {
  test(`a rendered benchmark table links its corpus labels to the pinned repository in ${lang}`, async () => {
    const React = await import("react");
    const { act } = await import("react");
    const { createRoot } = await import("react-dom/client");
    const { buildBench } = await import("../app/lib/bench");
    const { BenchViews } = await import("../app/components/bench-views");
    const { viewsCopy } = await import("../app/lib/bench-copy");
    const { corpusUrl } = await import("../app/lib/corpora");
    (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
    window.matchMedia = ((q: string) => ({ matches: true, media: q })) as typeof window.matchMedia;
    const bench = buildBench(join(import.meta.dir, "../../benchmarks"), lang);
    const host = document.createElement("div");
    document.body.append(host);
    const root = createRoot(host);
    await act(() => root.render(React.createElement(BenchViews, { bench, lang, t: viewsCopy[lang] })));
    const labels = [...host.querySelectorAll<HTMLAnchorElement>("table.metric-table tbody th a.corpus-link")];
    expect(labels.length).toBeGreaterThan(1);
    for (const a of labels) {
      const ref = bench.refs[a.textContent!.trim().split(" ")[0]!]!;
      expect(a.getAttribute("href")).toBe(corpusUrl(ref));
      expect(a.getAttribute("target")).toBe("_blank");
      expect(a.getAttribute("rel")).toBe("noopener noreferrer");
      expect(a.getAttribute("title")).toContain(ref.description[lang]);
      expect(a.querySelector(".sr-only")?.textContent).toMatch(lang === "en" ? /new tab/ : /nova aba/);
    }
    const button = host.querySelector<HTMLAnchorElement>("a.corpus-button")!;
    expect(button.getAttribute("href")).toMatch(/^https:\/\/github\.com\/[^/]+\/[^/]+\/tree\/[0-9a-f]{7,}$/);
    expect(button.getAttribute("target")).toBe("_blank");
    expect(button.querySelector(".corpus-button-path")?.textContent).toMatch(/^github\.com\/[^/]+\/[^@]+@[0-9a-f]{7,9}$/);
    await act(() => root.unmount());
  });
}
