import { describe, expect, test } from "bun:test";
import { join } from "node:path";
import { buildSavings } from "../app/lib/race";
import { defaultTeam, project, type Measured, type Team } from "../app/lib/race-model";
import { FIELD_SPECS, heroReserve, parseField, secs, sliderShare, sliderValue, stat, stepText, teamOf, usd, usdRate, usdYear, viewOf, type RawTeam } from "../app/lib/savings-view";

const data = buildSavings(join(import.meta.dir, "../../benchmarks"), "en", () => true);
const chosen = data.steps.filter((s) => s.options.length).map((s) => s.options[0]!.measured);
const team: Team = { ...defaultTeam, usdPerMinute: data.usdPerMinute };
const nbsp = (text: string) => text.replace(/ /g, " ");

describe("viewOf", () => {
  test("has real recorded steps to cost, so the tests below run on the site's own data", () => {
    expect(chosen.length).toBeGreaterThan(0);
  });

  test("keeps the projection of the same team and scenarios, whole", () => {
    expect(viewOf(team, chosen, data.wattsPerCpu).projection).toEqual(project(team, chosen, data.wattsPerCpu));
  });

  test("draws before as the peers' minutes and after as vxc's, so before minus after is the minutes the projection saves", () => {
    const view = viewOf(team, chosen, data.wattsPerCpu);
    const p = view.projection;
    expect(view.beforeMinutes).toBeCloseTo((p.pipelines * chosen.reduce((sum, m) => sum + m.peer.s, 0)) / 60, 6);
    expect(view.afterMinutes).toBeCloseTo((p.pipelines * chosen.reduce((sum, m) => sum + m.ours.s, 0)) / 60, 6);
    expect(view.beforeMinutes - view.afterMinutes).toBeCloseTo(p.ciMinutes, 6);
    expect(view.afterMinutes).toBeLessThan(view.beforeMinutes);
  });

  test("scales both bars to the before value: the before bar is whole, the after bar is its fraction", () => {
    const view = viewOf(team, chosen, data.wattsPerCpu);
    expect(view.beforeShare).toBe(1);
    expect(view.afterShare).toBeCloseTo(view.afterMinutes / view.beforeMinutes, 12);
    expect(view.afterShare).toBeGreaterThan(0);
    expect(view.afterShare).toBeLessThan(1);
  });

  test("gives the year as twelve months of the dollars saved", () => {
    const view = viewOf(team, chosen, data.wattsPerCpu);
    expect(view.yearUsd).toBe(view.projection.usd * 12);
  });

  test("never draws a bar past its peer when a step is slower, and still balances before minus after", () => {
    const slow: Measured = { ...chosen[0]!, ours: { ...chosen[0]!.ours, s: chosen[0]!.peer.s * 3 } };
    const view = viewOf(team, [slow], data.wattsPerCpu);
    expect(view.projection.ciMinutes).toBe(0);
    expect(view.afterMinutes).toBeCloseTo(view.beforeMinutes, 9);
    expect(view.afterShare).toBeCloseTo(1, 9);
  });

  test("draws empty bars, never NaN, when the team runs no pipeline at all", () => {
    const view = viewOf({ ...team, engineers: 0, deploysPerDay: 0 }, chosen, data.wattsPerCpu);
    expect(view).toMatchObject({ beforeMinutes: 0, afterMinutes: 0, beforeShare: 0, afterShare: 0, yearUsd: 0 });
  });

  test("draws empty bars when no step is chosen", () => {
    const view = viewOf(team, [], data.wattsPerCpu);
    expect([view.beforeShare, view.afterShare, view.projection.usd]).toEqual([0, 0, 0]);
  });
});

describe("the text of a field", () => {
  test("parses a number of 0 or more and nothing else", () => {
    expect([parseField("100"), parseField("0"), parseField("0.012"), parseField(" 7 ")]).toEqual([100, 0, 0.012, 7]);
    for (const text of ["", "   ", "abc", "-1", "1e999", "NaN"]) expect(parseField(text)).toBeNull();
  });

  test("counts an invalid field as 0 in the team the maths runs on", () => {
    const raw: RawTeam = { engineers: "", prsPerDay: "-2", runsPerPr: "x", deploysPerDay: "20", days: "21", usdPerMinute: "0.012" };
    expect(teamOf(raw)).toEqual({ engineers: 0, prsPerDay: 0, runsPerPr: 0, deploysPerDay: 20, days: 21, usdPerMinute: 0.012 });
  });

  test("steps by the field's step with no float drift", () => {
    expect(stepText("0.012", FIELD_SPECS.usdPerMinute, 1)).toBe("0.013");
    expect(stepText("0.3", FIELD_SPECS.prsPerDay, 1)).toBe("0.4");
    expect(stepText("1.5", FIELD_SPECS.prsPerDay, 1)).toBe("1.6");
    expect(stepText("100", FIELD_SPECS.engineers, -1)).toBe("99");
    expect(stepText("0.0125", FIELD_SPECS.usdPerMinute, 1)).toBe("0.0135");
  });

  test("stops at the minimum, and an invalid text becomes the minimum", () => {
    expect(stepText("1", FIELD_SPECS.engineers, -1)).toBe("1");
    expect(stepText("0", FIELD_SPECS.prsPerDay, -1)).toBe("0");
    expect(stepText("", FIELD_SPECS.engineers, 1)).toBe("1");
    expect(stepText("-4", FIELD_SPECS.days, -1)).toBe("1");
  });

  test("may step past the slider's end, because a typed value may leave the range", () => {
    expect(stepText("500", FIELD_SPECS.engineers, 1)).toBe("501");
  });

  test("puts the slider thumb by the value's place in the range, parked at an end beyond it", () => {
    expect(sliderShare("100", FIELD_SPECS.engineers)).toBeCloseTo(99 / 499, 12);
    expect(sliderShare("1", FIELD_SPECS.engineers)).toBe(0);
    expect(sliderShare("500", FIELD_SPECS.engineers)).toBe(1);
    expect(sliderShare("9999", FIELD_SPECS.engineers)).toBe(1);
    expect(sliderShare("0", FIELD_SPECS.engineers)).toBe(0);
    expect(sliderShare("", FIELD_SPECS.engineers)).toBe(0);
    expect(sliderShare("0.025", FIELD_SPECS.usdPerMinute)).toBeCloseTo(0.5, 12);
  });

  test("holds the native slider inside its range", () => {
    expect(sliderValue("9999", FIELD_SPECS.engineers)).toBe("500");
    expect(sliderValue("0", FIELD_SPECS.engineers)).toBe("1");
    expect(sliderValue("", FIELD_SPECS.days)).toBe("1");
    expect(sliderValue("42", FIELD_SPECS.engineers)).toBe("42");
  });

  test("gives every field a range the brief names", () => {
    expect(FIELD_SPECS).toEqual({
      engineers: { min: 1, max: 500, step: 1 },
      prsPerDay: { min: 0, max: 10, step: 0.1 },
      runsPerPr: { min: 0, max: 20, step: 1 },
      deploysPerDay: { min: 0, max: 100, step: 1 },
      days: { min: 1, max: 31, step: 1 },
      usdPerMinute: { min: 0, max: 0.05, step: 0.001 },
    });
  });
});

describe("the figures", () => {
  test("format US dollars whole, in the separators of each language", () => {
    expect(usd("en", 10368.4)).toBe("$10,368");
    expect(nbsp(usd("pt-br", 10368.4))).toBe("US$ 10.368");
  });

  test("format the per-year line whole below a thousand and compact from there, with one decimal", () => {
    expect(usdYear("en", 870.4)).toBe("$870");
    expect(usdYear("en", 8944.97 * 12)).toBe("$107.3K");
    expect(usdYear("en", 10368 * 12)).toBe("$124.4K");
    expect(usdYear("en", 1_234_567)).toBe("$1.2M");
    expect(nbsp(usdYear("pt-br", 870.4))).toBe("US$ 870");
    expect(nbsp(usdYear("pt-br", 10368 * 12))).toBe("US$ 124,4 mil");
    expect(nbsp(usdYear("pt-br", 1_234_567))).toBe("US$ 1,2 mi");
  });

  test("read a price per minute to the thousandth", () => {
    expect(usdRate("en", 0.012)).toBe("$0.012");
    expect(nbsp(usdRate("pt-br", 0.012))).toBe("US$ 0,012");
  });

  test("show a stat with one decimal below ten and whole above", () => {
    expect(stat("en", 3.14159)).toBe("3.1");
    expect(stat("en", 62117.8)).toBe("62,118");
    expect(stat("pt-br", 62117.8)).toBe("62.118");
    expect(stat("pt-br", 0.25)).toBe("0,3");
  });

  test("print seconds as the recorded runs do", () => {
    expect(secs("en", 0.1376)).toBe("138 ms");
    expect(secs("en", 3.8437)).toBe("3.84 s");
    expect(secs("en", 269.955)).toBe("270.0 s");
    expect(secs("pt-br", 3.8437)).toBe("3,84 s");
  });

  test("reserve the width of the longest dollar figure the sliders can reach, with the most saving scenario of every step", () => {
    const top = Object.fromEntries(Object.entries(FIELD_SPECS).map(([id, spec]) => [id, spec.max])) as Team;
    const saved = (m: Measured) => Math.max(0, m.peer.s - m.ours.s);
    const steps = data.steps.filter((s) => s.options.length);
    const best = steps.map((s) => s.options.reduce((a, b) => (saved(b.measured) > saved(a.measured) ? b : a)).measured);
    for (const lang of ["en", "pt-br"] as const) {
      const longest = usd(lang, project(top, best, data.wattsPerCpu).usd);
      expect(heroReserve(lang, steps, data.wattsPerCpu)).toBe(longest.length);
      expect(heroReserve(lang, steps, data.wattsPerCpu)).toBeGreaterThanOrEqual(usd(lang, viewOf(team, chosen, data.wattsPerCpu).projection.usd).length);
      for (const option of steps.flatMap((s) => s.options)) {
        const withIt = steps.map((s) => (s.options.includes(option) ? option.measured : s.options[0]!.measured));
        expect(usd(lang, project(top, withIt, data.wattsPerCpu).usd).length).toBeLessThanOrEqual(heroReserve(lang, steps, data.wattsPerCpu));
      }
    }
    expect(heroReserve("pt-br", steps, data.wattsPerCpu)).toBeGreaterThan(heroReserve("en", steps, data.wattsPerCpu));
    expect(heroReserve("en", [], data.wattsPerCpu)).toBe(usd("en", 0).length);
  });
});
