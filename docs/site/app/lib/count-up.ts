/** A number that eases to its next value: held outside React so a component reads it with `useSyncExternalStore` and nothing needs an effect. */
export type CountUp = {
  subscribe: (listener: () => void) => () => void;
  get: () => number;
  to: (target: number) => void;
  stop: () => void;
};

type Options = { duration?: number; reduced?: () => boolean };

/** How long the count takes to settle on a new value. */
export const COUNT_UP_MS = 600;

const easeOut = (t: number) => 1 - (1 - t) ** 3;

const prefersReducedMotion = () => typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches;

/** Starts at `initial`; each `to(target)` call, made from an event handler, eases the value there over `duration` milliseconds (the clock is the frame timestamp) and jumps at once when the reader prefers reduced motion. A new target starts from wherever the last one had got to, so the value never steps back. */
export function createCountUp(initial: number, { duration = COUNT_UP_MS, reduced = prefersReducedMotion }: Options = {}): CountUp {
  let value = initial;
  let frame = 0;
  let running = false;
  const listeners = new Set<() => void>();
  const set = (next: number) => {
    if (next === value) return;
    value = next;
    for (const listener of listeners) listener();
  };
  const stop = () => {
    if (running) cancelAnimationFrame(frame);
    running = false;
  };
  const to = (target: number) => {
    stop();
    if (duration <= 0 || target === value || reduced()) {
      set(target);
      return;
    }
    const from = value;
    let start: number | null = null;
    const tick = (now: number) => {
      start ??= now;
      const progress = Math.min(1, (now - start) / duration);
      if (progress >= 1) {
        running = false;
        set(target);
        return;
      }
      set(from + (target - from) * easeOut(progress));
      frame = requestAnimationFrame(tick);
    };
    running = true;
    frame = requestAnimationFrame(tick);
  };
  return {
    subscribe: (listener) => {
      listeners.add(listener);
      return () => void listeners.delete(listener);
    },
    get: () => value,
    to,
    stop,
  };
}
