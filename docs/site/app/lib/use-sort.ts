import { useState } from 'react';
import { nextSort, type Direction, type SortState } from './sort';

/** The order of a table held in the page, and whether the reader has changed it yet; the click handler is the one every sortable table uses. */
export function useSort<K extends string>(initial: SortState<K>, first: Record<K, Direction>): { sort: SortState<K>; touched: boolean; onSort: (key: K) => void } {
  const [state, setState] = useState({ sort: initial, touched: false });
  return { sort: state.sort, touched: state.touched, onSort: (key) => setState((now) => ({ sort: nextSort(now.sort, key, first), touched: true })) };
}
