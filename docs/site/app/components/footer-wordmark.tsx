import { useEffect, useRef } from 'react';
import { WORDMARK } from './logo';

const LETTERS = WORDMARK.split(/(?=M)/);

/** The oversized vxc wordmark at the foot of the landing page, cropped above its base; it writes itself once, when scrolled into view: versatile.sh's footer-wordmark.tsx at a0c3c7f. */
export function FooterWordmark() {
  const stage = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const node = stage.current;
    if (!node) return;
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
      <svg viewBox="-2 -53 169 43">
        {LETTERS.map((d, index) => (
          <g key={d} style={{ '--letter': index } as React.CSSProperties}>
            <path d={d} className="wordmark-ink" />
            <path d={d} pathLength={1} className="wordmark-trace" />
          </g>
        ))}
      </svg>
    </div>
  );
}
