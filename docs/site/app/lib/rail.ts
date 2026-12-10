import type { Lang } from './i18n';
import type { RailCopy, RailId, Sample } from './rail-copy';
import type { Strip, StripScenario } from './strip';

type ToolLike = { id: string; what: string; href: string; status: string };

/** The measured speedup of one tool in one scenario, as the benchmark strip holds it. */
export type RailStat = { key: string; scenario: StripScenario; median: number; repos: number; peer: string };

/** One item of the rail: how it is labelled, what it is, where its guide is, the block it shows and the speedups the strip measured for it. */
export type RailItem = { id: RailId; label: string; preview: boolean; what: string; to: string; sample: Sample; stats: RailStat[] };

/** Everything the rail section draws: its items, the line count of the longest sample and the most speedups any item shows, which fix the height of the panel. */
export type RailModel = { items: RailItem[]; lines: number; rows: number };

const TOOL_LABELS: Record<string, string> = { vxlint: 'vxlint .', vxfmt: 'vxfmt -w .', vxtest: 'vxtest' };

/** The internal layers under the tools: the label each wears, and the page of the architecture guide that explains it. */
export const LAYERS = [
  { id: 'loader', label: 'kit/load', page: '/docs/learn/architecture#package-loading' },
  { id: 'parser', label: 'parser', page: '/docs/learn/architecture#vxc_parser' },
  { id: 'kit', label: 'kit', page: '/docs/learn/architecture#code-layout' },
] as const;

/** A speedup as the benchmark strip writes it: one decimal below ten, none from ten, with the times sign. */
export function speedup(lang: Lang, ratio: number): string {
  const digits = ratio >= 10 ? 0 : 1;
  return `${new Intl.NumberFormat(lang === 'en' ? 'en-US' : 'pt-BR', { maximumFractionDigits: digits, minimumFractionDigits: digits }).format(ratio)}×`;
}

const statsOf = (strip: Strip, tool: string): RailStat[] =>
  strip.rows.flatMap((row) => (row.tool === tool && row.measure ? [{ key: `${row.tool}-${row.scenario}`, scenario: row.scenario, median: row.measure.median, repos: row.measure.repos, peer: row.peer }] : []));

/** The items of the rail: the listed tools in the order of the site, then the loader, the parser and the kit; a tool with no sample is left out, and a speedup appears only where the strip has a measure for the tool. */
export function railModel({ copy, tools, strip, p }: { copy: RailCopy; tools: readonly ToolLike[]; strip: Strip; p: string }): RailModel {
  const ofTools = tools.flatMap<RailItem>((tool) => {
    const id = tool.id as RailId;
    const label = TOOL_LABELS[tool.id];
    const sample = copy.samples[id];
    return label && sample ? [{ id, label, preview: tool.status === 'preview', what: tool.what, to: `${p}${tool.href}`, sample, stats: statsOf(strip, tool.id) }] : [];
  });
  const ofLayers = LAYERS.map<RailItem>((layer) => ({ id: layer.id, label: layer.label, preview: false, what: copy.layers[layer.id], to: `${p}${layer.page}`, sample: copy.samples[layer.id], stats: [] }));
  const items = [...ofTools, ...ofLayers];
  return { items, lines: Math.max(...items.map((item) => item.sample.length)), rows: Math.max(1, ...items.map((item) => item.stats.length)) };
}
