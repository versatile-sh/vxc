import { describe, expect, test } from "bun:test";
import { join } from "node:path";
import { readAcceptance } from "../app/lib/acceptance";
import { buildHeroCard, barsOf, secondsAxis } from "../app/lib/hero-card";
import { buildStrip } from "../app/lib/strip";
import { isToolShown } from "../src/visibility";

const acceptance = readAcceptance(join(import.meta.dir, "../../benchmarks"));
const strip = buildStrip({ acceptance, race: [], shown: isToolShown });
const card = buildHeroCard({ acceptance, strip, race: [] });

describe("secondsAxis", () => {
  test("starts at zero, steps by 1, 2, 2.5 or 5 powers of ten, and ends at or above the longest time", () => {
    expect(secondsAxis(865)).toEqual({ max: 1000, ticks: [0, 250, 500, 750, 1000] });
    expect(secondsAxis(40.9).ticks[0]).toBe(0);
    for (const max of [0.3, 7, 40.9, 865, 3200]) expect(secondsAxis(max).max).toBeGreaterThanOrEqual(max);
  });
});

describe("barsOf", () => {
  const axis = secondsAxis(900);
  const bars = barsOf(
    [
      { tool: "ours", version: null, seconds: 45, rss: null, ours: true },
      { tool: "peer", version: null, seconds: 900, rss: null, ours: false },
    ],
    axis,
  );

  test("makes a bar as long as the time it took, on the one axis", () => {
    expect(bars[0]!.share).toBeCloseTo(45 / axis.max, 10);
    expect(bars[1]!.share).toBeCloseTo(900 / axis.max, 10);
  });

  test("keeps the ratio of the lengths equal to the ratio of the times", () => {
    expect(bars[1]!.share / bars[0]!.share).toBeCloseTo(900 / 45, 10);
  });

  test("paces the replay by the seconds against the slowest", () => {
    expect(bars.map((bar) => bar.real)).toEqual([45 / 900, 1]);
  });
});

describe("buildHeroCard", () => {
  test("has the vxlint tab for empty caches, then one tab for the headline of each other listed tool, in the strip's order", () => {
    expect(card.tabs.map((tab) => tab.id)).toEqual(["vxlint-cold", "vxfmt-rerun", "vxtest-edit"]);
  });

  test("shows the strip's own median on the vxlint tab and the published ratio of its single run on a headline tab", () => {
    for (const tab of card.tabs) {
      if (tab.tool === "vxlint") {
        const row = strip.rows.find((r) => r.tool === tab.tool && r.scenario === tab.scenario);
        expect(tab.summary).toEqual(row!.measure!);
      } else expect(tab.summary).toEqual({ median: tab.ratio, lo: tab.ratio, hi: tab.ratio, repos: 1 });
    }
  });

  test("puts ours first, with the shorter bar, since it took less time, and the bar lengths in the ratio of the times", () => {
    for (const tab of card.tabs) {
      const [ours, peer] = tab.bars as [(typeof tab.bars)[0], (typeof tab.bars)[0]];
      expect(ours.ours).toBe(true);
      expect(ours.share).toBeLessThan(peer.share);
      expect(peer.share / ours.share).toBeCloseTo(peer.seconds / ours.seconds, 10);
      expect(tab.axis.max).toBeGreaterThanOrEqual(peer.seconds);
    }
  });

  test("measures every bar on the repository the tab names, in the acceptance run", () => {
    const cold = card.tabs[0]!;
    const repo = acceptance.rows.find((row) => row.repo === cold.subject)!;
    expect(cold.bars.map((bar) => bar.seconds)).toEqual([repo.cells.cold.wall.ours, repo.cells.cold.wall.peer]);
  });

  test("turns the peak memory column on only where both bars have one", () => {
    for (const tab of card.tabs) expect(tab.ram).toBe(tab.bars.every((bar) => bar.rss !== null && bar.rss > 0));
  });
});
