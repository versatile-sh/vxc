import { afterAll, beforeAll, expect, test } from "bun:test";
import { GlobalRegistrator } from "@happy-dom/global-registrator";
import { renderToString } from "react-dom/server";
import { createMemoryRouter, RouterProvider } from "react-router";
import { RootProvider } from "fumadocs-ui/provider/react-router";
import { i18nProvider } from "fumadocs-ui/i18n";
import { translations } from "../app/lib/layout.shared";
import { prefix } from "../app/lib/i18n";
import { isToolListed, isToolShown } from "../src/visibility";
import { buildBench } from "../app/lib/bench";
import { buildRace, buildSavings } from "../app/lib/race";
import { readAcceptance } from "../app/lib/acceptance";
import { viewsCopy } from "../app/lib/bench-copy";
import { ui } from "../app/lib/ui";
import { BenchViews } from "../app/components/bench-views";
import { ToolCards } from "../app/components/tool-cards";
import { ParityTable } from "../app/components/parity-table";
import { HeroRace } from "../app/components/hero-race";
import { CorpusText } from "../app/components/corpus-link";
import Home, { loader } from "../app/routes/home";

beforeAll(() => GlobalRegistrator.register());
afterAll(() => GlobalRegistrator.unregister());

function render(data: ReturnType<typeof loader>) {
  const { lang, bench, race } = data;
  const t = ui[lang];
  const p = prefix(lang);
  const tools = t.tools.filter((tool) => isToolShown(tool.id));
  const family = t.family.items.filter((item) => item.id === "versatile" || isToolListed(item.id));
  const views = {
    home: <Home loaderData={data} />,
    benchmarks: <BenchViews bench={bench} lang={lang} t={viewsCopy[lang]} />,
    cards: <ToolCards tools={tools} family={family} verdicts={bench.verdicts} lang={lang} p={p} t={{ ...t.suite, more: t.family.more, preview: t.status.preview }} />,
    parity: <ParityTable verdicts={bench.verdicts} refs={bench.refs} lang={lang} t={t.parity} />,
    race: <HeroRace tabs={race} refs={bench.refs} lang={lang} method={`${p}/docs/guide/benchmarks`} grid={`${p}/docs/guide/benchmark-grid`} />,
    corpus: <CorpusText refs={bench.refs} lang={lang} text={t.how.output} />,
  };
  return Object.fromEntries(Object.entries(views).map(([name, view]) => {
    const element = <RootProvider i18n={i18nProvider(translations, lang)}>{view}</RootProvider>;
    const router = createMemoryRouter([{ path: ":lang?", element }], { initialEntries: [p || "/"] });
    return [name, renderToString(<RouterProvider router={router} />)];
  }));
}

async function panels({ lang, bench }: ReturnType<typeof loader>) {
  const { act } = await import("react");
  const { createRoot } = await import("react-dom/client");
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  const host = document.createElement("div");
  document.body.append(host);
  const root = createRoot(host);
  const element = <BenchViews bench={bench} lang={lang} t={viewsCopy[lang]} />;
  const router = createMemoryRouter([{ path: ":lang?", element }], { initialEntries: [prefix(lang) || "/"] });
  try {
    await act(() => root.render(<RouterProvider router={router} />));
    const tabs = [...host.querySelectorAll<HTMLButtonElement>('.bench-views > [role="tablist"] > button')];
    expect(tabs.map((tab) => tab.dataset.value)).toEqual(["overview", "results", "evolution", "proofs", "hood", "market"]);
    const html = [];
    for (const tab of tabs) {
      await act(() => tab.click());
      const panel = host.querySelector(".views-panel")!;
      expect(panel.getAttribute("aria-label")).toBe(tab.textContent);
      expect(panel.childElementCount).toBeGreaterThan(0);
      expect(host.querySelector(".section-failed")).toBeNull();
      html.push(panel.innerHTML);
    }
    return html;
  } finally {
    await act(() => root.unmount());
    host.remove();
    router.dispose();
  }
}

for (const lang of ["en", "pt-br"] as const) {
  test(`the smaller ${lang} home payload renders the same page and benchmark children`, async () => {
    const data = loader({ params: { lang: lang === "en" ? undefined : lang } });
    const full = { lang, bench: buildBench(undefined, lang), race: buildRace(undefined, lang), savings: buildSavings(undefined, lang), acceptance: readAcceptance() };
    expect(full).toMatchObject(data);
    const before = render(full);
    const after = render(data);
    for (const [name, html] of Object.entries(before)) {
      expect(html.length, name).toBeGreaterThan(0);
      expect(after[name], name).toBe(html);
    }
    expect(await panels(data)).toEqual(await panels(full));
    expect(JSON.stringify(data).length).toBeLessThan(JSON.stringify(full).length);
  });
}
