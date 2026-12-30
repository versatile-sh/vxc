import { createContext, use, type ReactNode } from 'react';

/** The level the headings of the benchmarks start at: 3 below a heading of the page, 2 where they stand right under its title. */
export const TitleLevel = createContext<2 | 3>(3);

/** A heading of the benchmarks, or with `sub` one a step below. The level follows the page and the look stays. */
export function BenchTitle({ sub = false, className = '', children }: { sub?: boolean; className?: string; children: ReactNode }) {
  const Tag = `h${use(TitleLevel) + (sub ? 1 : 0)}` as 'h2' | 'h3' | 'h4';
  return <Tag className={`${sub ? 'bx-subtitle' : 'bx-title'} ${className}`.trim()}>{children}</Tag>;
}
