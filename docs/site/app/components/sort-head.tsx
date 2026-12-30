import type { ReactNode, ThHTMLAttributes } from 'react';
import { Icon } from '@/kit';
import { ariaSortOf, type SortState } from '@/lib/sort';

type Attributes = ThHTMLAttributes<HTMLTableCellElement> & { [data: `data-${string}`]: string | boolean | undefined };

/** The header cell of a sortable column: one button for each order the column offers, a caret on the one in use and aria-sort on the cell. */
export function SortHead<K extends string>({ keys, sort, onSort, cell, children }: { keys: readonly (readonly [K, ReactNode])[]; sort: SortState<K>; onSort: (key: K) => void; cell?: Attributes; children?: ReactNode }) {
  const active = keys.find(([k]) => k === sort.key)?.[0];
  return (
    <th scope="col" {...cell} aria-sort={ariaSortOf(sort, active ?? '')}>
      <span className="bx-heads">
        {keys.map(([k, label]) => (
          <button key={k} type="button" className="bx-sort" data-key={k} data-on={k === active || undefined} data-up={(k === active && sort.dir === 'asc') || undefined} onClick={() => onSort(k)}>
            <span>{label}</span>
            <Icon name={k === active ? 'caret-down' : 'caret-up-down'} />
          </button>
        ))}
      </span>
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
