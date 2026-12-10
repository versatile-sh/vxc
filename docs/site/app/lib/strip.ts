import type { Acceptance } from './acceptance-model';
import type { RaceTab } from './race-model';
import { axisTop } from './axis';
import { middle, STRIP_RECORDS } from './strip-records';
import { isToolListed } from '../../src/visibility';

export type StripScenario = 'cold' | 'edit' | 'runs';

/** The speedup of one row: the median, the smallest and the largest, and how many repositories stand behind them. */
export type Measure = { median: number; lo: number; hi: number; repos: number };

/** One tool against its peer; `basis` words what the median stands on when it is not a count of repositories, and `record` names where its numbers were taken, `preview` marks a tool still in preview. */
export type StripRow = {
  tool: string;
  scenario: StripScenario;
  peer: string;
  version: string | null;
  measure: Measure | null;
  href: string;
  basis?: { en: string; 'pt-br': string } | null;
  record?: string;
  preview?: boolean;
};

export type Strip = { rows: StripRow[]; top: number };

const LINT_HREF = '/docs/guide/linter/benchmarks';

const lintRecord = (acceptance: Acceptance) => `${acceptance.run.data}, acceptance run ${acceptance.run.id}, empty caches, wall time, median of ${acceptance.comparable} repositories`;

const spreadOf = (acceptance: Acceptance): Measure | null => {
  if (acceptance.comparable === 0) return null;
  const { median, min, max } = acceptance.spread.cold.wall;
  return { median, lo: min, hi: max, repos: acceptance.comparable };
};

/** The rows of the benchmark strip, one per tool against its peer, every number from a published record: vxlint from the acceptance run over many repositories, the others from the records in `strip-records`. A tool the site hides, and is not listed in preview, has no row. */
export function buildStrip({ acceptance, shown, listed = isToolListed }: { acceptance: Acceptance; race?: RaceTab[]; shown: (tool: string) => boolean; listed?: (tool: string) => boolean }): Strip {
  const measure = spreadOf(acceptance);
  const lint: StripRow[] = shown('vxlint') && measure ? [{ tool: 'vxlint', scenario: 'cold', peer: 'golangci-lint', version: acceptance.run.peer || null, measure, href: LINT_HREF, record: lintRecord(acceptance) }] : [];
  const recorded = STRIP_RECORDS.filter((record) => shown(record.tool) || listed(record.tool)).map<StripRow>((record) => ({
    tool: record.tool,
    scenario: 'runs',
    peer: record.peer,
    version: record.version,
    measure: { median: middle(record.ratios), lo: Math.min(...record.ratios), hi: Math.max(...record.ratios), repos: record.repos },
    href: record.href,
    basis: record.basis,
    record: record.record,
    preview: record.preview,
  }));
  const rows = [...lint, ...recorded];
  return { rows, top: axisTop(rows.flatMap((row) => (row.measure ? [row.measure.hi] : []))) };
}
