import { createContext, use } from 'react';
import type { Bench } from '@/lib/bench-model';
import type { GridCopy } from '@/lib/grid-copy';
import type { Grid } from '@/lib/grid-model';
import type { Lang } from '@/lib/i18n';

/** The grid data a docs page was built with, when its source includes BenchGrid. */
export const GridContext = createContext<{ grid: Grid; bench: Bench; lang: Lang } | null>(null);

/** What the parts drawn inside the grid read: its data, its language and its words. */
export const PartsContext = createContext<{ grid: Grid; bench: Bench; lang: Lang; t: GridCopy } | null>(null);

/** The data and the words of the grid, for the parts drawn inside it. */
export function useGrid() {
  const parts = use(PartsContext);
  if (!parts) throw new Error('grid parts are drawn inside the grid');
  return parts;
}
