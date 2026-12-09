import { describe, expect, test } from "bun:test";
import { axisTop, logShare, rungs } from "../app/lib/axis";

describe("axisTop", () => {
  test("holds the largest speedup on its rung", () => {
    expect(axisTop([6.8, 41.46])).toBe(6);
    expect(axisTop([64])).toBe(6);
    expect(axisTop([65])).toBe(7);
  });

  test("keeps at least three rungs past 1x when the speedups are small or missing", () => {
    expect(axisTop([])).toBe(3);
    expect(axisTop([1.4])).toBe(3);
  });

  test("stops at 256x", () => {
    expect(axisTop([1e9])).toBe(8);
  });
});

describe("rungs", () => {
  test("lists a power of two per step from 1x to the top", () => {
    expect(rungs(3)).toEqual([1, 2, 4, 8]);
  });
});

describe("logShare", () => {
  test("puts 1x at the start and the top rung at the end", () => {
    expect(logShare(1, 6)).toBe(0);
    expect(logShare(64, 6)).toBe(1);
  });

  test("puts each doubling the same distance apart", () => {
    expect(logShare(8, 6)).toBeCloseTo(0.5, 10);
    expect(logShare(2, 6) * 3).toBeCloseTo(logShare(8, 6), 10);
  });

  test("keeps a speedup past the axis on its end", () => {
    expect(logShare(500, 6)).toBe(1);
  });
});
