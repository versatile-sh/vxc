import type { ReactNode } from 'react';
import { Clay, PageHead, type ClayPiece } from '@/kit';

/** A page that has nothing to show but what happened: one piece, the words and, when there is one, the way out. */
export function Problem({ piece, name, say, children }: { piece: ClayPiece; name: ReactNode; say?: ReactNode; children?: ReactNode }) {
  return (
    <div className="k-wide vxc-lost">
      <Clay piece={piece} size="clamp(10rem, 24vw, 16rem)" first arrives />
      <PageHead name={name} say={say}>
        {children}
      </PageHead>
    </div>
  );
}
