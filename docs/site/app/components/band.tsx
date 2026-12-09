import type { ReactNode } from 'react';

/** One section of a page: a rule across the page, and inside it the framed column whose edges are the page rails; before sits behind the frame, across the page. */
export function Band({ id, labelledBy, className, before, children }: { id?: string; labelledBy?: string; className?: string; before?: ReactNode; children: ReactNode }) {
  return (
    <section id={id} aria-labelledby={labelledBy} className={className ? `band ${className}` : 'band'}>
      {before}
      <div className="frame">{children}</div>
    </section>
  );
}
