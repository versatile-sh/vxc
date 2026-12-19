import { sortBy } from './sort.ts';

export type Phase = 'cold' | 'edit' | 'noop';

export type Metric = 'wall' | 'cpu' | 'mem';

export const phases: Phase[] = ['cold', 'edit', 'noop'];

export const metrics: Metric[] = ['wall', 'cpu', 'mem'];

/** How a repository's ratio compares with the run's A/A noise band: outside it either way, inside it, or not judged (no band for its toolchain). */
export type Verdict = 'faster' | 'tie' | 'slower' | 'unassessed';

/** One phase and metric of one repository: the medians of both tools (seconds or MiB) and the median of the same-job ratios, golangci-lint over vxlint. */
export type Cell = { peer: number; ours: number; ratio: number; verdict: Verdict };

export type Row = { repo: string; commit: string; goFiles: number; config: string; go: string; cells: Record<Phase, Record<Metric, Cell>> };

/** A phase and metric over every comparable repository: the median, the smallest and largest ratio, and how many repositories fall in each verdict. */
export type Spread = { median: number; min: number; max: number; below: number; count: Record<Verdict, number> };

/** Why a repository carries no ratio, in the order the run checks: golangci-lint reported a type-check error, the parity run failed, the tools' diagnostics differ, the parity verdict is known rather than identical, or the repository has a version 1 config, which the benchmark does not time. */
export type NotTimed = { reason: 'typecheck' | 'tool-failed' | 'diagnostics' | 'known' | 'v1-config' | 'missing'; repos: string[] };

export type ParityPath = { path: 'vxc-readthrough' | 'vxc-migrate'; identical: number; known: number; different: number; failed: number };

export type Acceptance = {
  run: { id: string; data: string; date: string; vxc: string; peer: string; go: string; vcpus: number; waves: number; jobs: number; cpus: string[] };
  /** The Go versions the judged repositories ran on (where the run measured its noise band) and the ones it did not judge. */
  toolchains: { judged: string[]; unjudged: string[] };
  total: number;
  comparable: number;
  bands: Record<Phase, Record<Metric, number | null>>;
  spread: Record<Phase, Record<Metric, Spread>>;
  rows: Row[];
  notTimed: NotTimed[];
  parity: { run: string; data: string; repos: number; excluded: number; paths: ParityPath[] };
};

/** The n repositories with the highest wall-time ratio with empty caches, the best first; the medians of a run stay computed over every comparable repository, never over this list. */
export const fastest = (rows: readonly Row[], n: number): Row[] => sortBy(rows, { key: 'cold', dir: 'desc' }, (row) => row.cells.cold.wall.ratio).slice(0, n);

/** Whether every comparable repository finished ahead in a phase and metric: no ratio at or below 1, none slower beyond the noise band, none within it. */
export const aheadOnAll = (s: Spread) => s.min > 1 && s.count.slower === 0 && s.count.tie === 0;

/** Whether no comparable repository is slower or at a ratio of 1 or below, in wall and CPU time, cold and after an edit: the only claim the landing may make in words. */
export const provenAhead = (a: Acceptance) => a.comparable > 0 && (['cold', 'edit'] as const).every((p) => aheadOnAll(a.spread[p].wall) && aheadOnAll(a.spread[p].cpu));

/** The counts a sentence about the run may name, so no number on the page is typed by hand. */
export const runTokens = (a: Acceptance, decimal: '.' | ',' = '.'): Record<string, string> => {
  const claimed = (['cold', 'edit'] as const).flatMap((p) => [a.spread[p].wall, a.spread[p].cpu]);
  return {
    total: String(a.total),
    comparable: String(a.comparable),
    notTimed: String(a.total - a.comparable),
    peer: a.run.peer,
    faster: String(Math.min(...claimed.map((s) => s.count.faster))),
    unjudged: String(Math.max(...claimed.map((s) => s.count.unassessed))),
    coldMedian: a.spread.cold.wall.median.toFixed(1).replace('.', decimal),
    lowest: (Math.floor(Math.min(...claimed.map((s) => s.min)) * 10) / 10).toFixed(1).replace('.', decimal),
  };
};

/** Fills each {name} of text from tokens; an unknown name stays as written, so a test can find it. */
export const fill = (text: string, tokens: Record<string, string>) => text.replace(/\{(\w+)\}/g, (all, key: string) => tokens[key] ?? all);
