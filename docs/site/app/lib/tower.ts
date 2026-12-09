import { POSE_FRONT_BOX } from './pose';

export type Layer = { id: string; label: string; to: string; preview: boolean; top: boolean };

export type PlacedLayer = Layer & {
  index: number;
  y: number;
  brimRx: number;
  crownRx: number;
  crownH: number;
  tilt: number;
  shift: number;
};

/** The place of each foundation layer in the repository and the page that explains it; the tools sit on top of them. */
export const FOUNDATION = [
  { id: 'kit', dir: 'kit', page: '/docs/learn/architecture#code-layout' },
  { id: 'parser', dir: 'parser', page: '/docs/learn/architecture#vxc_parser' },
  { id: 'loader', dir: 'kit/load', page: '/docs/learn/architecture#package-loading' },
] as const;

/** The directory of the repository that holds each tool. */
export const TOOL_DIRS: Record<string, string> = { vxlint: 'lint', vxfmt: 'fmt', vxtest: 'test' };

/** The measures of the stack in the units of the pose: a brim narrower by one step per layer, a crown inside it, and a rhythm of one crown and one brim edge. */
export const HAT = {
  brimRx: 152,
  brimStep: 8,
  brimRy: 22,
  edge: 9,
  crownInset: 36,
  crownH: 44,
  topCrownH: 62,
  crownRyShare: 0.16,
  firstY: 214,
  labelY: 8,
  headroom: 28,
  tilts: [-2.5, 2, -1.5, 2.5, -2, 1.5],
  shifts: [-5, 6, -4, 5, -6, 3],
} as const;

type ToolLike = { id: string; name: string; href: string; status: string };

/** The layers from the foundation up to the tools, the first tool of the list on top; a tool in preview is marked, and the top layer takes the accent. */
export function towerLayers(tools: readonly ToolLike[], prefix: string): Layer[] {
  const foundation = FOUNDATION.map((layer) => ({ id: layer.id, label: `/${layer.id}`, to: `${prefix}${layer.page}`, preview: false, top: false }));
  const upper = [...tools].reverse().map((tool) => ({ id: tool.id, label: `/${tool.name}`, to: `${prefix}${tool.href}`, preview: tool.status === 'preview', top: false }));
  const all = [...foundation, ...upper];
  return all.map((layer, index) => ({ ...layer, top: index === all.length - 1 }));
}

/** Where a layer sits: the brim centre y, the widths of its brim and crown, and the tilt and shift that keep the stack from looking ruled. */
export function placeLayer(layer: Layer, index: number): PlacedLayer {
  const pitch = HAT.crownH + HAT.edge;
  const brimRx = HAT.brimRx - index * HAT.brimStep;
  return {
    ...layer,
    index,
    y: HAT.firstY - index * pitch,
    brimRx,
    crownRx: brimRx - HAT.crownInset,
    crownH: layer.top ? HAT.topCrownH : HAT.crownH,
    tilt: HAT.tilts[index % HAT.tilts.length]!,
    shift: HAT.shifts[index % HAT.shifts.length]!,
  };
}

/** The view box that holds the whole figure and the whole stack with room for the light above it, so the box never changes while the hats drop in. */
export function towerBox(placed: readonly PlacedLayer[]): { x: number; y: number; width: number; height: number } {
  const top = placed.length ? Math.min(...placed.map((layer) => layer.y - layer.crownH - layer.crownRx * HAT.crownRyShare)) : POSE_FRONT_BOX.top;
  const y = Math.floor(top - HAT.headroom);
  return { x: POSE_FRONT_BOX.centre - POSE_FRONT_BOX.half, y, width: 2 * POSE_FRONT_BOX.half, height: POSE_FRONT_BOX.bottom - y };
}
