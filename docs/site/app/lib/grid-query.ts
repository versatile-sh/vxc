import { defaultSort, firstDirection, noFilters, orderKeys, type Filters, type OrderKey, type Sort } from './grid-model';

/** What the grid lets a reader pick, taken from the rows on the page: a value outside these sets is ignored. */
export type GridChoices = { tool: readonly string[]; tier: readonly string[]; useCase: readonly string[]; corpus: readonly string[]; mode: readonly string[] };

export type GridQuery = { filters: Filters; sort: Sort };

export const defaultQuery: GridQuery = { filters: noFilters, sort: defaultSort };

const FILTER_PARAMS: Record<keyof Filters, string> = { tool: 'tool', tier: 'tier', useCase: 'use', corpus: 'repo', mode: 'scenario' };
const SORT_PARAM = 'sort';
const DIR_PARAM = 'dir';

const managed = [...Object.values(FILTER_PARAMS), SORT_PARAM, DIR_PARAM];

/** The grid state a query string describes; every missing, unknown or unavailable value falls back to its default. */
export function readQuery(search: string, choices: GridChoices): GridQuery {
  const params = new URLSearchParams(search);
  const pick = (key: keyof Filters) => {
    const value = params.get(FILTER_PARAMS[key]);
    return value !== null && choices[key].includes(value) ? value : noFilters[key];
  };
  const filters: Filters = { tool: pick('tool'), tier: pick('tier'), useCase: pick('useCase'), corpus: pick('corpus'), mode: pick('mode') };
  const asked = params.get(SORT_PARAM);
  const key = (orderKeys as readonly string[]).includes(asked ?? '') ? (asked as OrderKey) : defaultSort.key;
  const dir = params.get(DIR_PARAM);
  return { filters, sort: { key, dir: dir === 'asc' || dir === 'desc' ? dir : firstDirection[key] } };
}

/** The query string for a grid state, merged into the one the page already has: the grid's own parameters rewritten, defaults left out, any other parameter kept. */
export function writeQuery(search: string, query: GridQuery): string {
  const params = new URLSearchParams(search);
  for (const name of managed) params.delete(name);
  for (const key of Object.keys(FILTER_PARAMS) as (keyof Filters)[]) if (query.filters[key] !== noFilters[key]) params.set(FILTER_PARAMS[key], query.filters[key]);
  if (query.sort.key !== defaultSort.key) params.set(SORT_PARAM, query.sort.key);
  if (query.sort.dir !== firstDirection[query.sort.key]) params.set(DIR_PARAM, query.sort.dir);
  const text = params.toString();
  return text ? `?${text}` : '';
}

/** True when the state is the page's default, so the address carries nothing of the grid. */
export function isDefaultQuery(query: GridQuery): boolean {
  return writeQuery('', query) === '';
}
