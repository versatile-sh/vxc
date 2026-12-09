import { useEffect, useRef, type ReactNode } from 'react';

/** One word or short phrase of a headline on a skewed lime block; the text stays upright, and the block draws in once when it scrolls into view. An icon, when given, sits before the text and pops in with the block. */
export function Mark({ icon, children }: { icon?: ReactNode; children: ReactNode }) {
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
    <span ref={ref} className="mark">
      {icon ? <span className="mark-icon">{icon}</span> : null}
      {children}
    </span>
  );
}

function escape(word: string): string {
  return word.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

/** The line with the first whole occurrence of the word wrapped in a Mark; the line as it is when there is no word or it is not in the line. */
export function markWord(line: string, word?: string, icon?: ReactNode): ReactNode {
  if (!word) return line;
  const found = new RegExp(`(?<![\\p{L}\\p{N}-])${escape(word)}(?![\\p{L}\\p{N}-])`, 'u').exec(line);
  if (!found) return line;
  return (
    <>
      {line.slice(0, found.index)}
      <Mark icon={icon}>{word}</Mark>
      {line.slice(found.index + word.length)}
    </>
  );
}
