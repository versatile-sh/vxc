import { describe, expect, test } from "bun:test";
import { hatStage, HAT_STAGES } from "../app/lib/hat";

describe("hatStage", () => {
  test("gives the first appearance the smallest hat", () => {
    expect(hatStage(1)).toBe(1);
  });

  test("grows one size with each appearance", () => {
    expect([1, 2, 3, 4, 5].map(hatStage)).toEqual([1, 2, 3, 4, 5]);
  });

  test("never passes the largest hat", () => {
    expect(hatStage(6)).toBe(HAT_STAGES);
    expect(hatStage(1000)).toBe(HAT_STAGES);
    expect(hatStage(Number.POSITIVE_INFINITY)).toBe(HAT_STAGES);
  });

  test("gives the smallest hat to a value that is not an appearance", () => {
    expect([0, -3, Number.NaN].map(hatStage)).toEqual([1, 1, 1]);
  });

  test("never shrinks as the appearances pass", () => {
    const stages = Array.from({ length: 12 }, (_, index) => hatStage(index + 1));
    expect(stages).toEqual([...stages].sort((a, b) => a - b));
  });
});
