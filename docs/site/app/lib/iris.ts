/** How far past the farthest corner the circle ends, so the reveal never stops on the screen's edge. */
export const IRIS_OVERSHOOT = 1.5;

const SAFETY_MS = 1500;

let pending: (() => void) | null = null;

/** The end radius of an iris that opens at (x, y) on a w by h screen. */
export function irisRadius(x: number, y: number, w: number, h: number): number {
  return Math.hypot(Math.max(x, w - x), Math.max(y, h - y)) * IRIS_OVERSHOOT;
}

/** Ends the snapshot of a running iris once the new page is on screen; called after every navigation commits. */
export function settleIris(): void {
  pending?.();
  pending = null;
}

/** Runs update inside a view transition revealed as a circle from (x, y); update calls done once the new state is drawn. */
export function iris(x: number, y: number, update: (done: () => void) => void): void {
  const root = document.documentElement;
  if (!document.startViewTransition || window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
    update(() => {});
    return;
  }
  root.style.setProperty('--iris-x', `${x}px`);
  root.style.setProperty('--iris-y', `${y}px`);
  root.style.setProperty('--iris-r', `${irisRadius(x, y, window.innerWidth, window.innerHeight)}px`);
  root.dataset.iris = '';
  const transition = document.startViewTransition(
    () =>
      new Promise<void>((resolve) => {
        pending = resolve;
        window.setTimeout(resolve, SAFETY_MS);
        update(resolve);
      }),
  );
  void transition.finished.finally(() => {
    delete root.dataset.iris;
  });
}
