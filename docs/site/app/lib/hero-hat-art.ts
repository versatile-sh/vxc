import { HAT, type HatSpec } from './hero-stack';

export type HatShape =
  | { kind: 'path'; className: string; d: string }
  | { kind: 'ellipse'; className: string; cx: number; cy: number; rx: number; ry: number };

const n = (value: number) => String(Math.round(value * 100) / 100);

const path = (className: string, ...parts: Array<string | number>): HatShape => ({
  kind: 'path',
  className,
  d: parts.map((part) => (typeof part === 'number' ? n(part) : part)).join(' '),
});

/** The half width of the crown at height `h` above the brim: the crown narrows from its base to its top. */
export function crownHalfWidth(spec: HatSpec, h: number): number {
  return spec.cr - (spec.cr - spec.ct) * (h / spec.H);
}

/** The flat shapes of one hat in its own frame, back to front: the origin is the centre of the brim's upper face and y points down. Every measure comes from the spec, so the art and the point where the next hat rests are the same numbers. */
export function hatShapes(spec: HatSpec): HatShape[] {
  const { R, ry, thick, curl, H, cr, ct, cry, cryTop } = spec;
  const front = (dy: number): Array<string | number> => [
    'C', -R * 0.99, ry * 0.62 + dy, -R * 0.52, ry + dy, 0, ry + dy, 'C', R * 0.52, ry + dy, R * 0.99, ry * 0.62 + dy, R,
  ];
  const brimEdge = path(
    'hat-edge',
    'M', -R, -curl, ...front(0), -curl, 'L', R, -curl + thick, 'C', R * 0.99, ry * 0.62 + thick, R * 0.52, ry + thick, 0, ry + thick, 'C', -R * 0.52, ry + thick, -R * 0.99, ry * 0.62 + thick, -R, -curl + thick, 'Z',
  );
  const brimTop = path(
    'hat-brim',
    'M', -R, -curl, ...front(0), -curl, 'C', R * 0.78, -ry * 1.1, R * 0.4, -ry, 0, -ry, 'C', -R * 0.4, -ry, -R * 0.78, -ry * 1.1, -R, -curl, 'Z',
  );
  const seat: HatShape = { kind: 'ellipse', className: 'hat-seat', cx: 0, cy: ry * 0.12, rx: cr * 1.1, ry: cry * 1.5 };
  const crown = path(
    'hat-crown',
    'M', -cr, 0, 'C', -cr, -H * 0.35, -ct * 1.04, -H * 0.7, -ct, -H, 'A', ct, cryTop, 0, 0, 0, ct, -H, 'C', ct * 1.04, -H * 0.7, cr, -H * 0.35, cr, 0, 'A', cr, cry, 0, 0, 1, -cr, 0, 'Z',
  );
  const pinch = (side: number): HatShape =>
    path(
      'hat-pinch',
      'M', side * ct * 0.8, -H + cryTop * 0.5, 'Q', side * ct * 0.66, -H + cryTop + H * 0.1, side * ct * 0.5, -H + cryTop * 1.1 + H * 0.36, 'Q', side * ct * 0.38, -H + cryTop + H * 0.1, side * ct * 0.8, -H + cryTop * 0.5, 'Z',
    );
  const xAt = (h: number) => crownHalfWidth(spec, h);
  const lower = spec.bandFrom * H;
  const upper = spec.bandTo * H;
  const ryAt = (h: number) => cry * (xAt(h) / cr);
  const band = path(
    'hat-band',
    'M', -xAt(upper), -upper, 'A', xAt(upper), ryAt(upper), 0, 0, 0, xAt(upper), -upper, 'L', xAt(lower), -lower, 'A', xAt(lower), ryAt(lower), 0, 0, 1, -xAt(lower), -lower, 'Z',
  );
  const bandLit = path('hat-band-lit', 'M', -xAt(upper), -upper, 'A', xAt(upper), ryAt(upper), 0, 0, 0, xAt(upper), -upper);
  const w = ct * 0.2;
  const dent = cryTop * 0.4;
  const top = path(
    'hat-top',
    'M', -ct, -H, 'C', -ct, -H - cryTop * 0.56, -ct * 0.5, -H - cryTop, -w, -H - cryTop, 'Q', -w * 0.4, -H - cryTop, 0, -H - cryTop + dent, 'Q', w * 0.4, -H - cryTop, w, -H - cryTop,
    'C', ct * 0.5, -H - cryTop, ct, -H - cryTop * 0.56, ct, -H, 'C', ct, -H + cryTop * 0.56, ct * 0.5, -H + cryTop, w, -H + cryTop, 'Q', w * 0.4, -H + cryTop, 0, -H + cryTop - dent * 1.5,
    'Q', -w * 0.4, -H + cryTop, -w, -H + cryTop, 'C', -ct * 0.5, -H + cryTop, -ct, -H + cryTop * 0.56, -ct, -H, 'Z',
  );
  const crease = path('hat-crease', 'M', 0, -H - cryTop + dent, 'Q', -w * 0.95, -H, 0, -H + cryTop - dent * 1.5, 'Q', w * 0.95, -H, 0, -H - cryTop + dent, 'Z');
  return [brimEdge, brimTop, seat, crown, pinch(-1), pinch(1), band, bandLit, top, crease];
}

const SILHOUETTE = new Set(['hat-edge', 'hat-brim', 'hat-crown', 'hat-top']);

/** The outline of a hat for hit testing: the shapes that make up its silhouette, with no inner detail. */
export function hatSilhouette(spec: HatSpec): HatShape[] {
  return hatShapes(spec).filter((shape) => SILHOUETTE.has(shape.className));
}

/** The box of a hat's art in its own frame, with a margin for the stroke. */
export function hatBox(spec: HatSpec): { x: number; y: number; width: number; height: number } {
  const pad = 4;
  const top = -spec.H - spec.cryTop - pad;
  const bottom = spec.ry + spec.thick + pad;
  return { x: -spec.R - pad, y: top, width: 2 * (spec.R + pad), height: bottom - top };
}

/** The proportions the stack states in words: the brim is wider than the crown by this factor. */
export const BRIM_TO_CROWN = HAT.brimToCrown;
