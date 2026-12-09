import type { Acceptance } from './acceptance-model';
import type { RaceTab } from './race-model';
import { axisTop } from './axis';

export type StripScenario = 'cold' | 'edit' | 'runs';

/** The speedup of one row: the median, the smallest and the largest, and how many repositories stand behind them. */
export type Measure = { median: number; lo: number; hi: number; repos: number };

/** One tool against its peer in one scenario; measure is null while the tool is being measured on the current binary. */
export type StripRow = { tool: string; scenario: StripScenario; peer: string; version: string | null; measure: Measure | null; href: string };

export type Strip = { rows: StripRow[]; top: number };

type Source = { tool: string; race: RaceTab['id']; peer: string; href: string };

const sources: Source[] = [
  { tool: 'vxlint', race: 'lint', peer: 'golangci-lint', href: '/docs/guide/linter/benchmarks' },
  { tool: 'vxfmt', race: 'fmt', peer: 'golangci-lint fmt', href: '/docs/guide/benchmarks' },
];

const middle = (values: number[]) => {
  const sorted = [...values].sort((a, b) => a - b);
  const mid = sorted.length >> 1;
  return sorted.length % 2 ? sorted[mid]! : (sorted[mid - 1]! + sorted[mid]!) / 2;
};

const spreadOf = (acceptance: Acceptance, phase: 'cold' | 'edit'): Measure | null => {
  if (acceptance.comparable === 0) return null;
  const { median, min, max } = acceptance.spread[phase].wall;
  return { median, lo: min, hi: max, repos: acceptance.comparable };
};

const runsOf = (tab: RaceTab | undefined): { measure: Measure; peer: string; version: string | null } | null => {
  const pairs = (tab?.pairs ?? []).flatMap((pair) => (!pair.remeasuring && pair.measured?.ratio && pair.corpus ? [{ corpus: pair.corpus, ratio: pair.measured.ratio, peer: pair.measured.peer }] : []));
  const first = pairs[0];
  if (!first) return null;
  const ratios = pairs.map((p) => p.ratio);
  return { measure: { median: middle(ratios), lo: Math.min(...ratios), hi: Math.max(...ratios), repos: new Set(pairs.map((p) => p.corpus)).size }, peer: first.peer.tool, version: first.peer.version };
};

/** The rows of the benchmark strip, every number from a published record: vxlint from the acceptance run over many repositories, any other shown tool from its recorded race pairs, and a row with no measure while a tool is being measured. */
export function buildStrip({ acceptance, race, shown }: { acceptance: Acceptance; race: RaceTab[]; shown: (tool: string) => boolean }): Strip {
  const rows = sources
    .filter((source) => shown(source.tool))
    .flatMap<StripRow>((source) => {
      if (source.tool === 'vxlint') {
        const base = { tool: source.tool, peer: source.peer, version: acceptance.run.peer || null, href: source.href };
        return (['cold', 'edit'] as const).map((phase) => ({ ...base, scenario: phase, measure: spreadOf(acceptance, phase) }));
      }
      const runs = runsOf(race.find((tab) => tab.id === source.race));
      return [{ tool: source.tool, scenario: 'runs', peer: runs?.peer ?? source.peer, version: runs?.version ?? null, measure: runs?.measure ?? null, href: source.href }];
    });
  return { rows, top: axisTop(rows.flatMap((row) => (row.measure ? [row.measure.hi] : []))) };
}
