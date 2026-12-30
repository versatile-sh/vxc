import { upTo } from './format';
import type { Lang } from './i18n';

/** A wall or CPU time of one benchmark run. */
export const seconds = (s: number, lang: Lang) => {
  if (s < 1) return `${upTo(lang, s * 1000, s < 0.01 ? 1 : 0)} ms`;
  return `${upTo(lang, s, s < 10 ? 2 : s < 100 ? 1 : 0)} s`;
};

/** How many times faster or smaller. */
export const times = (x: number, lang: Lang) => `${upTo(lang, x, x >= 100 ? 0 : 1)}×`;

/** A share of the peer that was saved. */
export const percent = (p: number, lang: Lang) => `${upTo(lang, p, p >= 99.9 ? 2 : 1)}%`;

/** A projected cost. */
export const usd = (v: number, lang: Lang) => `${upTo(lang, v, Math.abs(v) < 1 ? 3 : 2)} USD`;

/** Projected CI time. */
export const minutes = (v: number, lang: Lang) => `${upTo(lang, v, Math.abs(v) < 100 ? 1 : 0)} min`;
