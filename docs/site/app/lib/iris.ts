/** How far past the farthest corner the circle ends, so the reveal never stops on the screen's edge. */
export const IRIS_OVERSHOOT = 1.5;
/** The circle's growth and fade, with the glide easing of versatile.sh. */
export const IRIS_GROW: KeyframeAnimationOptions = { duration: 600, easing: 'cubic-bezier(0.45, 0, 0.15, 1)', fill: 'forwards' };
export const IRIS_FADE: KeyframeAnimationOptions = { duration: 280, easing: 'cubic-bezier(0.2, 0.8, 0.2, 1)', fill: 'forwards' };
/** The circle only scales, on the compositor: from nothing at the pointer to past the farthest corner. */
export const IRIS_FRAMES: Keyframe[] = [{ transform: 'scale(0)' }, { transform: 'scale(1)' }];

const SAFETY_MS = 1500;

let pending: (() => void) | null = null;

/** The end radius of an iris that opens at (x, y) on a w by h screen. */
export function irisRadius(x: number, y: number, w: number, h: number): number {
  return Math.hypot(Math.max(x, w - x), Math.max(y, h - y)) * IRIS_OVERSHOOT;
}

/** The circle element of an iris at (x, y) on a w by h screen, filled with color, at scale 0 until it is animated. */
export function irisCircle(doc: Document, x: number, y: number, w: number, h: number, color: string): HTMLDivElement {
  const r = irisRadius(x, y, w, h);
  const el = doc.createElement('div');
  el.className = 'iris-circle';
  el.setAttribute('aria-hidden', 'true');
  Object.assign(el.style, {
    left: `${x - r}px`,
    top: `${y - r}px`,
    width: `${2 * r}px`,
    height: `${2 * r}px`,
    background: color,
    transform: 'scale(0)',
  });
  return el;
}

/** Ends the wait for a navigation once the new route has committed; called after every navigation. */
export function settleIris(): void {
  pending?.();
  pending = null;
}

/** A promise that resolves when the next navigation commits, or after a safety delay. */
export function nextNavigation(): Promise<void> {
  return new Promise((resolve) => {
    pending = resolve;
    window.setTimeout(resolve, SAFETY_MS);
  });
}

/** Grows a circle of color from (x, y) over the screen, runs cover underneath, then fades the circle; instant under reduced motion. */
export async function iris(x: number, y: number, color: string, cover: () => void | Promise<void>): Promise<void> {
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches || typeof Element.prototype.animate !== 'function') {
    await cover();
    return;
  }
  const el = irisCircle(document, x, y, window.innerWidth, window.innerHeight, color);
  document.body.append(el);
  try {
    await el.animate(IRIS_FRAMES, IRIS_GROW).finished;
    await cover();
    await el.animate([{ opacity: 1 }, { opacity: 0 }], IRIS_FADE).finished;
  } finally {
    el.remove();
  }
}
