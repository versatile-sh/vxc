import { useEffect, useRef, useState } from 'react';

export type CopyState = 'idle' | 'copied' | 'failed';

/** Copies text to the clipboard: the state is `copied` for holdMs afterwards, and `failed` when the browser has no clipboard or refuses. */
export function useCopy(text: string, holdMs: number): { state: CopyState; copy: () => void } {
  const [state, setState] = useState<CopyState>('idle');
  const timer = useRef(0);
  useEffect(() => () => window.clearTimeout(timer.current), []);
  const copy = () => {
    window.clearTimeout(timer.current);
    const write = typeof navigator !== 'undefined' && navigator.clipboard ? navigator.clipboard.writeText(text) : Promise.reject(new Error('no clipboard'));
    write.then(
      () => {
        setState('copied');
        timer.current = window.setTimeout(() => setState('idle'), holdMs);
      },
      () => setState('failed'),
    );
  };
  return { state, copy };
}
