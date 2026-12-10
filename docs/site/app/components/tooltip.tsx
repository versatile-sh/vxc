import { useEffect, useId, useRef, useState, type CSSProperties, type ReactNode } from 'react';

type Place = { top: number; left: number; arrow: number; side: 'top' | 'bottom' };

const GAP = 8;

const MARGIN = 8;

const OPEN = 'vx-tip-open';

/** The design system's one tooltip: a short explanation that opens on hover or keyboard focus of the control it wraps and names itself to it with aria-describedby. It never takes the pointer, so it cannot block a click; Escape closes it until the pointer or focus comes back; it opens below the control or flips above it, kept inside the screen, with a small arrow that stays on the control. One is open at a time, and a click never pins one open: only keyboard focus does. The control is given by a render prop that receives the id to describe itself with. */
export function Tooltip({ text, children }: { text: ReactNode; children: (describedBy: string) => ReactNode }) {
  const id = useId();
  const host = useRef<HTMLSpanElement>(null);
  const tip = useRef<HTMLSpanElement>(null);
  const [place, setPlace] = useState<Place | null>(null);
  const [hover, setHover] = useState(false);
  const [focus, setFocus] = useState(false);
  const [dismissed, setDismissed] = useState(false);
  const active = hover || focus;
  const shown = active && !dismissed && place !== null;
  useEffect(() => {
    if (!active) return;
    const close = (event: KeyboardEvent) => {
      if (event.key === 'Escape') setDismissed(true);
    };
    const other = (event: Event) => {
      if ((event as CustomEvent<string>).detail === id) return;
      setHover(false);
      setFocus(false);
    };
    document.addEventListener('keydown', close);
    document.addEventListener(OPEN, other);
    return () => {
      document.removeEventListener('keydown', close);
      document.removeEventListener(OPEN, other);
    };
  }, [active, id]);
  const open = () => {
    setDismissed(false);
    document.dispatchEvent(new CustomEvent(OPEN, { detail: id }));
    const anchor = host.current?.getBoundingClientRect();
    const box = tip.current;
    if (!anchor || !box) return;
    const width = box.offsetWidth;
    const height = box.offsetHeight;
    const centre = anchor.left + anchor.width / 2;
    const left = Math.max(MARGIN, Math.min(centre - width / 2, window.innerWidth - width - MARGIN));
    const below = anchor.bottom + GAP + height <= window.innerHeight - MARGIN || anchor.top - GAP - height < MARGIN;
    setPlace({ top: below ? anchor.bottom + GAP : anchor.top - GAP - height, left, arrow: centre - left, side: below ? 'bottom' : 'top' });
  };
  return (
    <span
      ref={host}
      className="tip-host"
      onPointerEnter={() => {
        open();
        setHover(true);
      }}
      onPointerLeave={() => setHover(false)}
      onFocus={(event) => {
        if (!(event.target instanceof Element) || !event.target.matches(':focus-visible')) return;
        open();
        setFocus(true);
      }}
      onBlur={() => setFocus(false)}
    >
      {children(id)}
      <span ref={tip} role="tooltip" id={id} className="tip bubble-word" data-open={shown || undefined} data-side={place?.side} style={place ? ({ top: place.top, left: place.left, '--arrow': `${place.arrow}px` } as CSSProperties) : undefined}>
        {text}
      </span>
    </span>
  );
}
