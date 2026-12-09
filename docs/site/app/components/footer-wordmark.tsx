import { useEffect, useRef } from 'react';
import { WORDMARK } from './logo';

const LETTERS = WORDMARK.split(/(?=M)/);
const TRACE = 0.25;

/** The box holding every point of an absolute path (its end and control points), so the drawn glyphs are never cut. */
export function pathBox(d: string, pad = 0): { x: number; y: number; width: number; height: number } {
  const numbers = (d.match(/-?\d*\.?\d+/g) ?? []).map(Number);
  const xs = numbers.filter((_, index) => index % 2 === 0);
  const ys = numbers.filter((_, index) => index % 2 === 1);
  const x = Math.min(...xs) - pad;
  const y = Math.min(...ys) - pad;
  return { x, y, width: Math.max(...xs) + pad - x, height: Math.max(...ys) + pad - y };
}

const BOX = pathBox(WORDMARK, TRACE * 2);

/** The oversized vxc wordmark at the foot of the landing page, every glyph whole; it writes itself once, when scrolled into view: versatile.sh's footer-wordmark.tsx at a0c3c7f, which crops its own. */
export function FooterWordmark() {
  const stage = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const node = stage.current;
    if (!node) return;
    if (node.getBoundingClientRect().top < window.innerHeight) return;
    node.dataset.state = 'armed';
    const observer = new IntersectionObserver(
      ([entry]) => {
        if (!entry?.isIntersecting) return;
        node.dataset.state = 'drawn';
        observer.disconnect();
      },
      { threshold: 0.35 },
    );
    observer.observe(node);
    return () => observer.disconnect();
  }, []);

  return (
    <div ref={stage} aria-hidden="true" className="wordmark-stage">
      <svg viewBox={`${BOX.x} ${BOX.y} ${BOX.width} ${BOX.height}`}>
        {LETTERS.map((d, index) => (
          <g key={d} style={{ '--letter': index } as React.CSSProperties}>
            <path d={d} className="wordmark-ink" />
            <path d={d} pathLength={1} strokeWidth={TRACE} className="wordmark-trace" />
          </g>
        ))}
      </svg>
    </div>
  );
}
