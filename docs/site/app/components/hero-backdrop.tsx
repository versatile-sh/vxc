import type { CSSProperties } from 'react';

const FRAMES = [
  { half: 250, fade: 1 },
  { half: 305, fade: 0.8 },
  { half: 360, fade: 0.6 },
  { half: 415, fade: 0.45 },
  { half: 470, fade: 0.3 },
] as const;

const RATIO = 0.82;

/** The hero's backdrop: lime outlines of nested parallelograms leaning like the mark, centred on the card and fading outward, bleeding off the band at its right and bottom. Decoration only; the card sits on its own solid surface, so its text never meets the lime. */
export function HeroBackdrop() {
  return (
    <div className="hero-backdrop" aria-hidden="true">
      <svg viewBox="0 0 800 800" focusable="false">
        <g transform="translate(400 400) skewX(-12)">
          {FRAMES.map(({ half, fade }) => (
            <rect key={half} className="backdrop-band" style={{ '--fade': fade } as CSSProperties} x={-half} y={-half * RATIO} width={2 * half} height={2 * half * RATIO} />
          ))}
        </g>
      </svg>
    </div>
  );
}
