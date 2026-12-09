const FLOOR = 3;
const CEILING = 8;

/** The highest power of two an axis needs to hold the speedups: at least 8x, at most 256x. */
export function axisTop(ratios: number[]): number {
  const need = Math.ceil(Math.log2(Math.max(1, ...ratios)));
  return Math.min(CEILING, Math.max(FLOOR, need));
}

/** The rungs of an axis from 1x to 2^top, each twice the one before. */
export function rungs(top: number): number[] {
  return Array.from({ length: top + 1 }, (_, index) => 2 ** index);
}

/** Where a speedup sits on a log axis from 1x (0) to 2^top (1). */
export function logShare(ratio: number, top: number): number {
  if (!(ratio > 1)) return 0;
  return Math.min(1, Math.log2(ratio) / top);
}
