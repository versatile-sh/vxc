export type Direction = 'asc' | 'desc';

/** The order of a table: the column it is sorted by and the direction. */
export type SortState<K extends string = string> = { key: K; dir: Direction };

export type SortValue = number | string | null;

/** Orders two values in one direction: numbers by size, text by locale; a missing value goes last in either direction. */
export function compareValues(a: SortValue, b: SortValue, sign: 1 | -1): number {
  if (a === null || b === null) return a === b ? 0 : a === null ? 1 : -1;
  const by = typeof a === 'string' ? a.localeCompare(b as string) : a - (b as number);
  return by === 0 ? 0 : by * sign;
}

export const signOf = (sort: SortState): 1 | -1 => (sort.dir === 'asc' ? 1 : -1);

/** The items ordered by one key, as a new array. Ties keep their order (or the order `thenBy` gives them first), so the sort is stable. */
export function sortBy<T, K extends string>(items: readonly T[], sort: SortState<K>, valueOf: (item: T, key: K) => SortValue, thenBy?: (a: T, b: T) => number): T[] {
  const sign = signOf(sort);
  return items
    .map((item, index) => ({ item, index, value: valueOf(item, sort.key) }))
    .sort((a, b) => compareValues(a.value, b.value, sign) || (thenBy ? thenBy(a.item, b.item) : 0) || a.index - b.index)
    .map((entry) => entry.item);
}

/** The order after a click on a column: the same column flips its direction, another column starts in its first direction. */
export function nextSort<K extends string>(current: SortState<K>, key: K, first: Record<K, Direction>): SortState<K> {
  return current.key === key ? { key, dir: current.dir === 'asc' ? 'desc' : 'asc' } : { key, dir: first[key] };
}

export type AriaSort = 'ascending' | 'descending' | 'none';

/** The aria-sort of a column header for the current order. */
export function ariaSortOf(sort: SortState, key: string): AriaSort {
  return sort.key !== key ? 'none' : sort.dir === 'asc' ? 'ascending' : 'descending';
}
