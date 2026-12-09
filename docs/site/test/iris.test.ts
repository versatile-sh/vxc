import { expect, test } from "bun:test";
import { irisRadius } from "../app/lib/iris";

test("the iris ends exactly on the farthest corner, wherever it opens", () => {
  const w = 1280;
  const h = 800;
  for (const [x, y] of [[0, 0], [w, 0], [0, h], [w, h], [640, 400], [100, 700]] as const) {
    expect(irisRadius(x, y, w, h)).toBe(Math.hypot(Math.max(x, w - x), Math.max(y, h - y)));
  }
  expect(irisRadius(0, 0, w, h)).toBe(Math.hypot(w, h));
  expect(irisRadius(640, 400, w, h)).toBe(Math.hypot(640, 400));
});
