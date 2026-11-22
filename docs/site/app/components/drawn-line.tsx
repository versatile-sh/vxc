import { CURSOR, CURSOR_GAP } from '@/lib/headline';

type Outline = { text: string; unitsPerEm: number; width: number; letters: readonly { d: string; x: number }[] };

const RISE = 0.8;
const DROP = 0.14;

/** A headline sentence that writes itself letter by letter when the page opens, from letter start on, and with cursor ends in a blinking underscore: versatile.sh's drawn-line.tsx at a0c3c7f. */
export function DrawnLine({ outline, start = 0, cursor = false }: { outline: Outline; start?: number; cursor?: boolean }) {
  const em = outline.unitsPerEm;
  const width = outline.width + (cursor ? (CURSOR_GAP + CURSOR.width) * em : 0);
  return (
    <>
      <span className="sr-only">{outline.text}</span>
      <svg
        aria-hidden="true"
        focusable="false"
        viewBox={`0 ${-RISE * em} ${width} ${(RISE + DROP) * em}`}
        className="drawn-line"
        style={{ width: `${width / em}em`, height: `${RISE + DROP}em`, verticalAlign: `${-DROP}em` }}
      >
        <g transform="scale(1 -1)">
          {outline.letters.map((letter, index) => (
            <g key={letter.x} transform={`translate(${letter.x} 0)`} style={{ '--letter': start + index } as React.CSSProperties}>
              <path d={letter.d} className="drawn-ink" />
              <path d={letter.d} pathLength={1} className="drawn-trace" />
            </g>
          ))}
        </g>
        {cursor ? (
          <rect
            x={outline.width + CURSOR_GAP * em}
            y={-CURSOR.height * em}
            width={CURSOR.width * em}
            height={CURSOR.height * em}
            rx={CURSOR.radius * em}
            className="drawn-cursor"
          />
        ) : null}
      </svg>
    </>
  );
}
