import type { Layer } from './tower';

/** A 2D affine transform in the order of the CSS `matrix()` function: x' = a·x + c·y + e, y' = b·x + d·y + f. */
export type Mat = readonly [number, number, number, number, number, number];
export type Point = { x: number; y: number };

export const IDENTITY: Mat = [1, 0, 0, 1, 0, 0];

/** The transform that applies `n` first and `m` second. */
export function mul(m: Mat, n: Mat): Mat {
  return [
    m[0] * n[0] + m[2] * n[1],
    m[1] * n[0] + m[3] * n[1],
    m[0] * n[2] + m[2] * n[3],
    m[1] * n[2] + m[3] * n[3],
    m[0] * n[4] + m[2] * n[5] + m[4],
    m[1] * n[4] + m[3] * n[5] + m[5],
  ];
}

export const translate = (x: number, y: number): Mat => [1, 0, 0, 1, x, y];
export const scale = (x: number, y: number): Mat => [x, 0, 0, y, 0, 0];

/** A turn of `degrees`, clockwise on a screen whose y axis points down. */
export function rotate(degrees: number): Mat {
  const a = (degrees * Math.PI) / 180;
  const c = Math.cos(a);
  const s = Math.sin(a);
  return [c, s, -s, c, 0, 0];
}

export function apply(m: Mat, p: Point): Point {
  return { x: m[0] * p.x + m[2] * p.y + m[4], y: m[1] * p.x + m[3] * p.y + m[5] };
}

/** The measures of the official platypus art in its own pixels (y down): its size, the axis of the head, the row where a hat's crown meets the head and the row of the feet. */
export const BODY = { width: 669, height: 857, axisX: 417, seatY: 90, feetY: 848 } as const;

/** The proportions every hat shares, as shares of its brim radius unless a name says units. */
export const HAT = { brimToCrown: 1.7, ry: 0.15, thick: 0.034, taper: 0.74, gap: 3, bandFrom: 0.07, bandTo: 0.42, topBandFrom: 0.07, topBandTo: 0.36 } as const;

const RADII = [176, 166, 174, 160, 156, 170] as const;
const CROWNS = [0.4, 0.38, 0.41, 0.37, 0.39, 0.64] as const;
const CURLS = [0.07, 0.1, 0.05, 0.1, 0.06, 0.08] as const;
const TILTS = [2, -5, 5.5, -6, 4.5, -3] as const;
const SHIFTS = [0, 12, -11, 13, -10, 6] as const;

export type HatKind = 'base' | 'preview' | 'top';

export type HatSpec = {
  index: number;
  id: string;
  kind: HatKind;
  R: number;
  cr: number;
  ct: number;
  H: number;
  ry: number;
  cry: number;
  cryTop: number;
  thick: number;
  curl: number;
  bandFrom: number;
  bandTo: number;
  tilt: number;
  shift: number;
};

/** One spec per layer, bottom first: radii, crown heights, tilts and shifts come from fixed tables, so the stack is irregular and every load is the same. */
export function hatSpecs(layers: readonly Layer[]): HatSpec[] {
  return layers.map((layer, index) => {
    const top = layer.top;
    const R = RADII[index % RADII.length]!;
    const cr = R / HAT.brimToCrown;
    const ct = cr * HAT.taper;
    const H = R * (top ? CROWNS[CROWNS.length - 1]! : CROWNS[index % (CROWNS.length - 1)]!);
    return {
      index,
      id: layer.id,
      kind: top ? 'top' : layer.preview ? 'preview' : 'base',
      R,
      cr,
      ct,
      H,
      ry: R * HAT.ry,
      cry: cr * HAT.ry,
      cryTop: ct * HAT.ry,
      thick: R * HAT.thick,
      curl: R * CURLS[index % CURLS.length]!,
      bandFrom: top ? HAT.topBandFrom : HAT.bandFrom,
      bandTo: top ? HAT.topBandTo : HAT.bandTo,
      tilt: TILTS[index % TILTS.length]!,
      shift: SHIFTS[index % SHIFTS.length]!,
    };
  });
}

/** The distance, along the axis of a hat, from the centre of its brim to the point where the next hat's brim rests on its crown. */
export const crownRise = (spec: HatSpec): number => spec.H + HAT.gap;

export const GRAVITY = 5200;
export const LANDING = { first: 0.65, step: 0.24, margin: 330 } as const;
export const SWAY = { period: 4.6, lag: 0.5, ramp: 1.4, joints: [0.9, 1.1, 1.3, 1.5, 1.7, 2], body: 0.45, breath: 0.006, breathPeriod: 3.4 } as const;
export const LIFT = { distance: 26, stiffness: 260, damping: 22 } as const;
export const SQUASH = { depth: 0.17, rate: 7, frequency: 3.4, hop: 6 } as const;

export type Motion = { time: number; lifts: readonly number[]; animate: boolean };

export type HatPose = {
  index: number;
  visible: boolean;
  matrix: Mat;
  seat: Point;
  contact: Point;
  top: Point;
  tip: Point;
  fall: number;
  hop: number;
  squash: number;
};

export type StackPose = { body: Mat; hats: HatPose[] };

const smooth = (x: number) => {
  const t = Math.min(1, Math.max(0, x));
  return t * t * (3 - 2 * t);
};

/** The time at which the last hat has landed and its squash has died away. */
export function introEnd(count: number): number {
  return LANDING.first + Math.max(0, count - 1) * LANDING.step + 1.1;
}

/** The moment hat `index` starts to fall and lands, from the start of the intro, when it falls `drop` units. */
export function schedule(index: number, drop: number): { start: number; land: number; fall: number } {
  const fall = Math.sqrt((2 * drop) / GRAVITY);
  const land = LANDING.first + index * LANDING.step;
  return { start: land - fall, land, fall };
}

/** The pose of the stack with every hat standing on the one below it and no motion: where each hat sits and how high the stack reaches. */
function restFrames(specs: readonly HatSpec[]): { seats: Point[]; top: number } {
  let frame = translate(BODY.axisX, BODY.seatY);
  const seats: Point[] = [];
  let top = Number.POSITIVE_INFINITY;
  specs.forEach((spec, index) => {
    if (index > 0) frame = mul(frame, translate(0, -crownRise(specs[index - 1]!)));
    frame = mul(frame, mul(translate(spec.shift, 0), rotate(spec.tilt)));
    seats.push(apply(frame, { x: 0, y: 0 }));
    top = Math.min(top, apply(frame, { x: 0, y: -spec.H - spec.cryTop }).y);
  });
  return { seats, top };
}

/** The pose of the figure and of every hat at `motion.time`. Each hat is placed in the frame of the one below it, at the point of its crown where the next brim rests, so a hat can only ever stand on the crown under it. With `animate` off it is the final pose, still. */
export function stackPose(specs: readonly HatSpec[], motion: Motion): StackPose {
  const { seats, top: restTop } = restFrames(specs);
  const live = motion.animate;
  const time = motion.time;
  const settledAt = introEnd(specs.length);
  const idleFrom = settledAt - 0.6;
  const ramp = live ? smooth((time - idleFrom) / SWAY.ramp) : 0;
  const clock = live ? Math.max(0, time - idleFrom) : 0;
  const omega = (2 * Math.PI) / SWAY.period;
  const timing = specs.map((_, index) => {
    const drop = Math.max(1, seats[index]!.y - restTop + LANDING.margin);
    return { drop, ...schedule(index, drop) };
  });
  let dip = 0;
  if (live) for (const t of timing) if (time >= t.land) dip += 0.011 * Math.exp(-9 * (time - t.land)) * Math.cos(2 * Math.PI * 2.6 * (time - t.land));
  const breath = SWAY.breath * ramp * Math.sin((2 * Math.PI * clock) / SWAY.breathPeriod);
  const bodyTurn = ramp * SWAY.body * Math.sin(omega * clock);
  const root = mul(translate(BODY.axisX, BODY.feetY), mul(rotate(bodyTurn), mul(scale(1, 1 - dip + breath), translate(-BODY.axisX, -BODY.feetY))));
  let anchor = mul(root, translate(BODY.axisX, BODY.seatY));
  const hats: HatPose[] = [];
  specs.forEach((spec, index) => {
    const t = timing[index]!;
    const visible = !live || time >= t.start;
    const s = time - t.land;
    let fall = 0;
    let sx = 1;
    let sy = 1;
    let hop = 0;
    if (live && visible) {
      if (s < 0) {
        const p = (time - t.start) / t.fall;
        fall = t.drop * (1 - p * p);
        sy = 1 + 0.08 * p * p;
        sx = sy ** -0.5;
      } else {
        const decay = Math.exp(-SQUASH.rate * s);
        sy = 1 - SQUASH.depth * decay * Math.cos(2 * Math.PI * SQUASH.frequency * s);
        sx = sy ** -0.55;
        hop = Math.max(0, SQUASH.hop * decay * Math.sin(2 * Math.PI * SQUASH.frequency * s));
      }
    }
    const lift = motion.lifts[index] ?? 0;
    const idle = ramp * SWAY.joints[index % SWAY.joints.length]! * Math.sin(omega * clock - SWAY.lag * index);
    const frame = mul(anchor, mul(translate(spec.shift, -lift - fall - hop), rotate(spec.tilt + idle)));
    const matrix = mul(frame, scale(sx, sy));
    const rise = crownRise(spec) * sy;
    hats.push({
      index,
      visible,
      matrix,
      seat: apply(frame, { x: 0, y: 0 }),
      contact: apply(frame, { x: 0, y: -rise }),
      top: apply(matrix, { x: 0, y: -spec.H }),
      tip: apply(matrix, { x: spec.R, y: -spec.curl }),
      fall,
      hop,
      squash: sy,
    });
    anchor = mul(frame, translate(0, -rise));
  });
  return { body: root, hats };
}

/** The pose a hit area follows: the same sway and landing as `stackPose`, but never a hover lift, so a hat that lifts leaves the ground under the pointer where it was and the pointer cannot be handed to the hat below. */
export function groundedPose(specs: readonly HatSpec[], motion: Motion): StackPose {
  return stackPose(specs, { ...motion, lifts: [] });
}

/** The stage in scene units: the figure, the stack with room for its sway, a hover lift and the glow above it, and a column on the right for the chips. */
export type Scene = { left: number; top: number; width: number; height: number };

export const SCENE_WIDTH = 1100;
export const GLOW_MARGIN = 80;

/** The scene that holds every pose of the stack: the figure's box, widened to the chip column, and tall enough for the highest crown over one sway period with the lowest hat lifted. */
export function sceneOf(specs: readonly HatSpec[]): Scene {
  let top: number = BODY.seatY;
  const lifts = specs.map((_, index) => (index === 0 ? LIFT.distance : 0));
  const settled = introEnd(specs.length);
  for (let step = 0; step <= 240; step++) {
    const pose = stackPose(specs, { time: settled + (step / 240) * SWAY.period * 2, lifts, animate: true });
    pose.hats.forEach((hat, index) => {
      const spec = specs[index]!;
      top = Math.min(top, apply(hat.matrix, { x: 0, y: -spec.H - spec.cryTop - spec.thick }).y);
    });
  }
  const edge = Math.floor(top - GLOW_MARGIN);
  return { left: 0, top: edge, width: SCENE_WIDTH, height: BODY.height - edge };
}

const round = (n: number) => Math.round(n * 1000) / 1000;

/** The CSS `transform` of an element whose origin is a scene point: a translation in the scene unit `--u` and the linear part of `m`. */
export function cssTransform(m: Mat, scene: Scene): string {
  return `translate(calc(var(--u) * ${round(m[4] - scene.left)}), calc(var(--u) * ${round(m[5] - scene.top)})) matrix(${round(m[0])}, ${round(m[1])}, ${round(m[2])}, ${round(m[3])}, 0, 0)`;
}

/** A hover lift spring, advanced in place by `dt` seconds toward `target`. */
export type Spring = { value: number; velocity: number };

export function stepSpring(spring: Spring, target: number, dt: number): void {
  const steps = Math.max(1, Math.ceil(dt / (1 / 240)));
  const h = dt / steps;
  for (let i = 0; i < steps; i++) {
    const force = LIFT.stiffness * (target - spring.value) - LIFT.damping * spring.velocity;
    spring.velocity += force * h;
    spring.value += spring.velocity * h;
  }
}
