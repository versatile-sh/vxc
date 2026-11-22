import { expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { buildBench, goFiles } from "../app/lib/bench";
import { speedup } from "../app/lib/bench-model";

const dir = join(import.meta.dir, "../../benchmarks");
const bench = buildBench(dir);
const results = readFileSync(join(dir, "results.md"), "utf8");
const byId = (id: string) => bench.corpora.find((c) => c.id === id)!;

test("every corpus of the published runs is on the grid, in a fixed order", () => {
  expect(bench.corpora.map((c) => c.id)).toEqual(["cobra", "etcd", "hugo", "prometheus", "kubernetes"]);
});

test("the same-work speedups are the ones results.md publishes", () => {
  const golangci = (id: string) => byId(id).groups.find((g) => g.title === "golangci-equal-2026-11-22")!;
  expect(speedup(golangci("cobra"), "warm")!.toFixed(1)).toBe("14.1");
  expect(speedup(golangci("etcd"), "warm")!.toFixed(1)).toBe("23.3");
  expect(speedup(golangci("prometheus"), "warm")!.toFixed(1)).toBe("27.8");
  expect(Math.round(speedup(golangci("prometheus"), "cold")!)).toBe(1962);
});

test("a same-work group pairs vxlint with one baseline that reported the same findings", () => {
  for (const c of bench.corpora)
    for (const g of c.groups.filter((x) => x.kind === "same")) {
      expect(g.rows.filter((r) => r.ours)).toHaveLength(1);
      expect(new Set(g.rows.map((r) => r.findings)).size).toBe(1);
    }
});

test("the Go file counts come from the build-constraint test in results.md", () => {
  for (const [id, n] of Object.entries(goFiles)) expect(results).toContain(`${id} (${n})`);
});
