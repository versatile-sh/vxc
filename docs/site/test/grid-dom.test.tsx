import { afterAll, beforeAll, describe, expect, test } from "bun:test";
import { GlobalRegistrator } from "@happy-dom/global-registrator";
import { join } from "node:path";
import { take } from "./choices";

beforeAll(() => GlobalRegistrator.register({ url: "http://localhost/docs/guide/benchmark-grid", width: 1280, height: 900 }));
afterAll(() => GlobalRegistrator.unregister());

const dir = join(import.meta.dir, "../../benchmarks");

async function mount(lang: "en" | "pt-br", edit?: (rows: import("../app/lib/grid-model").GridRow[]) => import("../app/lib/grid-model").GridRow[], search = "") {
  const React = await import("react");
  const { createRoot } = await import("react-dom/client");
  const { act } = await import("react");
  const { buildBench } = await import("../app/lib/bench");
  const { loadGrid } = await import("../app/lib/grid");
  const { BenchGrid } = await import("../app/components/bench-grid");
  const { GridContext } = await import("../app/components/grid-context");
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  window.matchMedia = ((q: string) => ({ matches: true, media: q })) as typeof window.matchMedia;
  window.history.replaceState(null, "", `/docs/guide/benchmark-grid${search}`);
  const bench = buildBench(dir, lang);
  const grid = loadGrid(bench, dir, () => true);
  const errors: string[] = [];
  const real = console.error;
  console.error = (...args: unknown[]) => void (String(args[0]).includes("not wrapped in act") || errors.push(args.map(String).join(" ")));
  const host = document.createElement("div");
  document.body.append(host);
  const root = createRoot(host, { onUncaughtError: (e) => errors.push(String(e)), onCaughtError: (e) => errors.push(String(e)) });
  await act(() => root.render(React.createElement(GridContext, { value: { grid: edit ? { ...grid, rows: edit(grid.rows) } : grid, bench, lang } }, React.createElement(BenchGrid))));
  return { host, act, grid, errors, done: async () => { await act(() => root.unmount()); console.error = real; host.remove(); } };
}

const labels = (host: HTMLElement) => [...host.querySelectorAll("tbody th.grid-repo .grid-name")].map((x) => x.textContent);

describe("the benchmark grid", () => {
  for (const lang of ["en", "pt-br"] as const) {
    test(`renders its groups, cards, tables and column tips in ${lang} with no error`, async () => {
      const { host, errors, done, grid } = await mount(lang);
      const t = (await import("../app/lib/grid-copy")).gridCopy[lang];
      const groups = [...host.querySelectorAll<HTMLElement>(".grid-group")];
      expect(groups.map((g) => g.dataset.groupKind)).toEqual(["types-unneeded"]);
      expect(groups[0]!.querySelector("h2")?.textContent).toBe(t.groups["types-unneeded"].title);
      const cases = [...host.querySelectorAll<HTMLElement>(".grid-case")];
      expect(cases.map((c) => c.dataset.case)).toEqual(["case-1", "inner-loop"]);
      for (const c of cases) {
        expect(c.querySelector("article h3")?.textContent?.length).toBeGreaterThan(0);
        expect(c.querySelectorAll(".grid-card-cols section").length).toBe(3);
        expect(c.querySelector(".grid-card pre")?.textContent).toContain("no-init");
        expect(c.querySelector(".grid-takeaway")?.textContent).toContain(t.card.takeaway);
      }
      const first = cases[0]!;
      expect(first.querySelectorAll("thead th")).toHaveLength(4);
      for (const th of first.querySelectorAll("thead th")) expect(th.querySelector('button[type="button"]')).not.toBeNull();
      expect(host.textContent).toContain(t.heads.ratio.tip);
      expect(first.querySelectorAll("tbody tr.grid-row").length).toBe(grid.rows.filter((r) => r.case === "case-1").length);
      const link = first.querySelector<HTMLAnchorElement>("tbody th.grid-repo a.corpus-link")!;
      expect(link.href).toMatch(/^https:\/\/github\.com\/.+\/tree\/[0-9a-f]{7,}/);
      expect(link.rel).toContain("noopener");
      expect(errors).toEqual([]);
      await done();
    });
  }

  test("sorts by a column title and flips the direction, aria-sort following", async () => {
    const { host, act, done } = await mount("en");
    const table = host.querySelector<HTMLElement>('[data-case="case-1"] table')!;
    const head = (k: string) => table.querySelector<HTMLElement>(`th[data-k="${k}"]`)!;
    const ratios = () => [...table.querySelectorAll("tbody tr.grid-row")].map((tr) => Number((tr.querySelector(".grid-ratio")?.textContent ?? "0").replace(/[^\d.]/g, "")));
    expect(head("ratio").getAttribute("aria-sort")).toBe("descending");
    const before = ratios();
    expect(before.length).toBeGreaterThan(3);
    await act(() => head("ratio").querySelector("button")!.click());
    expect(head("ratio").getAttribute("aria-sort")).toBe("ascending");
    await act(() => head("corpus").querySelector("button")!.click());
    expect(head("corpus").getAttribute("aria-sort")).toBe("ascending");
    expect(head("ratio").getAttribute("aria-sort")).toBe("none");
    const byRepo = [...table.querySelectorAll("tbody th.grid-repo .grid-name")].map((x) => x.textContent!);
    expect(byRepo).toEqual([...byRepo].sort());
    expect(ratios().length).toBe(before.length);
    await done();
  });

  test("draws a check for equal output, a cross and a dash where findings differ, and a prelim chip", async () => {
    const id = "case-1:etcd:warm:golangci-lint";
    const { host, done } = await mount("en", (rows) => rows.map((r) => (r.id === id ? { ...r, equal_output: false, prelim: true } : r)));
    const first = [...host.querySelectorAll('[data-case="case-1"] tbody tr.grid-row')].find((tr) => tr.querySelector(".grid-name")?.textContent?.startsWith("etcd") && tr.textContent!.includes("Warm"))!;
    expect(first.querySelector(".grid-eq")?.getAttribute("data-equal")).toBe("false");
    expect(first.querySelector(".grid-eq .sr-only")?.textContent).toContain("differ");
    expect(first.querySelector(".grid-eq .grid-chip")?.textContent).toBe("prelim");
    expect([...first.querySelectorAll(".grid-none")].length).toBe(2);
    const ok = [...host.querySelectorAll('[data-equal="true"]')];
    expect(ok.length).toBeGreaterThan(5);
    expect(ok[0]!.querySelector(".sr-only")?.textContent).toContain("same findings");
    await done();
  });

  async function choose(host: HTMLElement, act: typeof import("react").act, group: string, value: string) {
    await act(() => take(host.querySelector(`[data-group="${group}"]`)!, value));
  }

  test("filters by repository and use case, and keeps the page free of empty cases", async () => {
    const { host, act, done } = await mount("en");
    await choose(host, act, "corpus", "cobra");
    expect([...host.querySelectorAll("tbody th.grid-repo .grid-name")].every((x) => x.textContent!.startsWith("cobra"))).toBe(true);
    expect(host.querySelector('[data-case="inner-loop"]')).toBeNull();
    await choose(host, act, "use-case", "Inner loop");
    expect(host.querySelector(".grid-empty")).not.toBeNull();
    await done();
  });

  test("sorts from the list and the column titles, and keeps the choice in the address", async () => {
    const { host, act, done } = await mount("en");
    expect(window.location.search).toBe("");
    await choose(host, act, "sort", "Tool");
    expect(window.location.search).toBe("?sort=tool");
    await act(() => host.querySelector<HTMLElement>('[data-key="latency"]')!.click());
    expect(window.location.search).toBe("?sort=latency");
    await act(() => host.querySelector<HTMLElement>('[data-key="ratio"]')!.click());
    expect(window.location.search).toBe("");
    await act(() => host.querySelector<HTMLElement>('[data-key="ratio"]')!.click());
    expect(window.location.search).toBe("?dir=asc");
    expect(host.querySelector('th[data-k="ratio"]')!.getAttribute("aria-sort")).toBe("ascending");
    await done();
  });

  test("starts from the address, ignoring a value the page does not offer", async () => {
    const { host, grid, done } = await mount("en", undefined, "?scenario=warm&sort=latency&tool=nope");
    const t = (await import("../app/lib/grid-copy")).gridCopy.en;
    const warm = grid.rows.filter((r) => r.mode === "warm").length;
    expect(host.querySelectorAll("tbody tr.grid-row").length).toBe(warm);
    expect(host.querySelector('th[data-k="latency"]')!.getAttribute("aria-sort")).toBe("ascending");
    expect(host.querySelector(".grid-count")!.textContent).toBe(t.sort.count(warm, grid.rows.length));
    await done();
  });

  test("clears the filters from the empty state", async () => {
    const { host, act, done } = await mount("en", undefined, "?repo=cobra&use=inner-loop");
    const empty = host.querySelector<HTMLElement>(".grid-empty")!;
    expect(empty).not.toBeNull();
    await act(() => empty.querySelector<HTMLElement>(".grid-reset")!.click());
    expect(window.location.search).toBe("");
    expect(host.querySelector(".grid-empty")).toBeNull();
    await done();
  });

  test("marks legacy rows and opens a row to its record ids and commit", async () => {
    const { host, act, grid, done } = await mount("en");
    const badges = [...host.querySelectorAll<HTMLElement>(".grid-record")].map((x) => x.dataset.backing);
    expect(new Set(badges)).toEqual(new Set(["legacy"]));
    const row = grid.rows.find((r) => r.use_case === "rules" && r.corpus === "cobra" && r.mode === "warm")!;
    const tr = [...host.querySelectorAll<HTMLElement>("tbody tr.grid-row")].find((x) => x.querySelector(".grid-name")?.textContent?.startsWith("cobra") && x.textContent!.includes("Warm"))!;
    const more = tr.nextElementSibling as HTMLElement;
    expect(more.hasAttribute("data-open")).toBe(false);
    await act(() => tr.querySelector<HTMLElement>(".grid-open")!.click());
    expect(more.hasAttribute("data-open")).toBe(true);
    expect(more.textContent).toContain(row.records.ours!);
    expect(more.textContent).toContain(row.records.peer!);
    expect(more.textContent).toContain("4240f68");
    expect(more.textContent).toContain("legacy record");
    await act(() => tr.querySelector<HTMLElement>(".grid-open")!.click());
    expect(more.hasAttribute("data-open")).toBe(false);
    await done();
  });

  test("shows no savings strip while its basis has no current record", async () => {
    const { host, done } = await mount("en");
    expect(host.querySelector(".grid-strip")).toBeNull();
    await done();
  });
});
