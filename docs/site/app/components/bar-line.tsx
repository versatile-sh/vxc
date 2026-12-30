import type { ReactNode } from 'react';
import { cx, vars } from '@/kit';

type Props = { share: number; children: ReactNode; name?: ReactNode; ours?: boolean | undefined; valueClass?: string };

/** One bar of a benchmark figure: an optional name, the track filled to `share` percent and the value beside it. */
export function BarLine({ share, children, name, ours, valueClass }: Props) {
  return (
    <span className="bx-line" data-ours={ours || undefined} data-named={name ? '' : undefined}>
      {name ? <span className="bx-name">{name}</span> : null}
      <span className="bx-track" aria-hidden="true">
        <i style={vars({ '--w': `${share}%` })} />
      </span>
      <span className={cx('bx-value', valueClass)}>{children}</span>
    </span>
  );
}
