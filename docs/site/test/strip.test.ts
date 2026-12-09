import { describe, expect, test } from "bun:test";
import { join } from "node:path";
import { readAcceptance } from "../app/lib/acceptance";
import type { RaceTab } from "../app/lib/race-model";
import { buildStrip } from "../app/lib/strip";
import { hiddenTools, isToolShown } from "../src/visibility";

const acceptance = readAcceptance(join(import.meta.dir, "../../benchmarks"));
const side = (id: string, tool: string, version: string | null) => ({ id, tool, version, s: 1, cpu: null, runs: 3, preliminary: false, legacy: false });
const pair = (corpus: string, ratio: number | null) => ({
  setup: "second run",
  corpus,
  cpu: "4 cores",
  ours: "vxfmt",
  peer: "golangci-lint fmt",
  remeasuring: false,
  measured: ratio === null ? null : { ours: side(`o-${corpus}`, "vxfmt", "0.1.0"), peer: side(`p-${corpus}`, "golangci-lint fmt", "2.15.0"), ratio, commit: null, mode: "rerun" },
});
const fmt = (pairs: ReturnType<typeof pair>[]): RaceTab => ({ id: "fmt", tool: "vxfmt", pairs });
const build = (race: RaceTab[], shown: (tool: string) => boolean = isToolShown) => buildStrip({ acceptance, race, shown });

describe("buildStrip", () => {
  test("gives vxlint a row for empty caches and one after an edit, from the acceptance run", () => {
    const rows = build([]).rows.filter((row) => row.tool === "vxlint");
    expect(rows.map((row) => row.scenario)).toEqual(["cold", "edit"]);
    expect(rows[0]!.measure).toEqual({ median: acceptance.spread.cold.wall.median, lo: acceptance.spread.cold.wall.min, hi: acceptance.spread.cold.wall.max, repos: acceptance.comparable });
    expect(rows[1]!.measure?.median).toBe(acceptance.spread.edit.wall.median);
    expect(rows[0]!.version).toBe(acceptance.run.peer);
  });

  test("with no recorded pair for vxfmt, keeps its row with no measure, so the box never changes", () => {
    const row = build([fmt([pair("etcd", null)])]).rows.find((r) => r.tool === "vxfmt");
    expect(row).toMatchObject({ peer: "golangci-lint fmt", version: null, measure: null });
  });

  test("with recorded pairs, takes the median, the range and the repositories from their own ratios", () => {
    const row = build([fmt([pair("cobra", 4), pair("etcd", 8), pair("hugo", 16)])]).rows.find((r) => r.tool === "vxfmt");
    expect(row?.measure).toEqual({ median: 8, lo: 4, hi: 16, repos: 3 });
    expect(row?.scenario).toBe("runs");
  });

  test("leaves out a pair that is being measured again on the current binary", () => {
    const old = { ...pair("etcd", 50), remeasuring: true };
    const row = build([fmt([old, pair("cobra", 4)])]).rows.find((r) => r.tool === "vxfmt");
    expect(row?.measure).toEqual({ median: 4, lo: 4, hi: 4, repos: 1 });
    expect(build([fmt([old])]).rows.find((r) => r.tool === "vxfmt")?.measure).toBeNull();
  });

  test("averages the two middle ratios of an even number of pairs", () => {
    const row = build([fmt([pair("cobra", 4), pair("etcd", 8)])]).rows.find((r) => r.tool === "vxfmt");
    expect(row?.measure?.median).toBe(6);
  });

  test("leaves out a tool that does not ship", () => {
    const rows = build([], (tool) => !hiddenTools.includes(tool) && tool !== "vxfmt").rows;
    expect(new Set(rows.map((row) => row.tool))).toEqual(new Set(["vxlint"]));
  });

  test("ends its axis on the rung that holds the largest range", () => {
    const strip = build([fmt([pair("cobra", 100)])]);
    expect(2 ** strip.top).toBeGreaterThanOrEqual(100);
    expect(2 ** (strip.top - 1)).toBeLessThan(100);
  });
});
