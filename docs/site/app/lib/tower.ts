export type Layer = { id: string; label: string; to: string; preview: boolean; top: boolean };

/** The place of each foundation layer in the repository and the page that explains it; only the parser wears a hat. */
export const FOUNDATION = [{ id: 'parser', dir: 'parser', page: '/docs/learn/architecture#vxc_parser' }] as const;

/** The directory of the repository that holds each tool. */
export const TOOL_DIRS: Record<string, string> = { vxlint: 'lint', vxfmt: 'fmt', vxtest: 'test' };

type ToolLike = { id: string; name: string; href: string; status: string };

/** The hat stack from the head up: the tools in preview on the head, then the foundation, then the stable tools with the first of the list on top, which takes the accent. */
export function towerLayers(tools: readonly ToolLike[], prefix: string): Layer[] {
  const hat = (tool: ToolLike) => ({ id: tool.id, label: `/${tool.name}`, to: `${prefix}${tool.href}`, preview: tool.status === 'preview', top: false });
  const foundation = FOUNDATION.map((layer) => ({ id: layer.id, label: `/${layer.id}`, to: `${prefix}${layer.page}`, preview: false, top: false }));
  const head = tools.filter((tool) => tool.status === 'preview').map(hat);
  const upper = [...tools].reverse().filter((tool) => tool.status !== 'preview').map(hat);
  const all = [...head, ...foundation, ...upper];
  return all.map((layer, index) => ({ ...layer, top: index === all.length - 1 }));
}
