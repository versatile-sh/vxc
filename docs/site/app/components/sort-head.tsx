import type { ReactNode, ThHTMLAttributes } from 'react';
import { ArrowDown, ArrowUp, ChevronsUpDown } from 'lucide-react';
import { ariaSortOf, type SortState } from '@/lib/sort';
import { Tooltip } from './tooltip';

type Attributes = ThHTMLAttributes<HTMLTableCellElement> & { [data: `data-${string}`]: string | boolean | undefined };

/** The header cell of a sortable column, the one every sortable table uses: a button with the column name and a caret (up or down on the sorted column, a faint pair on the others), aria-sort on the cell; the tip, when given, is the tooltip of the button; children sit after it. */
export function SortHead<K extends string>({ k, sort, onSort, label, tip, cell, children }: { k: K; sort: SortState<K>; onSort: (key: K) => void; label: ReactNode; tip?: ReactNode; cell?: Attributes; children?: ReactNode }) {
  const on = sort.key === k;
  const button = (describedBy?: string) => (
    <button type="button" className="grid-sort" aria-describedby={describedBy} onClick={() => onSort(k)}>
      <span>{label}</span>
      {on ? sort.dir === 'asc' ? <ArrowUp aria-hidden="true" /> : <ArrowDown aria-hidden="true" /> : <ChevronsUpDown aria-hidden="true" data-idle="" />}
    </button>
  );
  return (
    <th scope="col" {...cell} aria-sort={ariaSortOf(sort, k)}>
      {tip ? <Tooltip text={tip}>{button}</Tooltip> : button()}
      {children}
    </th>
  );
}

/** What a screen reader hears when a table is sorted again: empty until the reader first changes the order, so nothing is announced on load. */
export function SortStatus({ text }: { text: string }) {
  return (
    <span className="sr-only" role="status">
      {text}
    </span>
  );
}
