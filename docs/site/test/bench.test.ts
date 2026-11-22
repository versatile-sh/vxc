import { describe, expect, test } from "bun:test";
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

describe("the per-tool rankings", () => {
  const entry = (tool: keyof typeof bench.ranks, filter: string, scenario: string, label: string, setup?: string) =>
    bench.ranks[tool].tables.find((t) => t.filter === filter && t.scenario === scenario)!.entries.find((e) => e.label === label && (setup === undefined || e.setup === setup))!;

  test("vxfmt: five profiles on five repositories in three scenarios, factors as results.md prints them", () => {
    expect(bench.ranks.vxfmt.filters).toEqual(["cobra", "etcd", "prometheus", "hugo", "kubernetes"]);
    expect(bench.ranks.vxfmt.tables.length).toBe(15);
    expect(entry("vxfmt", "etcd", "warm", "goimports").factor).toBe(10.7);
    expect(entry("vxfmt", "hugo", "warm", "golangci-lint fmt").factor).toBe(15.8);
    expect(entry("vxfmt", "kubernetes", "warm", "gofumpt").factor).toBe(0.8);
    expect(entry("vxfmt", "prometheus", "rerun", "goimports").factor).toBe(53.5);
    expect(entry("vxfmt", "cobra", "warm", "vxfmt", "profile all").value).toBe(0.362);
    expect(results).toContain("| hugo | all | golangci-lint | 13.175 | 0.835 | 15.8 |");
    for (const t of bench.ranks.vxfmt.tables) expect(t.entries.filter((e) => !e.ours).length).toBeGreaterThanOrEqual(3);
  });

  test("vxtest: three etcd commits, CPU against go test and gotestsum, and the proof of equal results", () => {
    expect(bench.ranks.vxtest.filters).toEqual(["5b75ac62cf04", "f60b69afdf11", "7294df1ec72f"]);
    expect(entry("vxtest", "5b75ac62cf04", "pr", "go test").factor).toBe(21.7);
    expect(entry("vxtest", "f60b69afdf11", "pr", "gotestsum").factor).toBe(2.5);
    expect(entry("vxtest", "7294df1ec72f", "pr", "vxtest").value).toBe(36.1);
    expect(bench.ranks.vxtest.proof).toEqual({ runs: 3, tests: 9216, mismatches: 0 });
  });

  test("parser: row 5 of the scoreboard, three alternatives against vxc_parser, marked preliminary", () => {
    expect(bench.ranks.parser.preliminary).toBe(true);
    expect(entry("parser", "kubernetes", "warm", "go/parser").factor).toBe(2.5);
    expect(entry("parser", "prometheus", "warm", "vxc_parser").value).toBe(0.19);
    for (const t of bench.ranks.parser.tables) expect(t.entries.filter((e) => !e.ours).length).toBe(3);
  });

  test("resolver: kit/load against go list warm, cold and with every field", () => {
    expect(entry("resolver", "kubernetes", "warm", "go list (loader fields)").factor).toBe(6.4);
    expect(entry("resolver", "kubernetes", "warm", "go list -json (all fields)").factor).toBe(12.3);
    expect(entry("resolver", "prometheus", "cold", "go list (loader fields)").factor).toBe(4);
    expect(entry("resolver", "cobra", "warm", "kit/load (own cache)").value).toBe(0.054);
  });

  test("every published ranking keeps internal tool names out", () => {
    expect(JSON.stringify(bench.ranks)).not.toMatch(/\b(vlint|go-lint|oxlint|oxc)\b/);
  });
});
