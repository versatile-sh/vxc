import { type BufferGeometry, Float32BufferAttribute, LatheGeometry, Vector2 } from 'three';
import { HAT3D, type HatSpec } from '@/lib/hero3d';

const CROWN_SEGMENTS = 96;
const BRIM_SEGMENTS = 128;
const BACK = Math.PI;
const WALL_TAPER = 0.1;
const FILLET_H = 0.1;
const FILLET_R = 0.12;
const DOME = 0.02;
const CREASE = { sigma: 0.2, depth: 0.13, wall: 0.15 };
const PINCH = { angle: 0.6, sigma: 0.2, depth: 0.13, drop: 0.035 };
const BAND = { from: 0.04, to: 0.19, lift: 0.02 };
const CURL = { side: 0.085, front: 0.04, back: 0.015, rise: 0.02 };

const clamp01 = (v: number) => Math.min(1, Math.max(0, v));
const smooth = (a: number, b: number, x: number) => {
  const t = clamp01((x - a) / (b - a));
  return t * t * (3 - 2 * t);
};
const gauss = (distance: number, sigma: number) => Math.exp(-0.5 * (distance / sigma) ** 2);
const wallRadius = (t: number) => 1 - WALL_TAPER * t;

/** The crown outline from its base to its apex, as radius and height shares of the crown. */
export function crownProfile(): Vector2[] {
  const points: Vector2[] = [];
  const wallTop = 1 - FILLET_H;
  for (let i = 0; i <= 14; i++) {
    const y = (wallTop * i) / 14;
    points.push(new Vector2(wallRadius(y), y));
  }
  const filletCentre = wallRadius(wallTop) - FILLET_R;
  for (let j = 1; j <= 8; j++) {
    const a = (j / 8) * (Math.PI / 2);
    points.push(new Vector2(filletCentre + FILLET_R * Math.cos(a), wallTop + FILLET_H * Math.sin(a)));
  }
  for (let k = 1; k <= 12; k++) {
    const r = filletCentre * (1 - k / 12);
    points.push(new Vector2(r, 1 + DOME * (1 - (r / filletCentre) ** 2)));
  }
  return points;
}

/** Averages the normals of vertices that share a position, so a seam or an apex of a lathe shades as one surface. */
export function weldNormals(geometry: BufferGeometry): void {
  geometry.computeVertexNormals();
  const position = geometry.getAttribute('position');
  const normal = geometry.getAttribute('normal');
  const groups = new Map<string, number[]>();
  for (let i = 0; i < position.count; i++) {
    const key = `${Math.round(position.getX(i) * 1e4)},${Math.round(position.getY(i) * 1e4)},${Math.round(position.getZ(i) * 1e4)}`;
    const group = groups.get(key);
    if (group) group.push(i);
    else groups.set(key, [i]);
  }
  for (const ids of groups.values()) {
    if (ids.length < 2) continue;
    let nx = 0;
    let ny = 0;
    let nz = 0;
    for (const id of ids) {
      nx += normal.getX(id);
      ny += normal.getY(id);
      nz += normal.getZ(id);
    }
    const length = Math.hypot(nx, ny, nz) || 1;
    for (const id of ids) normal.setXYZ(id, nx / length, ny / length, nz / length);
  }
  normal.needsUpdate = true;
}

function paint(geometry: BufferGeometry, shade: (x: number, y: number, z: number, index: number) => number): void {
  const position = geometry.getAttribute('position');
  const colors = new Float32Array(position.count * 3);
  for (let i = 0; i < position.count; i++) {
    const value = shade(position.getX(i), position.getY(i), position.getZ(i), i);
    colors.set([value, value, value], i * 3);
  }
  geometry.setAttribute('color', new Float32BufferAttribute(colors, 3));
}

/** The crown of a hat: a lathe of the outline with the centre crease and the two front pinches pressed in, its base shadowed by the brim and, under another hat's brim, its top as well. */
export function crownGeometry(spec: Pick<HatSpec, 'crownR' | 'crownH'>, covered: boolean): BufferGeometry {
  const { crownR, crownH } = spec;
  const outline = crownProfile().map((p) => new Vector2(p.x * crownR, p.y * crownH));
  const geometry = new LatheGeometry(outline, CROWN_SEGMENTS, BACK, Math.PI * 2);
  const position = geometry.getAttribute('position');
  for (let i = 0; i < position.count; i++) {
    const x = position.getX(i);
    let y = position.getY(i);
    const z = position.getZ(i);
    const t = y / crownH;
    const r2 = x * x + z * z;
    const along = r2 > 1e-9 ? (z * z) / r2 : 1;
    const crease = gauss(x, CREASE.sigma * crownR);
    y -= CREASE.depth * crownH * smooth(0.55, 1, t) * crease;
    let inward = CREASE.wall * smooth(0.25, 0.95, t) * crease * along;
    const phi = Math.atan2(x, z);
    for (const side of [-1, 1]) {
      const g = gauss(phi - side * PINCH.angle, PINCH.sigma);
      inward += PINCH.depth * smooth(0.5, 0.92, t) * g;
      y -= PINCH.drop * crownH * g * smooth(0.85, 1, t);
    }
    position.setXYZ(i, x * (1 - inward), y, z * (1 - inward));
  }
  weldNormals(geometry);
  paint(geometry, (_x, y) => {
    const t = y / crownH;
    return 1 - 0.35 * (1 - smooth(0, 0.14, t)) - (covered ? 0.5 * smooth(0.7, 1, t) : 0);
  });
  return geometry;
}

/** The brim: a lathe of a rounded section, its sides curled up on a sine of the angle, the front dipped and the back lifted a touch; the underside is shaded darker. */
export function brimGeometry(spec: Pick<HatSpec, 'crownR' | 'brimR'>): BufferGeometry {
  const { crownR, brimR } = spec;
  const e = HAT3D.brimThick / 2;
  const inner = crownR * 0.9;
  const edge = brimR - e;
  const rise = (r: number) => CURL.rise * clamp01((r - crownR) / (brimR - crownR)) ** 2;
  const outline: Vector2[] = [];
  for (let i = 0; i <= 9; i++) {
    const r = inner + ((edge - inner) * i) / 9;
    outline.push(new Vector2(r, -e + rise(r)));
  }
  for (let j = 1; j <= 6; j++) {
    const a = -Math.PI / 2 + (Math.PI * j) / 6;
    outline.push(new Vector2(edge + e * Math.cos(a), e * Math.sin(a) + rise(brimR)));
  }
  for (let i = 1; i <= 9; i++) {
    const r = edge - ((edge - inner) * i) / 9;
    outline.push(new Vector2(r, e + rise(r)));
  }
  const geometry = new LatheGeometry(outline, BRIM_SEGMENTS, BACK, Math.PI * 2);
  const position = geometry.getAttribute('position');
  const flat = new Float32Array(position.count);
  for (let i = 0; i < position.count; i++) {
    const x = position.getX(i);
    const z = position.getZ(i);
    flat[i] = position.getY(i);
    const u = clamp01((Math.hypot(x, z) - crownR) / (brimR - crownR));
    const phi = Math.atan2(x, z);
    const side = Math.sin(phi) ** 2;
    const front = Math.max(0, Math.cos(phi)) ** 2;
    const back = Math.max(0, -Math.cos(phi));
    position.setY(i, position.getY(i) + brimR * (CURL.side * side * u ** 1.8 - CURL.front * front * u ** 1.6 + CURL.back * back * u));
  }
  weldNormals(geometry);
  paint(geometry, (_x, _y, _z, index) => 0.62 + 0.38 * smooth(-e, e, flat[index]!));
  return geometry;
}

/** The ribbon: a thin skin lying on the lower crown wall, a hair proud of it. */
export function ribbonGeometry(spec: Pick<HatSpec, 'crownR' | 'crownH'>): BufferGeometry {
  const { crownR, crownH } = spec;
  const radius = (t: number) => crownR * wallRadius(t);
  const outline: Vector2[] = [new Vector2(radius(BAND.from) + 0.004, BAND.from * crownH)];
  const steps = 5;
  for (let i = 0; i <= steps; i++) {
    const t = BAND.from + ((BAND.to - BAND.from) * i) / steps;
    outline.push(new Vector2(radius(t) + BAND.lift, t * crownH + (i === 0 ? 0.008 : i === steps ? -0.008 : 0)));
  }
  outline.push(new Vector2(radius(BAND.to) + 0.004, BAND.to * crownH));
  const geometry = new LatheGeometry(outline, CROWN_SEGMENTS, BACK, Math.PI * 2);
  weldNormals(geometry);
  return geometry;
}
