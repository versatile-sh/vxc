import type { ProductId } from './product-glyph';

const SIZE = 48;
const UNIT = 5.2;
const COS = Math.cos(Math.PI / 6);
const SIN = Math.sin(Math.PI / 6);
const ELLIPSE = Math.sqrt(1.5);

type Tone = 'plain' | 'lime';
type Point = readonly [number, number];
type Shape = { kind: 'poly'; cls: string; pts: Point[] } | { kind: 'line'; cls: string; pts: Point[] } | { kind: 'disc'; tone: Tone; cx: number; cy: number; rx: number; ry: number; rise: number };

/** A point of the one isometric grid every illustration is drawn on: x runs right and down, y left and down, z up, in cells of UNIT. */
function at(x: number, y: number, z: number): Point {
  return [(x - y) * COS * UNIT, (x + y) * SIN * UNIT - z * UNIT];
}

function box(x: number, y: number, z: number, w: number, d: number, h: number, tone: Tone = 'plain'): Shape[] {
  const left = [at(x, y + d, z), at(x + w, y + d, z), at(x + w, y + d, z + h), at(x, y + d, z + h)];
  const right = [at(x + w, y, z), at(x + w, y + d, z), at(x + w, y + d, z + h), at(x + w, y, z + h)];
  const top = [at(x, y, z + h), at(x + w, y, z + h), at(x + w, y + d, z + h), at(x, y + d, z + h)];
  return [
    { kind: 'poly', cls: `iso iso-left-${tone}`, pts: left },
    { kind: 'poly', cls: `iso iso-right-${tone}`, pts: right },
    { kind: 'poly', cls: `iso iso-top-${tone}`, pts: top },
  ];
}

function disc(x: number, y: number, z: number, r: number, h: number, tone: Tone = 'plain'): Shape[] {
  const [cx, cy] = at(x, y, z);
  const rx = r * UNIT * ELLIPSE;
  return [{ kind: 'disc', tone, cx, cy, rx, ry: rx / Math.sqrt(3), rise: h * UNIT }];
}

function line(cls: string, ...list: [number, number, number][]): Shape[] {
  return [{ kind: 'line', cls, pts: list.map(([x, y, z]) => at(x, y, z)) }];
}

const hats = (): Shape[] => [
  ...disc(0, 0, 0, 2.1, 0.28),
  ...disc(0, 0, 0.28, 1.3, 0.82),
  ...disc(0, 0, 1.1, 2.1, 0.28),
  ...disc(0, 0, 1.38, 1.3, 0.82),
  ...disc(0, 0, 2.2, 2.1, 0.28, 'lime'),
  ...disc(0, 0, 2.48, 1.3, 0.9, 'lime'),
];

const test = (): Shape[] => [
  ...disc(1.6, -3.4, 0, 0.5, 3.2),
  ...disc(1.6, -3.4, 0, 0.5, 1.5, 'lime'),
  ...box(-2, -2, 0, 4, 4, 1.7),
  ...box(-1.5, -1.5, 1.7, 3, 3, 0.02, 'lime'),
  ...line('iso-check', [-0.5, 0.9, 1.74], [0.4, 0.9, 1.74], [0.4, -1.1, 1.74]),
];

const orchestrator = (): Shape[] => [
  ...line('iso-lane', [-0.8, -3, 0], [-0.8, -2.4, 0]),
  ...line('iso-lane', [-2.4, -2.4, 0], [0.8, -2.4, 0]),
  ...line('iso-lane', [-2.4, -2.4, 0], [-2.4, -1.8, 0]),
  ...line('iso-lane', [-0.8, -2.4, 0], [-0.8, -1.8, 0]),
  ...line('iso-lane', [0.8, -2.4, 0], [0.8, -1.8, 0]),
  ...box(-3, -1.8, 0, 1.2, 4.4, 0.5),
  ...box(-1.4, -1.8, 0, 1.2, 4.4, 0.5),
  ...box(0.2, -1.8, 0, 1.2, 4.4, 0.5),
  ...line('iso-lane', [-2.4, -1.2, 0.5], [-2.4, 1.4, 0.5]),
  ...line('iso-lane', [-0.8, -1.2, 0.5], [-0.8, 1.4, 0.5]),
  ...line('iso-lane', [0.8, -1.2, 0.5], [0.8, 1.4, 0.5]),
  ...box(-1.5, -4.4, 0, 1.4, 1.4, 1.4, 'lime'),
];

const runner = (): Shape[] => [
  ...box(-3.8, -1.2, 0, 7, 2.4, 0.4),
  ...line('iso-speed', [-3.2, -0.6, 0.45], [-1.2, -0.6, 0.45]),
  ...line('iso-speed', [-3.5, 0.1, 0.45], [-1.8, 0.1, 0.45]),
  ...line('iso-speed', [-3, 0.8, 0.45], [-1.9, 0.8, 0.45]),
  ...box(0.2, -0.8, 0.4, 2.2, 1.6, 1.5, 'lime'),
];

const scenes: Record<string, () => Shape[]> = { vxtest: test, vtc: orchestrator, shinsoku: runner, versatile: hats };

const text = (n: number) => n.toFixed(2);
const list = (pts: Point[], dx: number, dy: number) => pts.map(([x, y]) => `${text(x + dx)},${text(y + dy)}`).join(' ');

function bounds(shapes: Shape[]): { x: number; y: number } {
  const xs: number[] = [];
  const ys: number[] = [];
  for (const shape of shapes) {
    if (shape.kind === 'disc') {
      xs.push(shape.cx - shape.rx, shape.cx + shape.rx);
      ys.push(shape.cy - shape.rise - shape.ry, shape.cy + shape.ry);
    } else {
      for (const [x, y] of shape.pts) {
        xs.push(x);
        ys.push(y);
      }
    }
  }
  return { x: (Math.min(...xs) + Math.max(...xs)) / 2, y: (Math.min(...ys) + Math.max(...ys)) / 2 };
}

/** Whether a product has an isometric illustration. */
export function hasIllustration(id: string): id is ProductId {
  return Object.hasOwn(scenes, id);
}

/** One product as a small flat isometric illustration on the shared grid, centred in its box: three tones of the palette and a lime accent, drawn by hand in code, decoration only. */
export function ProductIllustration({ id, className }: { id: ProductId; className?: string }) {
  const shapes = scenes[id]!();
  const centre = bounds(shapes);
  const dx = SIZE / 2 - centre.x;
  const dy = SIZE / 2 - centre.y;
  return (
    <svg className={className ? `illustration ${className}` : 'illustration'} viewBox={`0 0 ${SIZE} ${SIZE}`} aria-hidden="true" focusable="false">
      {shapes.map((shape, index) => {
        if (shape.kind === 'poly') return <polygon key={index} className={shape.cls} points={list(shape.pts, dx, dy)} />;
        if (shape.kind === 'line') return <polyline key={index} className={shape.cls} points={list(shape.pts, dx, dy)} />;
        const cx = shape.cx + dx;
        const cy = shape.cy + dy;
        const body = `M${text(cx - shape.rx)},${text(cy - shape.rise)}L${text(cx - shape.rx)},${text(cy)}A${text(shape.rx)},${text(shape.ry)} 0 0 0 ${text(cx + shape.rx)},${text(cy)}L${text(cx + shape.rx)},${text(cy - shape.rise)}Z`;
        return (
          <g key={index}>
            <path className={`iso iso-left-${shape.tone}`} d={body} />
            <ellipse className={`iso iso-top-${shape.tone}`} cx={text(cx)} cy={text(cy - shape.rise)} rx={text(shape.rx)} ry={text(shape.ry)} />
          </g>
        );
      })}
    </svg>
  );
}
