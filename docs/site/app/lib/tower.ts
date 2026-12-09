export type Layer = { id: string; label: string; to: string; preview: boolean; top: boolean };

/** The place of each foundation layer in the repository and the page that explains it; the tools sit on top of them. */
export const FOUNDATION = [
  { id: 'kit', dir: 'kit', page: '/docs/learn/architecture#code-layout' },
  { id: 'parser', dir: 'parser', page: '/docs/learn/architecture#vxc_parser' },
  { id: 'loader', dir: 'kit/load', page: '/docs/learn/architecture#package-loading' },
] as const;

/** The directory of the repository that holds each tool. */
export const TOOL_DIRS: Record<string, string> = { vxlint: 'lint', vxfmt: 'fmt', vxtest: 'test' };

type ToolLike = { id: string; name: string; href: string; status: string };

/** The layers from the foundation up to the tools, the first tool of the list on top; a tool in preview is marked, and the top layer takes the accent. */
export function towerLayers(tools: readonly ToolLike[], prefix: string): Layer[] {
  const foundation = FOUNDATION.map((layer) => ({ id: layer.id, label: `/${layer.id}`, to: `${prefix}${layer.page}`, preview: false, top: false }));
  const upper = [...tools].reverse().map((tool) => ({ id: tool.id, label: `/${tool.name}`, to: `${prefix}${tool.href}`, preview: tool.status === 'preview', top: false }));
  const all = [...foundation, ...upper];
  return all.map((layer, index) => ({ ...layer, top: index === all.length - 1 }));
}
