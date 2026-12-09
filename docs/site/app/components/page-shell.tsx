import type { ComponentProps, ReactNode } from 'react';
import { Band } from '@/components/band';
import { noOrphan } from '@/lib/headline';
import { markWord } from './mark';

/** The container of a page outside the docs: a plain element, so the page's own main is the only main landmark and the header and the footer stay outside it. */
export function PageShell({ ref: _ref, className, ...props }: ComponentProps<'main'>) {
  return <div id="nd-home-layout" {...props} className={className ? `flex flex-1 flex-col ${className}` : 'flex flex-1 flex-col'} />;
}

/** The first band of a page outside the docs: one headline in two lines, a lead and whatever acts on it. */
export function PageHead({ lines, lead, mark, children }: { lines: [string, string]; lead: string; mark?: string; children?: ReactNode }) {
  return (
    <Band className="page-head">
      <div className="page-copy">
        <h1 className="headline page-title">
          <span className="roman">{markWord(noOrphan(lines[0]), mark)}</span>
          <span className="answer">{markWord(noOrphan(lines[1]), mark)}</span>
        </h1>
        <p className="lead">{lead}</p>
        {children}
      </div>
    </Band>
  );
}
