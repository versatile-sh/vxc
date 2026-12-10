import { useEffect, useId, useRef, useState, useSyncExternalStore, type CSSProperties, type RefObject } from 'react';
import { flushSync } from 'react-dom';
import { BRIM, BRIM_CUT } from '@/lib/brim';
import { paperFall } from '@/lib/paper-fall';
import { badge } from '@/lib/skin';
import type { Layer } from '@/lib/tower';

/** The mascot's head under one fedora, cut from the approved art: 2x and 3x WebP with a PNG fallback, at a fixed logical size so the page does not move when it loads; the face sits on the bar and the hat rises above it. Decoration only; the row it sits in names the tool. */
export function PetGlyph() {
  return (
    <picture>
      <source type="image/webp" srcSet="/pet/vx-platypus-glyph1-104.webp 2x, /pet/vx-platypus-glyph1-156.webp 3x" />
      <img className="pet-glyph" src="/pet/vx-platypus-glyph1-104.png" width={46} height={52} alt="" decoding="async" />
    </picture>
  );
}

/** The cut of the peek art: its size in pixels, where the centres of the four bands are from its top (the lime hat's dark band first), the tip of the bottom brim the preview tag hangs from, and the share of its height the paws hang below the top edge of the card. */
export const PEEK = {
  width: 963,
  height: 1222,
  bands: [191, 370, 537, 706],
  edge: 0.03,
  brim: { x: 790, y: 740 },
} as const;

const BRIM_GROWTH = 1.3;
const REACH_PER_BRIM = 130;
const NEXT_START = 0.2;
const START: readonly number[] = [1, 1, 1, 1];

/** How far above the bottom brim each hat's brim sits in the art, bottom hat first. */
const BRIM_RISE = [0, -167, -335, -512] as const;

/** How many art pixels each end of a brim may reach before its tip meets that edge of the window. */
export type Room = { left: number; right: number };

const OPEN: Room = { left: Infinity, right: Infinity };

const capOf = (fig: Element | null): Room => {
  if (!fig) return OPEN;
  const box = fig.getBoundingClientRect();
  const scale = box.width / PEEK.width;
  return { left: Math.max(0, BRIM_TIPS.left + box.left / scale), right: Math.max(0, (window.innerWidth - box.left) / scale - BRIM_TIPS.right) };
};

const grown = (brim: number) => (brim - 1) * REACH_PER_BRIM;

const reachOf = (brim: number, room: Room) => ({ left: Math.min(grown(brim), room.left), right: Math.min(grown(brim), room.right) });

const full = (brim: number, room: Room) => grown(brim) >= Math.max(room.left, room.right) - 0.5;

const memory: { brims: readonly number[]; fell: boolean } = { brims: START, fell: false };

const watchers = new Set<() => void>();

const watch = (watcher: () => void) => {
  watchers.add(watcher);
  return () => void watchers.delete(watcher);
};

const read = () => memory.brims;

const unread = () => START;

const grow = (next: readonly number[]) => {
  memory.brims = next;
  watchers.forEach((watcher) => watcher());
};

/** The widths of the four brims, bottom hat first: each time the visitor leaves the tab the lowest brim that has not yet met the edges of the window grows 1.3 times (a hat above starts at a fifth of the window at once), so it is already wider when they come back; once all four meet the edges the page is cut along the bottom brim and falls, once. Kept in memory only, so a reload starts over. */
export function useBrims(fig: RefObject<HTMLDivElement | null>) {
  const brims = useSyncExternalStore(watch, read, unread);
  const [room, setRoom] = useState<Room>(OPEN);
  useEffect(() => {
    const measure = () => setRoom(capOf(fig.current));
    measure();
    const leave = () => {
      const space = capOf(fig.current);
      const now = memory.brims;
      if (document.visibilityState === 'hidden') {
        const at = now.findIndex((brim) => !full(brim, space));
        if (at < 0) return;
        const most = 1 + Math.max(space.left, space.right) / REACH_PER_BRIM;
        const start = at > 0 && now[at]! - 1 < (most - 1) * NEXT_START ? 1 + (most - 1) * NEXT_START : now[at]! * BRIM_GROWTH;
        flushSync(() => grow(now.map((brim, index) => (index === at ? Math.min(start, most) : brim))));
        return;
      }
      if (memory.fell || !now.every((brim) => full(brim, space))) return;
      memory.fell = true;
      const line = fig.current?.querySelector('.pet-brim[data-hat="0"] .pet-brim-line');
      if (!line) return;
      const box = line.getBoundingClientRect();
      window.setTimeout(() => paperFall(box.top + box.height / 2), 700);
    };
    window.addEventListener('resize', measure);
    document.addEventListener('visibilitychange', leave);
    return () => {
      window.removeEventListener('resize', measure);
      document.removeEventListener('visibilitychange', leave);
    };
  }, [fig]);
  return { brims, room };
}

/** The stack of hats the art draws; the labels come from the layers, so a layer more or less than the art has would put a label on no hat. */
export const PEEK_HATS = PEEK.bands.length;

/** The two proportions the stylesheet needs to place the peek: its height over its width, and the share of it that stands below the top edge of the card. */
export const peekStyle = { '--pet-ratio': PEEK.height / PEEK.width, '--pet-edge': PEEK.edge } as CSSProperties;

const spanOf = (points: readonly (readonly number[])[], from: number) => Math.max(...points.map(([x]) => Math.abs(x! - from)));

const TIP_SHARE = 0.45;

const stretch = (points: readonly (readonly number[])[], from: number, reach: number, span: number) => {
  const off = (x: number) => x - from;
  const near = points.filter(([x]) => Math.abs(off(x!)) <= 3);
  const top = Math.min(...near.map(([, y]) => y!));
  const bottom = Math.max(...near.map(([, y]) => y!));
  const first = points.findIndex(([x]) => Math.abs(off(x!)) < span * TIP_SHARE);
  const ring = [...points.slice(first), ...points.slice(0, first)];
  const arc = ring.filter(([x]) => Math.abs(off(x!)) >= span * TIP_SHARE);
  const tip = arc.length && arc[0]![1]! > arc[arc.length - 1]![1]! ? [...arc].reverse() : arc;
  const side = Math.sign(off(tip[0]?.[0] ?? from)) || 1;
  const edge = from - side * 10;
  return [[edge, top], ...tip.map(([x, y]) => [x! + side * reach, y!]), [edge, bottom]].map(([x, y]) => `${x},${y}`).join(' ');
};

const LEFT_SPAN = spanOf(BRIM.outerLeft, BRIM_CUT.left);
const RIGHT_SPAN = spanOf(BRIM.outerRight, BRIM_CUT.right);

/** Where the bottom brim's tips are in the art when it has not grown. */
const BRIM_TIPS = { left: Math.min(...BRIM.outerLeft.map(([x]) => x!)), right: Math.max(...BRIM.outerRight.map(([x]) => x!)) };

/** The two ends of one hat's brim, drawn from the traced outline of the bottom brim raised to that hat and pushed out by reach art pixels on each side: the rounded tips move intact and only the part near the crown stretches, so the brim keeps its shape at any width. The bottom one lies over the art's cut, the others behind the art's own brims; a brim that spins turns to steel, its toothed edge runs and a light sweeps along it. */
function BrimEnds({ hat, reach, spin, tip }: { hat: number; reach: { left: number; right: number }; spin: boolean; tip?: RefObject<SVGPolygonElement | null> }) {
  const sheen = useId();
  const rise = BRIM_RISE[hat] ?? 0;
  return (
    <svg className="pet-brim" data-hat={hat} data-top={hat === 3 || undefined} data-blade={spin || undefined} viewBox={`0 0 ${PEEK.width} ${PEEK.height}`} aria-hidden="true">
      {spin ? (
        <defs>
          <linearGradient id={sheen} gradientUnits="userSpaceOnUse" x1="-260" y1="0" x2="0" y2="0">
            <stop offset="0" style={{ stopColor: 'var(--pet-steel-hi)' }} stopOpacity="0" />
            <stop offset="0.5" style={{ stopColor: 'var(--pet-steel-hi)' }} stopOpacity="0.45" />
            <stop offset="1" style={{ stopColor: 'var(--pet-steel-hi)' }} stopOpacity="0" />
            <animateTransform attributeName="gradientTransform" type="translate" from={`${BRIM_TIPS.left - reach.left} 0`} to={`${BRIM_TIPS.right + reach.right + 260} 0`} dur="0.45s" repeatCount="indefinite" />
          </linearGradient>
        </defs>
      ) : null}
      <g transform={`translate(0 ${rise})`}>
        <polygon ref={tip} className="pet-brim-line" points={stretch(BRIM.outerLeft, BRIM_CUT.left, reach.left, LEFT_SPAN)} />
        <polygon className="pet-brim-line" points={stretch(BRIM.outerRight, BRIM_CUT.right, reach.right, RIGHT_SPAN)} />
        <polygon className="pet-brim-fill" points={stretch(BRIM.fillLeft, BRIM_CUT.left, reach.left, LEFT_SPAN)} />
        <polygon className="pet-brim-fill" points={stretch(BRIM.fillRight, BRIM_CUT.right, reach.right, RIGHT_SPAN)} />
        {spin ? (
          <>
            <polygon className="pet-brim-steel" points={stretch(BRIM.fillLeft, BRIM_CUT.left, reach.left, LEFT_SPAN)} />
            <polygon className="pet-brim-steel" points={stretch(BRIM.fillRight, BRIM_CUT.right, reach.right, RIGHT_SPAN)} />
            <polygon className="pet-brim-teeth" points={stretch(BRIM.outerLeft, BRIM_CUT.left, reach.left, LEFT_SPAN)} />
            <polygon className="pet-brim-teeth" points={stretch(BRIM.outerRight, BRIM_CUT.right, reach.right, RIGHT_SPAN)} />
            <polygon fill={`url(#${sheen})`} points={stretch(BRIM.fillLeft, BRIM_CUT.left, reach.left, LEFT_SPAN)} />
            <polygon fill={`url(#${sheen})`} points={stretch(BRIM.fillRight, BRIM_CUT.right, reach.right, RIGHT_SPAN)} />
          </>
        ) : null}
      </g>
    </svg>
  );
}

const BLADE = 'vx-blade';

/** Where the brim cuts the hero headline, as a share of the headline's first line from its top; null while the brim does not reach it. */
export type Cut = number | null;

/** The cut the spinning brim makes in the hero headline, announced by the peek each time the brim grows or the window resizes. */
export function useBladeCut(): Cut {
  const [cut, setCut] = useState<Cut>(null);
  useEffect(() => {
    const on = (event: Event) => setCut((event as CustomEvent<Cut>).detail);
    window.addEventListener(BLADE, on);
    return () => window.removeEventListener(BLADE, on);
  }, []);
  return cut;
}

const bladeOf = (tip: Element | null): Cut => {
  const line = document.querySelector('h1.display .roman');
  if (!tip || !line) return null;
  const a = tip.getBoundingClientRect();
  const b = line.getBoundingClientRect();
  const y = a.top + a.height / 2;
  if (a.left > b.right || y < b.top || y > b.bottom) return null;
  return (y - b.top) / b.height;
};

/** Counts the pokes of the mascot; each one restarts its reaction. */
export function usePoke() {
  const [pokes, setPokes] = useState(0);
  return { pokes, poke: () => setPokes((n) => n + 1) };
}

/** The peek: the approved art, four fedoras and a face over two mitten paws, standing on the top edge of the card with a label on each hat's band, and one native button over it that pokes it. The layers run from the foundation up, so the last one is on the top hat. */
export function PetPeek({ layers, label, preview, pokes, onPoke }: { layers: readonly Layer[]; label: string; preview: string; pokes: number; onPoke: () => void }) {
  const hats = [...layers].reverse().slice(0, PEEK_HATS);
  const fig = useRef<HTMLDivElement>(null);
  const { brims, room } = useBrims(fig);
  const reaches = brims.map((brim) => reachOf(brim, room));
  const reach = reaches[0] ?? { left: 0, right: 0 };
  const brim = brims[0] ?? 1;
  const tipX = PEEK.brim.x + reach.right;
  const tip = useRef<SVGPolygonElement>(null);
  const [blade, setBlade] = useState(false);
  useEffect(() => {
    const check = () => {
      const cut = bladeOf(tip.current);
      setBlade(cut !== null);
      window.dispatchEvent(new CustomEvent<Cut>(BLADE, { detail: cut }));
    };
    check();
    window.addEventListener('resize', check);
    return () => window.removeEventListener('resize', check);
  }, [reach.left, reach.right]);
  return (
    <div className="pet-peek" data-poke={pokes === 0 ? undefined : pokes % 2 ? 'odd' : 'even'} style={{ '--brim': brim } as CSSProperties}>
      <div className="pet-fig" ref={fig} aria-hidden="true">
        {[3, 2, 1].map((hat) => (brims[hat]! > 1 ? <BrimEnds key={hat} hat={hat} reach={reaches[hat]!} spin={full(brims[hat]!, room)} /> : null))}
        <picture>
          <source type="image/webp" srcSet="/pet/vx-platypus-peek5-480.webp 2x, /pet/vx-platypus-peek5-720.webp 3x" />
          <img className="pet-art" src="/pet/vx-platypus-peek5-480.png" width={240} height={Math.round((PEEK.height / PEEK.width) * 240)} alt="" decoding="async" />
        </picture>
        <BrimEnds hat={0} reach={reach} spin={blade || full(brim, room)} tip={tip} />
        {hats.map((hat, index) => (
          <span key={hat.id} className="pet-label" data-top={hat.top || undefined} style={{ '--at': PEEK.bands[index]! / PEEK.height, '--i': index } as CSSProperties}>
            {hat.label}
          </span>
        ))}
        {hats.some((hat) => hat.preview) ? (
          <span className="pet-tag" style={{ '--tx': tipX / PEEK.width, '--ty': PEEK.brim.y / PEEK.height } as CSSProperties}>
            <span className={`${badge('planned')} pet-chip`}>{preview}</span>
          </span>
        ) : null}
      </div>
      <button
        type="button"
        className="pet-hit"
        aria-label={label}
        onClick={() => {
          onPoke();
        }}
      />
    </div>
  );
}
