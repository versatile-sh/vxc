import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { readAcceptance } from "../app/lib/acceptance";
import { buildStrip } from "../app/lib/strip";
import { middle, STRIP_RECORDS } from "../app/lib/strip-records";
import { hiddenTools, isToolListed, isToolShown } from "../src/visibility";

const benchmarks = join(import.meta.dir, "../../benchmarks");
const acceptance = readAcceptance(benchmarks);
const history = readFileSync(join(benchmarks, "history.jsonl"), "utf8")
  .trim()
  .split("\n")
  .map((line) => JSON.parse(line) as { session: string; tool: string; corpus: string; mode: string; baseline_tool: string | null; ratio: number | null; rules?: string[] });
const build = (shown: (tool: string) => boolean = isToolShown, listed: (tool: string) => boolean = isToolListed) => buildStrip({ acceptance, shown, listed });
const recorded = (tool: string) => STRIP_RECORDS.find((record) => record.tool === tool)!;

describe("buildStrip", () => {
  test("gives every tool exactly one row, in the order of the strip", () => {
    const all = () => true;
    expect(build(all, all).rows.map((row) => row.tool)).toEqual(["vxlint", "vxfmt", "vxtest", "vtc", "shinsoku"]);
  });

  test("gives no row to a hidden tool that is not in preview", () => {
    expect(build().rows.map((row) => row.tool)).toEqual(["vxlint", "vxfmt", "vxtest"]);
  });

  test("takes vxlint from the empty-caches median of the acceptance run", () => {
    const row = build().rows.find((r) => r.tool === "vxlint")!;
    const { median, min, max } = acceptance.spread.cold.wall;
    expect(row.measure).toEqual({ median, lo: min, hi: max, repos: acceptance.comparable });
    expect(row.version).toBe(acceptance.run.peer);
    expect(row.record).toContain(acceptance.run.id);
  });

  test("gives every row a record to show in its tooltip", () => {
    for (const row of build().rows) expect(row.record?.length).toBeGreaterThan(0);
  });

  test("takes the vxfmt median and range over the unchanged reruns against gofmt", () => {
    const row = build().rows.find((r) => r.tool === "vxfmt")!;
    expect(row.peer).toBe("gofmt");
    expect(row.measure?.repos).toBe(5);
    expect(row.measure?.hi).toBeCloseTo(52.9553, 4);
    expect(row.measure?.median).toBeCloseTo(14.6615, 4);
    expect(row.basis).toBeNull();
  });

  test("takes the vxtest median over the three etcd change sizes and marks it as preview", () => {
    const row = build().rows.find((r) => r.tool === "vxtest")!;
    expect(row.measure).toMatchObject({ lo: 3.3245, median: 4.9739, hi: 27.0322, repos: 1 });
    expect(row.basis?.en).toBe("etcd, three change sizes");
    expect(row.preview).toBe(true);
  });

  test("takes the vtc and shinsoku ratios from their published times", () => {
    const rows = build(() => true, () => true).rows;
    expect(rows.find((r) => r.tool === "vtc")?.measure?.median).toBeCloseTo(65.14 / 27.93, 6);
    expect(rows.find((r) => r.tool === "shinsoku")?.measure?.median).toBeCloseTo(26.3 / 8.6, 6);
  });

  test("leaves out a tool the site does not show and does not list", () => {
    const rows = build((tool) => !hiddenTools.includes(tool) && tool !== "vxfmt", (tool) => tool !== "vxtest" && tool !== "vxfmt").rows;
    expect(rows.map((row) => row.tool)).toEqual(["vxlint", "vtc", "shinsoku"]);
  });

  test("ends its axis on the rung that holds the largest range", () => {
    const strip = build();
    const hi = Math.max(...strip.rows.map((row) => row.measure!.hi));
    expect(2 ** strip.top).toBeGreaterThanOrEqual(hi);
    expect(2 ** (strip.top - 1)).toBeLessThan(hi);
  });
});

describe("the strip records", () => {
  test("take the vxfmt ratios from the history, session vxfmt-v1-2026-11-22, gofmt profile, rerun", () => {
    const rows = history.filter((r) => r.session === "vxfmt-v1-2026-11-22" && r.mode === "rerun" && r.baseline_tool === "gofmt" && r.rules?.join() === "gofmt");
    expect(rows.map((r) => r.ratio).sort()).toEqual([...recorded("vxfmt").ratios].sort());
  });

  test("take the vxtest ratios from the history, session vxtest-v1-2026-11-22, against go test", () => {
    const rows = history.filter((r) => r.session === "vxtest-v1-2026-11-22" && r.baseline_tool === "go test" && /^etcd-(small|medium|large)$/.test(r.corpus));
    expect(rows.map((r) => r.ratio).sort()).toEqual([...recorded("vxtest").ratios].sort());
  });

  test("take the median of an even and an odd count the usual way", () => {
    expect(middle([4, 8])).toBe(6);
    expect(middle([16, 4, 8])).toBe(8);
  });
});
