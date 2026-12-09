import type { Layer } from './tower';

/** What the device offers, read once in the browser before the scene is downloaded. */
export type Hero3dEnv = { webgl2: boolean; reducedMotion: boolean; saveData: boolean; deviceMemory?: number };

/** The memory, in GB, at or under which the stack stays flat. */
export const LOW_MEMORY_GB = 4;

/** Whether the scene may run: WebGL 2, motion allowed, no data saver and more than a low-end device's memory; a browser that does not report its memory is trusted. */
export function wants3d(env: Hero3dEnv): boolean {
  if (!env.webgl2 || env.reducedMotion || env.saveData) return false;
  return env.deviceMemory === undefined || env.deviceMemory > LOW_MEMORY_GB;
}

type NavigatorHints = Navigator & { deviceMemory?: number; connection?: { saveData?: boolean } };

/** Reads the device hints from the browser; call it only after hydration. */
export function readHero3dEnv(win: Window = window): Hero3dEnv {
  const nav = win.navigator as NavigatorHints;
  const probe = win.document.createElement('canvas');
  const gl = probe.getContext('webgl2');
  gl?.getExtension('WEBGL_lose_context')?.loseContext();
  return {
    webgl2: gl !== null,
    reducedMotion: win.matchMedia('(prefers-reduced-motion: reduce)').matches,
    saveData: nav.connection?.saveData === true,
    deviceMemory: nav.deviceMemory,
  };
}

/** The body art in world units (y up, feet on 0): the cut-out is 669 by 857 px, the head axis sits at px 422 and the hat seat 90 px below the top. */
export const BODY = { width: 669, height: 857, headX: 422, seatY: 90, unit: 0.0078 } as const;

/** The same measures in world units. */
export const BODY_WORLD = {
  width: BODY.width * BODY.unit,
  height: BODY.height * BODY.unit,
  headOffset: (BODY.width / 2 - BODY.headX) * BODY.unit,
  seatY: (BODY.height - BODY.seatY) * BODY.unit,
} as const;

/** The measures of a fedora and of the stack, in world units and degrees. */
export const HAT3D = {
  brimR: 1.75,
  brimShrink: 0.06,
  crownShare: 0.6,
  crownHShare: 0.5,
  topCrownHShare: 0.62,
  brimThick: 0.05,
  seat: 0.05,
  oval: 1.1,
  tiltMax: 2.2,
  yawMax: 5,
  shiftMax: 0.035,
  lean: 9,
  headroom: 0.5,
  floor: 0.12,
  lift: 0.22,
  liftFollow: 0.45,
  modelHeight: 0.7,
} as const;

export type HatKind = 'base' | 'preview' | 'top';

export type HatSpec = {
  index: number;
  id: string;
  kind: HatKind;
  brimR: number;
  crownR: number;
  crownH: number;
  y: number;
  tiltX: number;
  tiltZ: number;
  yaw: number;
  shiftX: number;
  shiftZ: number;
  faceY: number;
  faceZ: number;
  seed: number;
};

/** The proportions of a hat model, as shares of its brim radius. */
export type HatShape = { crownShare: number; crownHShare: number; topCrownHShare: number };

/** The shape of the procedural fedora. */
export const FEDORA_SHAPE: HatShape = { crownShare: HAT3D.crownShare, crownHShare: HAT3D.crownHShare, topCrownHShare: HAT3D.topCrownHShare };

/** Hashes a string to a 32-bit seed. */
export function seedOf(text: string): number {
  let h = 2166136261;
  for (let i = 0; i < text.length; i++) h = Math.imul(h ^ text.charCodeAt(i), 16777619);
  return h >>> 0;
}

/** A deterministic generator of numbers in [0, 1). */
export function mulberry32(seed: number): () => number {
  let a = seed >>> 0;
  return () => {
    a = (a + 0x6d2b79f5) >>> 0;
    let t = a;
    t = Math.imul(t ^ (t >>> 15), t | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

const signed = (next: () => number) => next() * 2 - 1;

/** Places each layer from the seat of the first hat upward: every brim rests on the crown below, each hat a step narrower, with a small tilt, turn and shift drawn from the layer's own seed. */
export function hatSpecs(layers: readonly Layer[], shape: HatShape = FEDORA_SHAPE, seatY: number = BODY_WORLD.seatY): HatSpec[] {
  const specs: HatSpec[] = [];
  let y = seatY;
  layers.forEach((layer, index) => {
    const next = mulberry32(seedOf(layer.id));
    const brimR = HAT3D.brimR * (1 - HAT3D.brimShrink * index);
    const crownR = brimR * shape.crownShare;
    const crownH = brimR * (layer.top ? shape.topCrownHShare : shape.crownHShare);
    const pitch = crownH - HAT3D.seat;
    const faceY = layer.top ? crownH * 0.42 : pitch * 0.46;
    specs.push({
      index,
      id: layer.id,
      kind: layer.top ? 'top' : layer.preview ? 'preview' : 'base',
      brimR,
      crownR,
      crownH,
      y,
      tiltX: signed(next) * HAT3D.tiltMax,
      tiltZ: signed(next) * HAT3D.tiltMax,
      yaw: signed(next) * HAT3D.yawMax,
      shiftX: signed(next) * HAT3D.shiftMax * brimR,
      shiftZ: signed(next) * HAT3D.shiftMax * brimR,
      faceY,
      faceZ: crownR * (1 - 0.1 * (faceY / crownH)) * HAT3D.oval,
      seed: seedOf(layer.id),
    });
    y += pitch;
  });
  return specs;
}

export type Frame = { bottom: number; top: number; height: number; centre: number };

/** The vertical extent the camera must show: the floor under the feet to the top of the last crown plus room for the lift and the light. */
export function frameOf(specs: readonly HatSpec[]): Frame {
  const last = specs[specs.length - 1];
  const bottom = -HAT3D.floor;
  const top = (last ? last.y + last.crownH : BODY_WORLD.seatY) + HAT3D.headroom;
  return { bottom, top, height: top - bottom, centre: (top + bottom) / 2 };
}

/** The vertical field of view of the camera, in degrees. */
export const FOV = 18;

/** How far the camera stands from the axis so that the frame fills the canvas height. */
export function cameraDistance(frame: Frame, fov: number = FOV): number {
  return frame.height / 2 / Math.tan((fov * Math.PI) / 360);
}

/** The timing of the drop-in, in seconds. */
export const INTRO = { delay: 0.35, stagger: 0.16, fall: 0.44, hopOne: 0.2, hopTwo: 0.14, hopOneHeight: 0.11, hopTwoHeight: 0.035 } as const;

export type IntroPose = { started: boolean; fall: number; hop: number; squash: number };

/** The pose of the hat at `index` after `elapsed` seconds: the share of its fall left, the hop after the landing and the squash of its crown. */
export function introPose(elapsed: number, index: number): IntroPose {
  const s = elapsed - INTRO.delay - index * INTRO.stagger;
  if (s < 0) return { started: false, fall: 1, hop: 0, squash: 1 };
  if (s < INTRO.fall) {
    const u = s / INTRO.fall;
    return { started: true, fall: 1 - u * u, hop: 0, squash: 1 + 0.035 * u };
  }
  const a = s - INTRO.fall;
  const hopOne = a < INTRO.hopOne ? INTRO.hopOneHeight * Math.sin((Math.PI * a) / INTRO.hopOne) : 0;
  const b = a - INTRO.hopOne;
  const hopTwo = b >= 0 && b < INTRO.hopTwo ? INTRO.hopTwoHeight * Math.sin((Math.PI * b) / INTRO.hopTwo) : 0;
  return { started: true, fall: 0, hop: hopOne + hopTwo, squash: 1 - 0.09 * Math.exp(-a * 16) * Math.cos(a * 18) };
}

/** The time after which every hat of `count` has landed and settled. */
export function introEnd(count: number): number {
  return INTRO.delay + Math.max(0, count - 1) * INTRO.stagger + INTRO.fall + INTRO.hopOne + INTRO.hopTwo;
}

/** How far a hat starts above its seat so that it enters from outside the frame. */
export function dropHeight(spec: HatSpec, frame: Frame): number {
  return Math.max(0, frame.top + 0.8 - spec.y);
}

export type Sway = { yaw: number; x: number; roll: number };

/** The idle motion at `time` seconds: the whole stack turns slowly within 15 degrees and each hat above the first drifts a little behind the one below it. */
export function sway(time: number, index: number): Sway {
  const turn = Math.sin(time * 0.42) * 15;
  return {
    yaw: turn + Math.sin(time * 0.42 - index * 0.35) * 2.5,
    x: Math.sin(time * 0.7 + index * 0.55) * 0.012 * index,
    roll: Math.sin(time * 0.8 + index * 0.9) * 0.55,
  };
}

/** How high a hat is lifted while the hat `hovered` is under the pointer: that hat fully, the ones stacked on it by a share, the ones below not at all. */
export function liftTarget(index: number, hovered: number | null): number {
  if (hovered === null || index < hovered) return 0;
  return index === hovered ? HAT3D.lift : HAT3D.lift * HAT3D.liftFollow;
}

/** Moves `current` toward `target` at a rate independent of the frame time. */
export function damp(current: number, target: number, rate: number, dt: number): number {
  return current + (target - current) * (1 - Math.exp(-rate * dt));
}
