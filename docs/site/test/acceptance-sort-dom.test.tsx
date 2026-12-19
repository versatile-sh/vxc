import { afterAll, beforeAll, describe, expect, test } from "bun:test";
import { GlobalRegistrator } from "@happy-dom/global-registrator";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { readAcceptance } from "../app/lib/acceptance";

beforeAll(() => GlobalRegistrator.register({ width: 1280, height: 800 }));
afterAll(() => GlobalRegistrator.unregister());

const dir = join(import.meta.dir, "../../benchmarks");
const app = join(import.meta.dir, "../app");
const source = (name: string) => readFileSync(join(app, name), "utf8");

const number = (cell: Element | undefined) => Number.parseFloat((cell?.textContent ?? "").replace(/,/g, ""));

async function board(view: "top" | "all" = "all", lang: "en" | "pt-br" = "en", data = readAcceptance(dir)) {
  const React = await import("react");
  const { createRoot } = await import("react-dom/client");
  const { act } = await import("react");
  const { MemoryRouter } = await import("react-router");
  const { AcceptanceBoard } = await import("../app/components/acceptance-board");
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  const host = document.createElement("div");
  document.body.append(host);
  const root = createRoot(host);
  await act(() => root.render(React.createElement(MemoryRouter, null, React.createElement(AcceptanceBoard, { data, lang, method: "/docs/method", view }))));
  const heads = () => [...host.querySelectorAll<HTMLElement>(".acc-table thead th")];
  const labelOf = (th: Element) => th.querySelector("button")?.textContent ?? "";
  const headOf = (name: string) => heads().find((th) => labelOf(th) === name)!;
  const rows = () => [...host.querySelectorAll(".acc-table tbody tr")];
  const column = (index: number) => rows().map((row) => (index === 0 ? row.children[0]!.textContent ?? "" : number(row.children[index])));
  const click = (name: string) => act(() => headOf(name).querySelector("button")!.click());
  const finish = async () => {
    await act(() => root.unmount());
    host.remove();
  };
  return { data, host, heads, headOf, labelOf, rows, column, click, act, finish };
}

function measured() {
  const data = readAcceptance(dir);
  data.toolchains = { judged: ["1.27.3"], unjudged: ["1.27.4"] };
  data.bands.cold.wall = 0.03;
  data.bands.edit.wall = 0.04;
  data.bands.noop.wall = 0.05;
  data.bands.cold.mem = 0.06;
  return data;
}

describe("the acceptance board", () => {
  for (const lang of ["en", "pt-br"] as const) {
    test(`a run without judged toolchains reports unassessed ratios in ${lang}`, async () => {
      const data = measured();
      data.toolchains.judged = [];
      const { host, finish } = await board("all", lang, data);
      expect(host.querySelector(".acc-note")?.textContent).toContain(lang === "en" ? "No Go version" : "Nenhuma versão do Go");
      expect(host.textContent).not.toMatch(/±|only on Go \.|só no Go \./);
      await finish();
    });
  }

  test("a missing band is never displayed as a measured zero", async () => {
    const data = measured();
    data.bands.cold.wall = null;
    const { host, headOf, finish } = await board("all", "en", data);
    expect(host.querySelector(".acc-note")?.textContent).toContain("Empty caches — /");
    expect(headOf("× empty").textContent).toContain("No noise band");
    expect(headOf("× empty").textContent).toContain("How many times faster vxlint was");
    expect(headOf("× edit").textContent).toContain("±4%");
    expect(host.textContent).not.toContain("±0%");
    await finish();
  });

  test("a missing band keeps the column definition in pt-BR too", async () => {
    const data = measured();
    data.bands.cold.wall = null;
    const { host, headOf, finish } = await board("all", "pt-br", data);
    expect(headOf("× vazio").textContent).toContain("Quantas vezes o vxlint foi mais rápido");
    expect(headOf("× vazio").textContent).toContain("Não havia faixa de ruído disponível");
    expect(headOf("× edição").textContent).toContain("±4%");
    expect(host.textContent).not.toContain("±0%");
    await finish();
  });

  test("starts with the largest repository first, as the data lists them, with the Go files column marked as sorted", async () => {
    const { data, headOf, column, finish } = await board();
    expect(headOf("Go files").getAttribute("aria-sort")).toBe("descending");
    expect(column(0)).toEqual([...data.rows].sort((a, b) => b.goFiles - a.goFiles).map((row) => row.repo));
    await finish();
  });

  test("turns every column header into a button, and marks no other column as sorted", async () => {
    const { heads, finish } = await board();
    expect(heads().map((th) => th.querySelector("button")?.textContent)).toEqual(["Repository", "Go files", "golangci-lint, empty caches", "vxlint, empty caches", "× empty", "× edit", "× rerun", "× memory"]);
    for (const th of heads()) expect(th.querySelector('button[type="button"]')).not.toBeNull();
    expect(heads().filter((th) => th.getAttribute("aria-sort") !== "none")).toHaveLength(1);
    await finish();
  });

  test("reverses the order when the sorted header is clicked again, and the order of equal values stays as it was", async () => {
    const { headOf, column, click, finish } = await board();
    const before = column(1) as number[];
    const repos = column(0) as string[];
    await click("Go files");
    expect(headOf("Go files").getAttribute("aria-sort")).toBe("ascending");
    expect(column(1)).toEqual([...before].reverse());
    await click("Go files");
    expect(headOf("Go files").getAttribute("aria-sort")).toBe("descending");
    expect(column(1)).toEqual(before);
    expect(column(0)).toEqual(repos);
    await finish();
  });

  test("sorts the times and the ratios as numbers, the ratios best first and the times shortest first", async () => {
    const { headOf, column, click, finish } = await board();
    for (const [name, index] of [["× empty", 4], ["× edit", 5], ["× rerun", 6], ["× memory", 7]] as const) {
      await click(name);
      const values = column(index) as number[];
      expect(headOf(name).getAttribute("aria-sort")).toBe("descending");
      expect(values).toEqual([...values].sort((a, b) => b - a));
      await click(name);
      expect(column(index)).toEqual([...values].reverse());
    }
    for (const [name, index] of [["golangci-lint, empty caches", 2], ["vxlint, empty caches", 3]] as const) {
      await click(name);
      const values = column(index) as number[];
      expect(headOf(name).getAttribute("aria-sort")).toBe("ascending");
      expect(values).toEqual([...values].sort((a, b) => a - b));
    }
    await finish();
  });

  test("sorts the repository names alphabetically and leaves one column marked at a time", async () => {
    const { heads, column, click, finish } = await board();
    await click("Repository");
    const names = column(0) as string[];
    expect(names).toEqual([...names].sort((a, b) => a.localeCompare(b)));
    expect(heads().filter((th) => th.getAttribute("aria-sort") !== "none")).toHaveLength(1);
    await finish();
  });

  test("says nothing when it loads and announces the new order after a click", async () => {
    const { host, click, finish } = await board();
    const status = () => [...host.querySelectorAll('[role="status"]')].map((node) => node.textContent).join("");
    expect(status()).toBe("");
    await click("× edit");
    expect(status()).toBe("Sorted by × edit, descending");
    await click("× edit");
    expect(status()).toBe("Sorted by × edit, ascending");
    await finish();
  });
});

const times = (x: number) => `${x.toFixed(1)}×`;

describe("the acceptance board on the landing page", () => {
  test("lists the 33 repositories with the highest ratio with empty caches, the fastest first, and says so with a link to the full table", async () => {
    const { data, host, column, headOf, finish } = await board("top");
    const ratios = (data.rows.map((row) => row.cells.cold.wall.ratio)).sort((a, b) => b - a);
    expect(column(0)).toHaveLength(33);
    expect(column(4)).toEqual(ratios.slice(0, 33).map((r) => Number(r.toFixed(r >= 10 ? 0 : r >= 1.995 ? 1 : 2))));
    expect(headOf("× empty").getAttribute("aria-sort")).toBe("descending");
    const top = host.querySelector(".acc-top")!;
    expect(top.querySelector("span")?.textContent).toBe(`The 33 fastest of ${data.comparable} measured repositories`);
    const link = top.querySelector("a")!;
    expect(link.textContent).toBe(`See all ${data.comparable} (and the ${data.total - data.comparable} without a ratio)`);
    expect(link.getAttribute("href")).toBe("/docs/guide/benchmarks#acceptance-board");
    await finish();
  });

  test("keeps the medians of the summary over every comparable repository, not over the 33 it lists", async () => {
    const { data, host, finish } = await board("top");
    const first = host.querySelector(".acc-summary tbody tr td .acc-median")!;
    const shown = data.rows.map((row) => row.cells.cold.wall.ratio).sort((a, b) => b - a).slice(0, 33);
    const medianOfShown = shown[16]!;
    expect(first.textContent).toBe(`${data.spread.cold.wall.median.toFixed(1)}×`);
    expect(data.spread.cold.wall.median).toBeLessThan(medianOfShown);
    expect(data.rows).toHaveLength(data.comparable);
    await finish();
  });

  test("moves the notes of the run to the full page: no noise-band paragraph and no list of repositories without a ratio on the landing page", async () => {
    const top = await board("top");
    expect(top.host.querySelector(".acc-note")).toBeNull();
    expect(top.host.querySelector(".acc-out")).toBeNull();
    expect(top.host.textContent).not.toContain("Not judged");
    await top.finish();
    const all = await board("all", "en", measured());
    expect(all.host.querySelector(".acc-top")).toBeNull();
    expect(all.host.querySelector(".acc-note")?.textContent).toContain("Not judged: the repositories that ran on Go");
    expect(all.host.querySelector(".acc-note")?.textContent).toContain("Noise band, wall / CPU / memory");
    expect(all.host.querySelector(".acc-out summary")?.textContent).toContain("repositories carry no ratio");
    expect(all.host.querySelector("#acceptance-board")).not.toBeNull();
    expect(all.rows()).toHaveLength(all.data.comparable);
    await all.finish();
  });

  test("sorts within the 33 it lists", async () => {
    const { column, click, headOf, finish } = await board("top");
    await click("Go files");
    expect(column(0)).toHaveLength(33);
    expect(headOf("Go files").getAttribute("aria-sort")).toBe("descending");
    const files = column(1) as number[];
    expect(files).toEqual([...files].sort((a, b) => b - a));
    await finish();
  });
});

describe("the column tips of the acceptance board", () => {
  const eventOn = (target: Element, type: string) => target.dispatchEvent(new window.Event(type, { bubbles: true }));

  test("describe every header with a tooltip the sort button points at, with the noise band of the run in the ratio columns", async () => {
    const { data, heads, finish } = await board("top", "en", measured());
    expect(heads()).toHaveLength(8);
    for (const th of heads()) {
      const tip = th.querySelector('[role="tooltip"]')!;
      expect(th.querySelector("button")!.getAttribute("aria-describedby")).toBe(tip.id);
      expect(tip.textContent!.length).toBeGreaterThan(20);
    }
    const tipOf = (name: string) => heads().find((th) => th.querySelector("button")?.textContent === name)!.querySelector('[role="tooltip"]')!.textContent!;
    expect(tipOf("× empty")).toContain("±3%");
    expect(tipOf("× edit")).toContain("±4%");
    expect(tipOf("× rerun")).toContain("±5%");
    expect(tipOf("× memory")).toContain("±6%");
    expect(tipOf("golangci-lint, empty caches")).toContain(`median of ${data.run.waves} runs`);
    await finish();
  });

  test("open on hover and on keyboard focus, close on Escape, and never swallow the click that sorts", async () => {
    const { headOf, act, column, finish } = await board("top");
    const th = headOf("× edit");
    const host = th.querySelector(".tip-host")!;
    const tip = th.querySelector('[role="tooltip"]')!;
    const button = th.querySelector("button")!;
    expect(tip.hasAttribute("data-open")).toBe(false);
    await act(() => eventOn(host, "pointerover"));
    expect(tip.hasAttribute("data-open")).toBe(true);
    await act(() => document.dispatchEvent(new window.KeyboardEvent("keydown", { key: "Escape", bubbles: true })));
    expect(tip.hasAttribute("data-open")).toBe(false);
    await act(() => eventOn(host, "pointerout"));
    await act(() => button.focus());
    expect(tip.hasAttribute("data-open")).toBe(true);
    await act(() => button.click());
    expect(th.getAttribute("aria-sort")).toBe("descending");
    const edits = column(5) as number[];
    expect(edits).toEqual([...edits].sort((a, b) => b - a));
    expect(tip.hasAttribute("data-open")).toBe(true);
    await finish();
  });

  test("are written in Portuguese on the Portuguese page", async () => {
    const { heads, finish } = await board("top", "pt-br");
    const text = heads().map((th) => th.querySelector('[role="tooltip"]')!.textContent!);
    expect(text.every((line) => line.length > 20)).toBe(true);
    expect(text.slice(4).every((line) => line.includes("faixa de ruído"))).toBe(true);
    expect(text.join(" ")).not.toMatch(/\bnoise band\b/);
    await finish();
  });
});

describe("the sortable tables", () => {
  test("share one sort: the grid and the board take the header, the order and the click from the same modules", () => {
    for (const name of ["components/acceptance-board.tsx", "components/bench-grid.tsx"]) {
      expect(source(name)).toMatch(/from '\.\/sort-head'/);
    }
    expect(source("components/acceptance-board.tsx")).toMatch(/import \{[^}]*\bsortBy\b[^}]*\} from '@\/lib\/sort'/);
    expect(source("components/acceptance-board.tsx")).toMatch(/from '@\/lib\/use-sort'/);
    expect(source("components/bench-grid.tsx")).toMatch(/import \{ nextSort \} from '@\/lib\/sort'/);
    expect(source("lib/grid-model.ts")).toMatch(/import \{[^}]*\bsortBy\b[^}]*\} from '\.\/sort\.ts'/);
  });

  test("keep the aria-sort and the comparison in the shared modules only, so there is no second implementation", () => {
    const own = ["components/sort-head.tsx", "lib/sort.ts"];
    for (const file of ["components/acceptance-board.tsx", "components/bench-grid.tsx", "lib/grid-model.ts"]) {
      expect(source(file)).not.toMatch(/aria-sort|ariaSort|localeCompare/);
    }
    for (const file of ["components/acceptance-board.tsx", "components/bench-grid.tsx"]) expect(source(file)).not.toMatch(/\.sort\(/);
    expect(own.map((file) => /aria-sort|ariaSortOf/.test(source(file)))).toEqual([true, true]);
  });
});
