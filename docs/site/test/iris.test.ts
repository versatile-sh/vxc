import { expect, test } from "bun:test";
import { IRIS_OVERSHOOT, irisRadius } from "../app/lib/iris";

test("the iris ends at least 1.4 times past the farthest corner, wherever it opens", () => {
  expect(IRIS_OVERSHOOT).toBeGreaterThanOrEqual(1.4);
  for (const [x, y] of [[0, 0], [1280, 800], [640, 400], [100, 700]]) {
    const corner = Math.hypot(Math.max(x!, 1280 - x!), Math.max(y!, 800 - y!));
    expect(irisRadius(x!, y!, 1280, 800)).toBeGreaterThanOrEqual(corner * 1.4);
  }
});
