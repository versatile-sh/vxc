import { useEffect, useRef, useState } from 'react';

export type CopyState = 'idle' | 'copied' | 'failed';

/** Copies text to the clipboard: the state is `copied` for holdMs afterwards, and `failed` when the browser has no clipboard or refuses. The state belongs to the text that was copied, so a control that changes its text starts again at `idle`. */
export function useCopy(text: string, holdMs: number): { state: CopyState; copy: () => void } {
  const [result, setResult] = useState<{ state: CopyState; text: string } | null>(null);
  const state: CopyState = result && result.text === text ? result.state : 'idle';
  const timer = useRef(0);
  useEffect(() => () => window.clearTimeout(timer.current), []);
  const copy = () => {
    window.clearTimeout(timer.current);
    const write = typeof navigator !== 'undefined' && navigator.clipboard ? navigator.clipboard.writeText(text) : Promise.reject(new Error('no clipboard'));
    write.then(
      () => {
        setResult({ state: 'copied', text });
        timer.current = window.setTimeout(() => setResult(null), holdMs);
      },
      () => setResult({ state: 'failed', text }),
    );
  };
  return { state, copy };
}
