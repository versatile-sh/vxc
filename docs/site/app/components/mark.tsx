import { useEffect, useRef, type CSSProperties, type ReactNode } from 'react';
import { findMark, hangsBelow, MARK_PAD_EM } from '@/lib/mark';

const MARK_STYLE = { '--mark-pad': `${MARK_PAD_EM}em` } as CSSProperties;

/** One word or short phrase of a headline on a skewed lime block that holds the letters and no more; the block draws in once when it scrolls into view, and reaches below the baseline for a word that hangs below it. A peek, when given, sits behind the block's top edge and changes no width. */
export function Mark({ peek, hangs = false, children }: { peek?: ReactNode; hangs?: boolean; children: ReactNode }) {
  const ref = useRef<HTMLSpanElement>(null);
  useEffect(() => {
    const el = ref.current;
    if (!el || typeof IntersectionObserver === 'undefined' || matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    if (el.getBoundingClientRect().top < window.innerHeight) return;
    el.dataset.draw = 'armed';
    const watch = new IntersectionObserver(
      ([entry]) => {
        if (!entry?.isIntersecting) return;
        el.dataset.draw = 'drawn';
        watch.disconnect();
      },
      { threshold: 0.6 },
    );
    watch.observe(el);
    return () => {
      watch.disconnect();
      delete el.dataset.draw;
    };
  }, []);
  return (
    <span ref={ref} className={hangs ? 'mark mark-deep' : 'mark'} style={MARK_STYLE}>
      {peek}
      <span className="mark-text">{children}</span>
    </span>
  );
}

function Run({ text }: { text: string }) {
  return text ? <span className="run">{text}</span> : null;
}

/** The line with the first whole occurrence of the word wrapped in a Mark, and the text around it in plain runs: a stylesheet may paint a gradient through the runs, never through the Mark, which is positioned, isolated and skewed. The line as it is when there is no word or it is not in the line. */
export function markWord(line: string, word?: string, peek?: ReactNode): ReactNode {
  const found = findMark(line, word);
  if (!found || !word) return line;
  return (
    <>
      <Run text={line.slice(0, found.index)} />
      <Mark peek={peek} hangs={hangsBelow(word)}>
        {word}
      </Mark>
      <Run text={line.slice(found.index + word.length)} />
    </>
  );
}
