import type { Metric } from './bench-copy';
import { fixed, upTo } from './format';
import type { Lang } from './i18n';

/** A measured value of a benchmark in its unit, or null when it was not measured. */
export function fmt(value: number | null, metric: Metric, lang: Lang): string | null {
  if (value === null) return null;
  if (metric === 'rss') return `${fixed(lang, value, 0)} MB`;
  if (value < 1) return `${fixed(lang, value * 1000, 0)} ms`;
  return `${fixed(lang, value, value < 10 ? 2 : 1)} s`;
}

/** How many times faster or smaller. */
export const times = (x: number, lang: Lang) => `${upTo(lang, x, x >= 100 ? 0 : 1)}×`;
