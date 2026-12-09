import { useEffect, useRef, type CSSProperties, type ReactNode } from 'react';
import { findMark, MARK_PAD_EM } from '@/lib/mark';

const MARK_STYLE = { '--mark-pad': `${MARK_PAD_EM}em` } as CSSProperties;

/** One word or short phrase of a headline on a skewed lime block; the block draws in once when it scrolls into view. A peek, when given, sits behind the block's top edge and changes no width. */
export function Mark({ peek, children }: { peek?: ReactNode; children: ReactNode }) {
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
    <span ref={ref} className="mark" style={MARK_STYLE}>
      {peek}
      <span className="mark-text">{children}</span>
    </span>
  );
}

/** The line with the first whole occurrence of the word wrapped in a Mark; the line as it is when there is no word or it is not in the line. */
export function markWord(line: string, word?: string, peek?: ReactNode): ReactNode {
  const found = findMark(line, word);
  if (!found || !word) return line;
  return (
    <>
      {line.slice(0, found.index)}
      <Mark peek={peek}>{word}</Mark>
      {line.slice(found.index + word.length)}
    </>
  );
}
