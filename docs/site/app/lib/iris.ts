/** How far past the farthest corner the circle ends, so the reveal never stops on the screen's edge. */
export const IRIS_OVERSHOOT = 1.5;

/** The end radius of an iris that opens at (x, y) on a w by h screen. */
export function irisRadius(x: number, y: number, w: number, h: number): number {
  return Math.hypot(Math.max(x, w - x), Math.max(y, h - y)) * IRIS_OVERSHOOT;
}
