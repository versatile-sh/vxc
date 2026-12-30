import { afterAll, beforeAll, describe, expect, test } from "bun:test";
import { GlobalRegistrator } from "@happy-dom/global-registrator";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { readAcceptance } from "../app/lib/acceptance";
import { take } from "./choices";

beforeAll(() => GlobalRegistrator.register({ width: 1280, height: 800 }));
afterAll(() => GlobalRegistrator.unregister());

const dir = join(import.meta.dir, "../../benchmarks");
const app = join(import.meta.dir, "../app");
const source = (name: string) => readFileSync(join(app, name), "utf8");

const number = (cell: Element | undefined) => Number.parseFloat((cell?.textContent ?? "").replace(/,/g, ""));

async function board(lang: "en" | "pt-br" = "en", data = readAcceptance(dir)) {
  const React = await import("react");
  const { createRoot } = await import("react-dom/client");
  const { act } = await import("react");
  const { MemoryRouter } = await import("react-router");
  const { AcceptanceBoard } = await import("../app/components/acceptance-board");
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  const host = document.createElement("div");
  document.body.append(host);
  const root = createRoot(host);
  await act(() => root.render(React.createElement(MemoryRouter, null, React.createElement(AcceptanceBoard, { data, lang, method: "/docs/method" }))));
  const table = () => host.querySelector<HTMLElement>(".acc-table:not([data-off])")!;
  const heads = () => [...table().querySelectorAll<HTMLElement>("thead th")];
  const buttons = () => [...table().querySelectorAll<HTMLButtonElement>("thead button")];
  const buttonOf = (name: string) => buttons().find((b) => b.textContent === name)!;
  const headOf = (name: string) => buttonOf(name).closest("th")!;
  const rows = () => [...table().querySelectorAll("tbody tr")];
  const cell = (row: Element, key: "repo" | "goFiles" | "peer" | "ours" | "ratio") =>
    key === "repo" ? row.children[0]! : key === "goFiles" ? row.children[1]! : key === "ratio" ? row.children[3]!.querySelector(".bx-big")! : row.querySelector(`.acc-${key}`)!;
  const column = (key: "repo" | "goFiles" | "peer" | "ours" | "ratio") => rows().map((row) => (key === "repo" ? cell(row, key).textContent ?? "" : number(cell(row, key))));
  const click = (name: string) => act(() => buttonOf(name).click());
  const show = (view: string) => act(() => take(host, view));
  const finish = async () => {
    await act(() => root.unmount());
    host.remove();
  };
  return { data, host, heads, buttons, headOf, rows, column, click, show, act, finish };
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
      const { host, finish } = await board(lang, data);
      expect(host.querySelector(".acc-note")?.textContent).toContain(lang === "en" ? "No Go version" : "Nenhuma versão do Go");
      expect(host.textContent).not.toMatch(/±|only on Go \.|só no Go \./);
      await finish();
    });
  }

  test("a missing band is never displayed as a measured zero", async () => {
    const data = measured();
    data.bands.cold.wall = null;
    const { host, finish } = await board("en", data);
    const tip = (view: string) => host.querySelector(`[data-tip="${view}"]`)!.textContent;
    expect(host.querySelector(".acc-note")?.textContent).toContain("Empty caches — /");
    expect(tip("cold")).toContain("No noise band");
    expect(tip("cold")).toContain("How many times faster vxlint was");
    expect(tip("edit")).toContain("±4%");
    expect(host.textContent).not.toContain("±0%");
    await finish();
  });

  test("a missing band keeps the column definition in pt-BR too", async () => {
    const data = measured();
    data.bands.cold.wall = null;
    const { host, finish } = await board("pt-br", data);
    const tip = (view: string) => host.querySelector(`[data-tip="${view}"]`)!.textContent;
    expect(tip("cold")).toContain("Quantas vezes o vxlint foi mais rápido");
    expect(tip("cold")).toContain("Não havia faixa de ruído disponível");
    expect(tip("edit")).toContain("±4%");
    expect(host.textContent).not.toContain("±0%");
    await finish();
  });

  test("starts with the largest repository first, as the data lists them, with the Go files column marked as sorted", async () => {
    const { data, headOf, column, finish } = await board();
    expect(headOf("Go files").getAttribute("aria-sort")).toBe("descending");
    expect(column("repo")).toEqual([...data.rows].sort((a, b) => b.goFiles - a.goFiles).map((row) => row.repo));
    await finish();
  });

  test("turns every column title into a button, at most four columns, and marks no other column as sorted", async () => {
    const { heads, buttons, finish } = await board();
    expect(heads()).toHaveLength(4);
    expect(buttons().map((b) => b.textContent)).toEqual(["Repository", "Go files", "golangci-lint", "vxlint", "Times faster"]);
    expect(heads().filter((th) => th.getAttribute("aria-sort") !== "none")).toHaveLength(1);
    await finish();
  });

  test("reverses the order when the sorted header is clicked again, and the order of equal values stays as it was", async () => {
    const { headOf, column, click, finish } = await board();
    const before = column("goFiles") as number[];
    const repos = column("repo") as string[];
    await click("Go files");
    expect(headOf("Go files").getAttribute("aria-sort")).toBe("ascending");
    expect(column("goFiles")).toEqual([...before].reverse());
    await click("Go files");
    expect(headOf("Go files").getAttribute("aria-sort")).toBe("descending");
    expect(column("goFiles")).toEqual(before);
    expect(column("repo")).toEqual(repos);
    await finish();
  });

  test("sorts the times and the ratios of each view as numbers, the ratios best first and the times shortest first", async () => {
    const { headOf, column, click, show, finish } = await board();
    for (const [view, ratio] of [["Cold", "Times faster"], ["After edit", "Times faster"], ["Rerun", "Times faster"], ["Memory", "Times less memory"]] as const) {
      await show(view);
      await click(ratio);
      const values = column("ratio") as number[];
      expect(values).toEqual([...values].sort((a, b) => (headOf(ratio).getAttribute("aria-sort") === "descending" ? b - a : a - b)));
      for (const [name, key] of [["golangci-lint", "peer"], ["vxlint", "ours"]] as const) {
        await click(name);
        const times = column(key) as number[];
        expect(times).toEqual([...times].sort((a, b) => (headOf(name).getAttribute("aria-sort") === "ascending" ? a - b : b - a)));
      }
    }
    await finish();
  });

  test("sorts the repository names alphabetically and leaves one column marked at a time", async () => {
    const { heads, column, click, finish } = await board();
    await click("Repository");
    const names = column("repo") as string[];
    expect(names).toEqual([...names].sort((a, b) => a.localeCompare(b)));
    expect(heads().filter((th) => th.getAttribute("aria-sort") !== "none")).toHaveLength(1);
    await finish();
  });

  test("says nothing when it loads and announces the new order after a click", async () => {
    const { host, click, finish } = await board();
    const status = () => [...host.querySelectorAll('[role="status"]')].map((node) => node.textContent).join("");
    expect(status()).toBe("");
    await click("Go files");
    expect(status()).toBe("Sorted by Go files, ascending");
    await click("Go files");
    expect(status()).toBe("Sorted by Go files, descending");
    await finish();
  });
});

describe("the notes of the run", () => {
  test("say the noise bands, what was not judged and which repositories carry no ratio", async () => {
    const { data, host, rows, finish } = await board("en", measured());
    expect(host.querySelector(".acc-note")?.textContent).toContain("Not judged: the repositories that ran on Go");
    expect(host.querySelector(".acc-note")?.textContent).toContain("Noise band, wall / CPU / memory");
    expect(host.querySelector("summary .acc-out")?.textContent).toContain("repositories carry no ratio");
    expect(host.querySelector("#acceptance-board")).not.toBeNull();
    expect(rows()).toHaveLength(data.comparable);
    await finish();
  });

  test("count one run as one, and several by their median", async () => {
    const facts = async (waves: number, lang: "en" | "pt-br") => {
      const data = measured();
      const { host, finish } = await board(lang, { ...data, run: { ...data.run, waves } });
      const said = host.querySelector(".acc-facts")!.textContent!;
      await finish();
      return said;
    };
    expect(await facts(1, "en")).toContain("1 run per side");
    expect(await facts(3, "en")).toContain("3 runs per side, median");
    expect(await facts(1, "pt-br")).toContain("1 execução por lado");
    expect(await facts(3, "pt-br")).toContain("3 execuções por lado, mediana");
  });
});

describe("what the columns of the acceptance board mean", () => {
  test("is written under the table with the noise band of the run for each view", async () => {
    const { data, host, finish } = await board("en", measured());
    const tip = (view: string) => host.querySelector(`[data-tip="${view}"]`)!.textContent!;
    expect(tip("cold")).toContain("±3%");
    expect(tip("edit")).toContain("±4%");
    expect(tip("noop")).toContain("±5%");
    expect(tip("mem")).toContain("±6%");
    expect(host.textContent).toContain(data.run.waves === 1 ? "with empty caches: wall time in seconds, one run." : `median of ${data.run.waves} runs`);
    await finish();
  });

  test("is written in Portuguese on the Portuguese page", async () => {
    const { host, finish } = await board("pt-br", measured());
    const text = [...host.querySelectorAll("[data-tip]")].map((node) => node.textContent!);
    expect(text).toHaveLength(4);
    expect(text.every((line) => line.includes("faixa de ruído"))).toBe(true);
    expect(text.join(" ")).not.toMatch(/\bnoise band\b/);
    await finish();
  });
});

describe("the sortable tables", () => {
  test("share one sort: the grid and the board take the header, the order and the click from the same modules", () => {
    for (const name of ["components/acceptance-repos.tsx", "components/grid-table.tsx"]) {
      expect(source(name)).toMatch(/from '\.\/sort-head'/);
    }
    expect(source("components/acceptance-repos.tsx")).toMatch(/import \{[^}]*\bsortBy\b[^}]*\} from '@\/lib\/sort'/);
    expect(source("components/acceptance-repos.tsx")).toMatch(/from '@\/lib\/use-sort'/);
    expect(source("components/bench-grid.tsx")).toMatch(/import \{ nextSort \} from '@\/lib\/sort'/);
    expect(source("lib/grid-model.ts")).toMatch(/import \{[^}]*\bsortBy\b[^}]*\} from '\.\/sort\.ts'/);
  });

  test("keep the aria-sort and the comparison in the shared modules only, so there is no second implementation", () => {
    const own = ["components/sort-head.tsx", "lib/sort.ts"];
    const tables = ["components/acceptance-board.tsx", "components/acceptance-repos.tsx", "components/bench-grid.tsx", "components/grid-table.tsx"];
    for (const file of [...tables, "lib/grid-model.ts"]) {
      expect(source(file)).not.toMatch(/aria-sort|ariaSort|localeCompare/);
    }
    for (const file of tables) expect(source(file)).not.toMatch(/\.sort\(/);
    expect(own.map((file) => /aria-sort|ariaSortOf/.test(source(file)))).toEqual([true, true]);
  });
});
