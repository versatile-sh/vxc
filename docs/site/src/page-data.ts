import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { buildBench } from '../app/lib/bench.ts';
import { loadGrid } from '../app/lib/grid.ts';
import { readAcceptance } from '../app/lib/acceptance.ts';
import { needsData } from './docs-data.ts';

/** The results a docs page shows beside its MDX: benchmarks, the grid and the acceptance board, each null when the page shows none. */
export function pageResults(root: string, path: string) {
  const text = readFileSync(join(root, 'content/docs', path), 'utf8');
  const lang = /\.pt-br\.mdx?$/.test(path) ? 'pt-br' : 'en';
  const bench = needsData(text, 'bench') ? buildBench(undefined, lang) : null;
  const grid = bench && needsData(text, 'grid') ? loadGrid(bench) : null;
  const acceptance = needsData(text, 'acceptance') ? readAcceptance() : null;
  return { bench, grid, acceptance };
}
