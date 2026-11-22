import { describe, expect, test } from "bun:test";
import { copyFileSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { buildRace, raceSpec } from "../app/lib/race";
import { axis } from "../app/lib/race-model";
import { readRecords } from "../../benchmarks/src/records.mjs";

const dir = join(import.meta.dir, "../../benchmarks");
const race = buildRace(dir, "en");
const records = new Map(readRecords(join(dir, "history.jsonl")).map((r) => [r.id, r]));

describe("buildRace", () => {
  test("shows one tab per tool, every pair measured from a published record on etcd", () => {
    expect(race.map((t) => t.tool)).toEqual(["vxtest", "vxlint", "vxfmt", "kit/load"]);
    for (const tab of race) {
      expect(tab.corpus).toBe("etcd");
      for (const p of tab.pairs) expect(p.measured).not.toBeNull();
    }
  });

  test("pairs each vxc record with the baseline it names, in the same session, corpus, mode and note", () => {
    for (const tab of race)
      for (const p of tab.pairs) {
        const ours = records.get(p.measured!.ours.id)!;
        const peer = records.get(p.measured!.peer.id)!;
        expect(peer.tool).toBe(ours.baseline_tool);
        for (const k of ["session", "corpus", "mode", "note"]) expect(peer[k]).toEqual(ours[k]);
        expect(p.measured!.ratio).toBe(ours.ratio as number);
      }
  });

  test("uses the records results.md cites for the same rows", () => {
    const results = readFileSync(join(dir, "results.md"), "utf8");
    const fmt = race.find((t) => t.id === "fmt")!.pairs[0]!.measured!;
    expect(results).toContain(`\`${fmt.ours.id}\` / \`${fmt.peer.id}\``);
  });

  describe("when a correction marks a vxc record invalid", () => {
    test("leaves the pair as measuring instead of drawing it", () => {
      const scratch = mkdtempSync(join(tmpdir(), "race-"));
      copyFileSync(join(dir, "tables.json"), join(scratch, "tables.json"));
      const vxfmt = race.find((t) => t.id === "fmt")!.pairs[0]!.measured!.ours.id;
      const correction = JSON.stringify({ source: "correction", invalid: true, corrects: [vxfmt], note: "test" });
      writeFileSync(join(scratch, "history.jsonl"), `${readFileSync(join(dir, "history.jsonl"), "utf8").trimEnd()}\n${correction}\n`);
      const fmt = buildRace(scratch, "en").find((t) => t.id === "fmt")!;
      expect(fmt.pairs[0]!.measured).toBeNull();
      expect(fmt.mode).toBeNull();
    });
  });

  test("labels every pair in both languages", () => {
    for (const tab of raceSpec) for (const p of tab.pairs) expect(p.setup["pt-br"]).not.toBe(p.setup.en);
  });
});

describe("axis", () => {
  test("ends on a round step past the longest time", () => {
    expect(axis(53.7231)).toEqual({ end: 60, ticks: [0, 20, 40, 60] });
    expect(axis(0.6033).end).toBeGreaterThanOrEqual(0.6033);
    expect(axis(0)).toEqual({ end: 1, ticks: [0, 1] });
  });
});
