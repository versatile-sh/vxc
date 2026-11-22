/** A point of the viewport, in pixels. */
export type Point = { x: number; y: number };

/** How far past the farthest corner the circle ends, so the reveal never stops on the screen's edge. */
export const IRIS_OVERSHOOT = 1.5;

const FILE = /\.[a-z0-9]+$/i;

/** The end radius of an iris that opens at (x, y) on a w by h screen. */
export function irisRadius(x: number, y: number, w: number, h: number): number {
  return Math.hypot(Math.max(x, w - x), Math.max(y, h - y)) * IRIS_OVERSHOOT;
}

/** Whether an iris can run here: the browser has view transitions and the visitor allows motion. */
export function canIris(): boolean {
  return typeof document.startViewTransition === 'function' && !window.matchMedia('(prefers-reduced-motion: reduce)').matches;
}

/** Where a click happened: the pointer, or the middle of the clicked box when the keyboard pressed it. */
export function pointOf(event: MouseEvent, box: Element): Point {
  if (event.detail !== 0) return { x: event.clientX, y: event.clientY };
  const r = box.getBoundingClientRect();
  return { x: r.left + r.width / 2, y: r.top + r.height / 2 };
}

/** Sets where the next iris opens and how far it grows, read by the iris-open keyframes on the root. */
export function aimIris(root: HTMLElement, at: Point, w: number, h: number): void {
  root.style.setProperty('--iris-x', `${at.x}px`);
  root.style.setProperty('--iris-y', `${at.y}px`);
  root.style.setProperty('--iris-r', `${irisRadius(at.x, at.y, w, h)}px`);
}

/** The link and address of another page of this site that a plain left click opens, or null when the browser or another handler must take it. */
export function pageLink(event: MouseEvent): { link: HTMLAnchorElement; url: URL } | null {
  if (event.defaultPrevented || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return null;
  const link = event.target instanceof Element ? event.target.closest<HTMLAnchorElement>('a[href]') : null;
  if (!link || link.target || link.hasAttribute('download')) return null;
  const url = new URL(link.href, window.location.href);
  if (url.origin !== window.location.origin || url.pathname === window.location.pathname) return null;
  if (FILE.test(url.pathname) || url.pathname.startsWith('/api/')) return null;
  return { link, url };
}

/** Runs update, a style-only swap of the whole page, in a view transition whose new look opens as a circle from at; at once where an iris cannot run. */
export function revealSwap(at: Point, update: () => void): void {
  if (!canIris()) {
    update();
    return;
  }
  const root = document.documentElement;
  aimIris(root, at, window.innerWidth, window.innerHeight);
  root.classList.add('theme-swap');
  const transition = document.startViewTransition(update);
  void transition.finished.finally(() => root.classList.remove('theme-swap'));
}
